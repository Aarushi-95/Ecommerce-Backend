package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/sorting"
	"github.com/ecommerce/backend/internal/common/types"
	inventoryModel "github.com/ecommerce/backend/internal/inventory/model"
	inventoryService "github.com/ecommerce/backend/internal/inventory/service"
	"github.com/ecommerce/backend/internal/orders/mapper"
	orderModel "github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/orders/persistence"
	"github.com/ecommerce/backend/internal/orders/service/statemachine"
	productPersistence "github.com/ecommerce/backend/internal/products/persistence"
	"go.uber.org/zap"
)

//go:generate mockgen -source=order_service.go -destination=order_service_mock.go -package=service

// OrderService defines all order-related business operations.
type OrderService interface {
	CreateOrder(ctx context.Context, userID uint, req orderModel.CreateOrderRequest) (*orderModel.OrderResponse, error)
	GetOrderByID(ctx context.Context, id uint, userID uint, role string) (*orderModel.OrderResponse, error)
	TransitionStatus(ctx context.Context, id uint, req orderModel.UpdateOrderStatusRequest, changedByID uint) (*orderModel.OrderResponse, error)
	ListOrders(ctx context.Context, query orderModel.ListOrdersQuery, callerID uint, role string) ([]orderModel.OrderResponse, types.PaginationInfo, error)
	GetStatusHistory(ctx context.Context, orderID uint) ([]orderModel.OrderStatusHistory, error)
	CancelOrder(ctx context.Context, id uint, userID uint, reason string) (*orderModel.OrderResponse, error)
}

type orderServiceImpl struct {
	repo         persistence.OrderRepository
	productRepo  productPersistence.ProductRepository
	inventorySvc inventoryService.InventoryService
	txManager    repository.TxManager
	logger       *zap.Logger
}

func NewOrderService(
	repo persistence.OrderRepository,
	productRepo productPersistence.ProductRepository,
	inventorySvc inventoryService.InventoryService,
	txManager repository.TxManager,
	logger *zap.Logger,
) OrderService {
	return &orderServiceImpl{
		repo:         repo,
		productRepo:  productRepo,
		inventorySvc: inventorySvc,
		txManager:    txManager,
		logger:       logger,
	}
}

// CreateOrder creates an order inside a single ACID transaction:
// 1. Fetch & price each product
// 2. Create the Order row
// 3. Create all OrderItem rows
// 4. Record initial PENDING status history
func (s *orderServiceImpl) CreateOrder(ctx context.Context, userID uint, req orderModel.CreateOrderRequest) (*orderModel.OrderResponse, error) {
	var created *orderModel.Order

	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Resolve products and compute totals
		var items []orderModel.OrderItem
		var total float64

		for _, item := range req.Items {
			product, err := s.productRepo.GetByID(txCtx, item.ProductID)
			if err != nil {
				return apperror.NewNotFoundError(fmt.Sprintf("product %d not found", item.ProductID))
			}
			if !product.IsActive {
				return apperror.NewBadRequestError(fmt.Sprintf("product '%s' is not available", product.Name))
			}

			subtotal := product.Price * float64(item.Quantity)
			total += subtotal

			items = append(items, orderModel.OrderItem{
				ProductID: product.ID,
				Name:      product.Name,
				SKU:       product.SKU,
				Quantity:  item.Quantity,
				UnitPrice: product.Price,
				Subtotal:  subtotal,
			})
		}

		currency := strings.ToUpper(req.Currency)
		if currency == "" {
			currency = "USD"
		}

		order := &orderModel.Order{
			UserID:       userID,
			Status:       string(types.OrderStatusPending),
			TotalAmount:  total,
			Currency:     currency,
			ShippingAddr: req.ShippingAddress,
			Notes:        req.Notes,
			Items:        items,
		}

		if err := s.repo.Create(txCtx, order); err != nil {
			return apperror.MapGORMErrorWithMessage(err, "failed to create order")
		}

		// Reserve stock for each item
		for _, item := range order.Items {
			err := s.inventorySvc.ReserveStock(txCtx, inventoryModel.ReserveStockRequest{
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				Reference: fmt.Sprintf("ORDER-%d", order.ID),
			})
			if err != nil {
				return apperror.NewInternalServerError(fmt.Sprintf("reserve stock for product %d: %v", item.ProductID, err))
			}
		}

		// Record initial status history
		history := &orderModel.OrderStatusHistory{
			OrderID:     order.ID,
			FromStatus:  "",
			ToStatus:    string(types.OrderStatusPending),
			Reason:      "Order created",
			ChangedByID: userID,
		}
		if err := s.repo.AddStatusHistory(txCtx, history); err != nil {
			return apperror.MapGORMErrorWithMessage(err, "failed to record status history")
		}

		created = order
		return nil
	})

	if err != nil {
		return nil, err
	}

	resp := mapper.ToOrderResponse(*created)
	return &resp, nil
}

