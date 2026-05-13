package service

import (
	"context"
	"fmt"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/sorting"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/persistence"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=inventory_service.go -destination=inventory_service_mock.go -package=service

type InventoryService interface {
	SetStock(ctx context.Context, req model.SetStockRequest) (*model.InventoryResponse, error)
	GetByProductID(ctx context.Context, productID uint) (*model.InventoryResponse, error)
	AdjustStock(ctx context.Context, productID uint, req model.AdjustStockRequest) (*model.InventoryResponse, error)
	ReserveStock(ctx context.Context, req model.ReserveStockRequest) error
	ReleaseStock(ctx context.Context, productID uint, quantity int, ref string) error
	CommitStock(ctx context.Context, productID uint, quantity int, ref string) error
	ListInventory(ctx context.Context, query model.ListInventoryQuery) ([]model.InventoryResponse, types.PaginationInfo, error)
	DeleteInventoryByProductID(ctx context.Context, productID uint) error
}

type inventoryServiceImpl struct {
	repo      persistence.InventoryRepository
	txManager repository.TxManager
	logger    *zap.Logger
}

func NewInventoryService(repo persistence.InventoryRepository, txManager repository.TxManager, logger *zap.Logger) InventoryService {
	return &inventoryServiceImpl{repo: repo, txManager: txManager, logger: logger}
}

func (s *inventoryServiceImpl) SetStock(ctx context.Context, req model.SetStockRequest) (*model.InventoryResponse, error) {
	inv, err := s.repo.FindByProductID(ctx, req.ProductID)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound || inv.ID == 0 {
		inv = &model.Inventory{
			ProductID:       req.ProductID,
			QuantityOnHand:  req.QuantityOnHand,
			ReorderPoint:    req.ReorderPoint,
			ReorderQuantity: req.ReorderQuantity,
		}
		if err := s.repo.Create(ctx, inv); err != nil {
			return nil, err
		}
	} else {
		inv.QuantityOnHand = req.QuantityOnHand
		if req.ReorderPoint > 0 {
			inv.ReorderPoint = req.ReorderPoint
		}
		if req.ReorderQuantity > 0 {
			inv.ReorderQuantity = req.ReorderQuantity
		}
		inv.LowStockAlert = inv.QuantityOnHand-inv.QuantityReserved <= inv.ReorderPoint
		if err := s.repo.Save(ctx, inv); err != nil {
			return nil, err
		}
	}

	_ = s.repo.AddLog(ctx, &model.InventoryLog{
		InventoryID: inv.ID, ProductID: req.ProductID,
		Change: req.QuantityOnHand, Reason: "stock set",
	})

	return toResponse(inv), nil
}

func (s *inventoryServiceImpl) GetByProductID(ctx context.Context, productID uint) (*model.InventoryResponse, error) {
	inv, err := s.repo.FindByProductID(ctx, productID)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("inventory for product %d not found", productID))
	}
	return toResponse(inv), nil
}

func (s *inventoryServiceImpl) AdjustStock(ctx context.Context, productID uint, req model.AdjustStockRequest) (*model.InventoryResponse, error) {
	var inv *model.Inventory
	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		inv, err = s.repo.FindByProductID(txCtx, productID)
		if err != nil {
			return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("inventory for product %d not found", productID))
		}
		newQty := inv.QuantityOnHand + req.Change
		if newQty < 0 {
			return apperror.NewBadRequestError(fmt.Sprintf("insufficient stock: available=%d, adjustment=%d", inv.QuantityOnHand, req.Change))
		}
		inv.QuantityOnHand = newQty
		inv.LowStockAlert = inv.QuantityOnHand-inv.QuantityReserved <= inv.ReorderPoint
		if err := s.repo.Save(txCtx, inv); err != nil {
			return err
		}
		return s.repo.AddLog(txCtx, &model.InventoryLog{
			InventoryID: inv.ID, ProductID: productID,
			Change: req.Change, Reason: req.Reason, Reference: req.Reference,
		})
	})
	if err != nil {
		return nil, err
	}
	return toResponse(inv), nil
}

