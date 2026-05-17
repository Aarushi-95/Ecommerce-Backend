package mapper

import (
	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/server"
)

func ToServerPaymentResponse(p model.PaymentResponse) server.PaymentResponse {
	var reason *string
	if p.FailureReason != "" {
		reason = &p.FailureReason
	}
	var ref *string
	if p.ProviderRef != "" {
		ref = &p.ProviderRef
	}

	return server.PaymentResponse{
		Id:          int64(p.ID),
		OrderId:     int64(p.OrderID),
		Amount:      p.Amount,
		Currency:    p.Currency,
		Status:      server.PaymentResponseStatus(p.Status),
		Provider:    server.PaymentResponseProvider(p.Provider),
		ProviderRef: ref,
		Method:      &p.Method,
		Reason:      reason,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
