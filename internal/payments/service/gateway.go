package service

import (
	"context"
	"github.com/ecommerce/backend/internal/payments/model"
)

// PaymentGateway defines the interface for external payment providers
//go:generate mockgen -source=gateway.go -destination=gateway_mock.go -package=service
type PaymentGateway interface {
	// CreateTransaction initiates a transaction with the external provider
	CreateTransaction(ctx context.Context, payment *model.Payment) (providerRef string, err error)
	
	// RefundTransaction processes a refund through the external provider
	RefundTransaction(ctx context.Context, payment *model.Payment, amount float64) error
	
	// GetProviderName returns the unique name of the provider (e.g., "stripe", "paypal")
	GetProviderName() string
}