// GetOrderByID fetches a full order with items and status history.
// Non-admin users can only view their own orders.
func (s *orderServiceImpl) GetOrderByID(ctx context.Context, id uint, userID uint, role string) (*orderModel.OrderResponse, error) {
	order, err := s.repo.GetOrderWithDetails(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("order %d not found", id))
	}
	if role != "ADMIN" && order.UserID != userID {
		return nil, apperror.NewForbiddenError("you do not have access to this order")
	}
	resp := mapper.ToOrderResponse(*order)
	return &resp, nil
}

// TransitionStatus moves an order through the state machine.
// The StateContext validates the edge, runs side-effects, then the service
// persists the updated status + appends a status history row — all in one TX.
func (s *orderServiceImpl) TransitionStatus(ctx context.Context, id uint, req orderModel.UpdateOrderStatusRequest, changedByID uint) (*orderModel.OrderResponse, error) {
	order, err := s.repo.GetOrderWithDetails(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("order %d not found", id))
	}

	target := types.OrderStatus(req.Status)

	// Build StateContext with a persistence callback
	sc, err := statemachine.NewStateContext(order, func(ctx context.Context, o *orderModel.Order, from, to types.OrderStatus) error {
		return s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
			// Persist updated status
			if err := s.repo.Save(txCtx, o); err != nil {
				return err
			}

			// Run side-effects based on target status
			ref := fmt.Sprintf("ORDER-%d", o.ID)
			switch to {
			case types.OrderStatusCancelled:
				for _, item := range o.Items {
					if err := s.inventorySvc.ReleaseStock(txCtx, item.ProductID, item.Quantity, ref); err != nil {
						return apperror.NewInternalServerError(fmt.Sprintf("release stock for item %d: %v", item.ProductID, err))
					}
				}
			case types.OrderStatusShipped:
				for _, item := range o.Items {
					if err := s.inventorySvc.CommitStock(txCtx, item.ProductID, item.Quantity, ref); err != nil {
						return apperror.NewInternalServerError(fmt.Sprintf("commit stock for item %d: %v", item.ProductID, err))
					}
				}
			}

			// Append audit row
			h := &orderModel.OrderStatusHistory{
				OrderID:     o.ID,
				FromStatus:  string(from),
				ToStatus:    string(to),
				Reason:      req.Reason,
				ChangedByID: changedByID,
			}
			return s.repo.AddStatusHistory(txCtx, h)
		})
	})
	if err != nil {
		return nil, err
	}

	if err := sc.Transition(ctx, target); err != nil {
		return nil, err
	}

	resp := mapper.ToOrderResponse(*sc.Order())
	return &resp, nil
}

// ListOrders returns a filtered/sorted paginated list.
// Non-admin callers automatically have their userID injected as a filter.
func (s *orderServiceImpl) ListOrders(ctx context.Context, query orderModel.ListOrdersQuery, callerID uint, role string) ([]orderModel.OrderResponse, types.PaginationInfo, error) {
	filterTypes := s.buildFilters(query, callerID, role)

	fc := &filters.FilterContext{}
	filterClause := ""
	if len(filterTypes) > 0 {
		clause, err := fc.ApplyFilters(filterTypes)
		if err != nil {
			return nil, types.PaginationInfo{}, apperror.NewBadRequestError(err.Error())
		}
		filterClause = *clause
	}

	cursorIDs, pageSize, err := pagination.ParsePagination(query.PageToken, query.PageSize)
	if err != nil {
		return nil, types.PaginationInfo{}, apperror.NewBadRequestError(err.Error())
	}

	sortBy := sorting.ParseSortBy(query.SortField, query.SortOrder)
	orders, pageInfo, err := s.repo.ListOrders(ctx, filterClause, pageSize, *cursorIDs, sortBy)
	if err != nil {
		return nil, pageInfo, err
	}

	return mapper.ToOrderResponses(orders), pageInfo, nil
}

func (s *orderServiceImpl) GetStatusHistory(ctx context.Context, orderID uint) ([]orderModel.OrderStatusHistory, error) {
	return s.repo.GetStatusHistory(ctx, orderID)
}

// CancelOrder is a convenience wrapper that delegates to TransitionStatus.
func (s *orderServiceImpl) CancelOrder(ctx context.Context, id uint, userID uint, reason string) (*orderModel.OrderResponse, error) {
	// Check ownership first
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("order %d not found", id))
	}
	if order.UserID != userID {
		return nil, apperror.NewForbiddenError("you do not have access to this order")
	}
	return s.TransitionStatus(ctx, id, orderModel.UpdateOrderStatusRequest{
		Status: string(types.OrderStatusCancelled),
		Reason: reason,
	}, userID)
}

func (s *orderServiceImpl) buildFilters(q orderModel.ListOrdersQuery, callerID uint, role string) []types.FilterType {
	var fts []types.FilterType

	// Non-admin: always scope to own orders
	if role != "ADMIN" {
		fts = append(fts, types.FilterType{Field: "user_id", Type: "is", Value: []interface{}{callerID}})
	} else if q.UserID != nil {
		fts = append(fts, types.FilterType{Field: "user_id", Type: "is", Value: []interface{}{*q.UserID}})
	}

	if q.Status != nil {
		fts = append(fts, types.FilterType{Field: "status", Type: "is", Value: []interface{}{*q.Status}})
	}

	return fts
}
