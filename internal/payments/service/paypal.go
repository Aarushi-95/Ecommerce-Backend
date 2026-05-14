package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/plutov/paypal/v4"
)

type paypalGateway struct {
	clientID string
	secret   string
	mode     string
}

func NewPayPalGateway(clientID, secret, mode string) PaymentGateway {
	return &paypalGateway{
		clientID: clientID,
		secret:   secret,
		mode:     mode,
	}
}

func (g *paypalGateway) CreateTransaction(ctx context.Context, payment *model.Payment) (string, error) {
	if g.clientID == "" || g.secret == "" {
		// If no credentials, return a mock reference for development
		return fmt.Sprintf("paypal_mock_%d_%d", payment.OrderID, time.Now().UnixNano()), nil
	}

	base := paypal.APIBaseSandBox
	if g.mode == "live" {
		base = paypal.APIBaseLive
	}

	client, err := paypal.NewClient(g.clientID, g.secret, base)
	if err != nil {
		return "", fmt.Errorf("paypal: failed to create client: %w", err)
	}

	_, err = client.GetAccessToken(ctx)
	if err != nil {
		return "", fmt.Errorf("paypal: failed to get access token: %w", err)
	}

	order, err := client.CreateOrder(ctx, paypal.OrderIntentCapture, []paypal.PurchaseUnitRequest{
		{
			Amount: &paypal.PurchaseUnitAmount{
				Value:    fmt.Sprintf("%.2f", payment.Amount),
				Currency: string(payment.Currency),
			},
			ReferenceID: fmt.Sprintf("order_%d", payment.OrderID),
		},
	}, nil, nil)

	if err != nil {
		return "", fmt.Errorf("paypal: failed to create order: %w", err)
	}

	return order.ID, nil
}

func (g *paypalGateway) RefundTransaction(ctx context.Context, payment *model.Payment, amount float64) error {
	// Implementation for PayPal refund would go here
	return nil
}

func (g *paypalGateway) GetProviderName() string {
	return "paypal"
}