func (s *inventoryServiceImpl) ReserveStock(ctx context.Context, req model.ReserveStockRequest) error {
	return s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		inv, err := s.repo.FindByProductID(txCtx, req.ProductID)
		if err != nil {
			return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("inventory for product %d not found", req.ProductID))
		}
		available := inv.QuantityOnHand - inv.QuantityReserved
		if available < req.Quantity {
			return apperror.NewBadRequestError(fmt.Sprintf("insufficient stock: available=%d, requested=%d", available, req.Quantity))
		}
		inv.QuantityReserved += req.Quantity
		inv.LowStockAlert = inv.QuantityOnHand-inv.QuantityReserved <= inv.ReorderPoint
		return s.repo.Save(txCtx, inv)
	})
}

func (s *inventoryServiceImpl) ReleaseStock(ctx context.Context, productID uint, quantity int, ref string) error {
	return s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		inv, err := s.repo.FindByProductID(txCtx, productID)
		if err != nil {
			return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("inventory for product %d not found", productID))
		}
		if inv.QuantityReserved < quantity {
			quantity = inv.QuantityReserved
		}
		inv.QuantityReserved -= quantity
		return s.repo.Save(txCtx, inv)
	})
}

func (s *inventoryServiceImpl) CommitStock(ctx context.Context, productID uint, quantity int, ref string) error {
	return s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		inv, err := s.repo.FindByProductID(txCtx, productID)
		if err != nil {
			return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("inventory for product %d not found", productID))
		}
		// Deduct from on-hand
		inv.QuantityOnHand -= quantity
		// Reduce reservation
		if inv.QuantityReserved < quantity {
			inv.QuantityReserved = 0
		} else {
			inv.QuantityReserved -= quantity
		}
		inv.LowStockAlert = inv.QuantityOnHand-inv.QuantityReserved <= inv.ReorderPoint
		if err := s.repo.Save(txCtx, inv); err != nil {
			return err
		}
		return s.repo.AddLog(txCtx, &model.InventoryLog{
			InventoryID: inv.ID, ProductID: productID,
			Change: -quantity, Reason: "order shipped", Reference: ref,
		})
	})
}

func (s *inventoryServiceImpl) ListInventory(ctx context.Context, query model.ListInventoryQuery) ([]model.InventoryResponse, types.PaginationInfo, error) {
	var fts []types.FilterType
	if query.LowStockAlert != nil {
		fts = append(fts, types.FilterType{Field: "low_stock_alert", Type: "is", Value: []interface{}{*query.LowStockAlert}})
	}
	if query.ProductID != nil {
		fts = append(fts, types.FilterType{Field: "product_id", Type: "is", Value: []interface{}{*query.ProductID}})
	}

	fc := &filters.FilterContext{}
	filterClause := ""
	if len(fts) > 0 {
		clause, err := fc.ApplyFilters(fts)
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
	invs, pageInfo, err := s.repo.ListInventory(ctx, filterClause, pageSize, *cursorIDs, sortBy)
	if err != nil {
		return nil, pageInfo, err
	}

	out := make([]model.InventoryResponse, 0, len(invs))
	for _, i := range invs {
		out = append(out, *toResponse(&i))
	}
	return out, pageInfo, nil
}

func (s *inventoryServiceImpl) DeleteInventoryByProductID(ctx context.Context, productID uint) error {
	return s.repo.DeleteByProductID(ctx, productID)
}

func toResponse(inv *model.Inventory) *model.InventoryResponse {
	return &model.InventoryResponse{
		ID: inv.ID, ProductID: inv.ProductID,
		QuantityOnHand:    inv.QuantityOnHand,
		QuantityReserved:  inv.QuantityReserved,
		QuantityAvailable: inv.QuantityOnHand - inv.QuantityReserved,
		ReorderPoint:      inv.ReorderPoint,
		ReorderQuantity:   inv.ReorderQuantity,
		LowStockAlert:     inv.LowStockAlert,
		UpdatedAt:         inv.UpdatedAt,
	}
}
