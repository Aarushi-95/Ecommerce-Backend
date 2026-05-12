package service

import (
	"context"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/persistence"
	"github.com/ecommerce/backend/internal/common/apperror"
	productPersistence "github.com/ecommerce/backend/internal/products/persistence"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=cart_service.go -destination=cart_service_mock.go -package=service

type CartService interface {
	GetCart(ctx context.Context, userID uint) (*model.CartResponse, error)
	AddItem(ctx context.Context, userID uint, req model.AddToCartRequest) (*model.CartResponse, error)
	UpdateItem(ctx context.Context, userID uint, productID uint, req model.UpdateCartItemRequest) (*model.CartResponse, error)
	RemoveItem(ctx context.Context, userID uint, productID uint) (*model.CartResponse, error)
	ClearCart(ctx context.Context, userID uint) error
}

type cartServiceImpl struct {
	repo        persistence.CartRepository
	productRepo productPersistence.ProductRepository
	logger      *zap.Logger
}

func NewCartService(repo persistence.CartRepository, productRepo productPersistence.ProductRepository, logger *zap.Logger) CartService {
	return &cartServiceImpl{repo: repo, productRepo: productRepo, logger: logger}
}

func (s *cartServiceImpl) GetCart(ctx context.Context, userID uint) (*model.CartResponse, error) {
	cart, err := s.getOrCreateCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.toCartResponse(cart), nil
}

func (s *cartServiceImpl) AddItem(ctx context.Context, userID uint, req model.AddToCartRequest) (*model.CartResponse, error) {
	product, err := s.productRepo.GetByID(ctx, req.ProductID)
	if err != nil {
		return nil, apperror.NewNotFoundError("product not found")
	}

	cart, err := s.getOrCreateCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	item, err := s.repo.GetItem(ctx, cart.ID, req.ProductID)
	if err == nil {
		item.Quantity += req.Quantity
		item.UnitPrice = product.Price
		if err := s.repo.UpdateItem(ctx, item); err != nil {
			return nil, err
		}
	} else if err == gorm.ErrRecordNotFound {
		item = &model.CartItem{
			CartID:    cart.ID,
			ProductID: req.ProductID,
			Quantity:  req.Quantity,
			UnitPrice: product.Price,
		}
		if err := s.repo.AddItem(ctx, item); err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}

	return s.GetCart(ctx, userID)
}

func (s *cartServiceImpl) UpdateItem(ctx context.Context, userID uint, productID uint, req model.UpdateCartItemRequest) (*model.CartResponse, error) {
	cart, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.NewNotFoundError("cart not found")
	}

	item, err := s.repo.GetItem(ctx, cart.ID, productID)
	if err != nil {
		return nil, apperror.NewNotFoundError("item not found in cart")
	}

	item.Quantity = req.Quantity
	if err := s.repo.UpdateItem(ctx, item); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, userID)
}

func (s *cartServiceImpl) RemoveItem(ctx context.Context, userID uint, productID uint) (*model.CartResponse, error) {
	cart, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.NewNotFoundError("cart not found")
	}

	if err := s.repo.DeleteItem(ctx, cart.ID, productID); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, userID)
}

func (s *cartServiceImpl) ClearCart(ctx context.Context, userID uint) error {
	cart, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil
	}
	return s.repo.ClearCart(ctx, cart.ID)
}

func (s *cartServiceImpl) getOrCreateCart(ctx context.Context, userID uint) (*model.Cart, error) {
	cart, err := s.repo.FindByUserID(ctx, userID)
	if err == gorm.ErrRecordNotFound {
		cart = &model.Cart{UserID: userID}
		if err := s.repo.Create(ctx, cart); err != nil {
			return nil, err
		}
		return cart, nil
	}
	return cart, err
}

func (s *cartServiceImpl) toCartResponse(cart *model.Cart) *model.CartResponse {
	resp := &model.CartResponse{
		ID:     cart.ID,
		UserID: cart.UserID,
		Items:  make([]model.CartItemResponse, 0, len(cart.Items)),
	}

	var totalPrice float64
	var totalItems int

	for _, item := range cart.Items {
		subtotal := float64(item.Quantity) * item.UnitPrice
		resp.Items = append(resp.Items, model.CartItemResponse{
			ID:        item.ID,
			CartID:    item.CartID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Subtotal:  subtotal,
		})
		totalPrice += subtotal
		totalItems += item.Quantity
	}

	resp.TotalPrice = totalPrice
	resp.TotalItems = totalItems
	return resp
}
