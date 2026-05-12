package mapper

import "github.com/ecommerce/backend/internal/orders/model"

func ToOrderItemResponse(i model.OrderItem) model.OrderItemResponse {
	return model.OrderItemResponse{
		ID: i.ID, ProductID: i.ProductID, Name: i.Name, SKU: i.SKU,
		Quantity: i.Quantity, UnitPrice: i.UnitPrice, Subtotal: i.Subtotal,
	}
}

func ToOrderResponse(o model.Order) model.OrderResponse {
	items := make([]model.OrderItemResponse, 0, len(o.Items))
	for _, i := range o.Items {
		items = append(items, ToOrderItemResponse(i))
	}
	return model.OrderResponse{
		ID: o.ID, UserID: o.UserID, Status: o.Status,
		TotalAmount: o.TotalAmount, DiscountAmount: o.DiscountAmount,
		ShippingAmount: o.ShippingAmount, TaxAmount: o.TaxAmount,
		Currency: o.Currency, ShippingAddr: o.ShippingAddr, Notes: o.Notes,
		TrackingNumber: o.TrackingNumber, Items: items,
		CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
	}
}

func ToOrderResponses(orders []model.Order) []model.OrderResponse {
	out := make([]model.OrderResponse, 0, len(orders))
	for _, o := range orders {
		out = append(out, ToOrderResponse(o))
	}
	return out
}
