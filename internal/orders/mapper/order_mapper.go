package mapper

import (
	"github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/orders/server"
)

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

// OpenAPI mapping functions

func ToServerOrderItemResponse(i model.OrderItemResponse) server.OrderItemResponse {
	return server.OrderItemResponse{
		Id:          int64(i.ID),
		ProductId:   int64(i.ProductID),
		ProductName: i.Name,
		Quantity:    i.Quantity,
		UnitPrice:   i.UnitPrice,
		Subtotal:    i.Subtotal,
	}
}

func ToServerOrderResponse(o model.OrderResponse) server.OrderResponse {
	var notes *string
	if o.Notes != "" {
		notes = &o.Notes
	}

	items := make([]server.OrderItemResponse, len(o.Items))
	for i, item := range o.Items {
		items[i] = ToServerOrderItemResponse(item)
	}

	return server.OrderResponse{
		Id:              int64(o.ID),
		UserId:          int64(o.UserID),
		Status:          server.OrderResponseStatus(o.Status),
		TotalAmount:     o.TotalAmount,
		Currency:        o.Currency,
		ShippingAddress: o.ShippingAddr,
		Notes:           notes,
		Items:           items,
		CreatedAt:       o.CreatedAt,
		UpdatedAt:       o.UpdatedAt,
	}
}

func ToServerOrderResponses(orders []model.OrderResponse) *[]server.OrderResponse {
	out := make([]server.OrderResponse, len(orders))
	for i, o := range orders {
		out[i] = ToServerOrderResponse(o)
	}
	return &out
}

func ToServerOrderStatusHistoryResponse(h model.OrderStatusHistory) server.OrderStatusHistoryResponse {
	var fromStatus *string
	if h.FromStatus != "" {
		fromStatus = &h.FromStatus
	}
	var reason *string
	if h.Reason != "" {
		reason = &h.Reason
	}

	return server.OrderStatusHistoryResponse{
		Id:         int64(h.ID),
		OrderId:    int64(h.OrderID),
		FromStatus: fromStatus,
		ToStatus:   h.ToStatus,
		Reason:     reason,
		CreatedAt:  h.CreatedAt,
	}
}

func ToServerOrderStatusHistoryResponses(history []model.OrderStatusHistory) *[]server.OrderStatusHistoryResponse {
	out := make([]server.OrderStatusHistoryResponse, len(history))
	for i, h := range history {
		out[i] = ToServerOrderStatusHistoryResponse(h)
	}
	return &out
}
