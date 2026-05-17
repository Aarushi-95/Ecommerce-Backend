package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ecommerce/backend/internal/payments/model"
	pkgPaypal "github.com/ecommerce/backend/pkg/paypal"
	pkgStripe "github.com/ecommerce/backend/pkg/stripe"
)

// stripeGateway implements PaymentGateway using the pkg/stripe client.
type stripeGateway struct {
	client *pkgStripe.Client
}

// NewStripeGateway creates a PaymentGateway backed by the pkg/stripe client.
func NewStripeGateway(apiKey string) PaymentGateway {
	return &stripeGateway{
		client: pkgStripe.New(pkgStripe.Config{APIKey: apiKey}),
	}
}

func (g *stripeGateway) CreateTransaction(ctx context.Context, payment *model.Payment) (string, error) {
	if !g.client.IsConfigured() {
		// If no API key, return a mock reference for development
		return fmt.Sprintf("stripe_mock_%d_%d", payment.OrderID, time.Now().UnixNano()), nil
	}

	metadata := map[string]string{
		"order_id": fmt.Sprintf("%d", payment.OrderID),
		"user_id":  fmt.Sprintf("%d", payment.UserID),
	}

	ref, err := g.client.CreatePaymentIntent(ctx, payment.Amount, string(payment.Currency), metadata)
	if err != nil {
		return "", fmt.Errorf("stripe gateway: %w", err)
	}

	return ref, nil
}

func (g *stripeGateway) RefundTransaction(ctx context.Context, payment *model.Payment, amount float64) error {
	if !g.client.IsConfigured() {
		return nil
	}

	_, err := g.client.CreateRefund(ctx, payment.ProviderRef, amount)
	return err
}

func (g *stripeGateway) GetProviderName() string {
	return "stripe"
}

// paypalGateway implements PaymentGateway using the pkg/paypal client.
type paypalGateway struct {
	client *pkgPaypal.Client
}

// NewPayPalGateway creates a PaymentGateway backed by the pkg/paypal client.
func NewPayPalGateway(clientID, secret, mode string) PaymentGateway {
	return &paypalGateway{
		client: pkgPaypal.New(pkgPaypal.Config{
			ClientID: clientID,
			Secret:   secret,
			Mode:     mode,
		}),
	}
}

func (g *paypalGateway) CreateTransaction(ctx context.Context, payment *model.Payment) (string, error) {
	if !g.client.IsConfigured() {
		// If no credentials, return a mock reference for development
		return fmt.Sprintf("paypal_mock_%d_%d", payment.OrderID, time.Now().UnixNano()), nil
	}

	referenceID := fmt.Sprintf("order_%d", payment.OrderID)
	ref, err := g.client.CreateOrder(ctx, payment.Amount, string(payment.Currency), referenceID)
	if err != nil {
		return "", fmt.Errorf("paypal gateway: %w", err)
	}

	return ref, nil
}

func (g *paypalGateway) RefundTransaction(ctx context.Context, payment *model.Payment, amount float64) error {
	// PayPal refunds require capturing first; implementation would capture then refund.
	// For now, return nil as a no-op (can be extended).
	return nil
}

func (g *paypalGateway) GetProviderName() string {
	return "paypal"
}
