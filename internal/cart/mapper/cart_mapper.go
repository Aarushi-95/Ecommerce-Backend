package mapper

import (
	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/server"
)

func ToCartResponse(cart *model.CartResponse) server.CartResponse {
	items := make([]server.CartItemResponse, len(cart.Items))
	for i, item := range cart.Items {
		items[i] = server.CartItemResponse{
			Id:          int64(item.ID),
			CartId:      int64(item.CartID),
			ProductId:   int64(item.ProductID),
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			Subtotal:    item.Subtotal,
			IsAvailable: item.IsAvailable,
			ProductName: item.ProductName,
		}
	}
	return server.CartResponse{
		Id:         int64(cart.ID),
		UserId:     int64(cart.UserID),
		Items:      items,
		TotalItems: cart.TotalItems,
		TotalPrice: cart.TotalPrice,
	}
}
