// Package paypal provides a reusable PayPal payment gateway client.
// Following the navigator-services pattern of placing external service
// clients in the pkg/ directory for cross-module reuse.
package paypal

import (
	"context"
	"fmt"

	paypalgo "github.com/plutov/paypal/v4"
)

// APIBase defines which PayPal API environment to target.
type APIBase string

const (
	// APISandbox targets the PayPal sandbox (testing) environment.
	APISandbox APIBase = paypalgo.APIBaseSandBox
	// APILive targets the PayPal production environment.
	APILive APIBase = paypalgo.APIBaseLive
)

// Client wraps the PayPal SDK to provide a clean interface for payment operations.
type Client struct {
	clientID string
	secret   string
	apiBase  APIBase
}

// Config holds the PayPal client configuration.
type Config struct {
	ClientID string
	Secret   string
	// Mode should be "sandbox" or "live".
	Mode string
}

// New creates a new PayPal Client with the provided configuration.
func New(cfg Config) *Client {
	base := APISandbox
	if cfg.Mode == "live" {
		base = APILive
	}
	return &Client{
		clientID: cfg.ClientID,
		secret:   cfg.Secret,
		apiBase:  base,
	}
}

// IsConfigured returns true if the PayPal credentials are set.
func (c *Client) IsConfigured() bool {
	return c.clientID != "" && c.secret != ""
}

// CreateOrder creates a PayPal order and returns its ID as the provider reference.
// amount is in the base currency unit (e.g., dollars).
func (c *Client) CreateOrder(ctx context.Context, amount float64, currency string, referenceID string) (string, error) {
	if !c.IsConfigured() {
		return "", fmt.Errorf("paypal: credentials are not configured")
	}

	client, err := paypalgo.NewClient(c.clientID, c.secret, string(c.apiBase))
	if err != nil {
		return "", fmt.Errorf("paypal: failed to create client: %w", err)
	}

	_, err = client.GetAccessToken(ctx)
	if err != nil {
		return "", fmt.Errorf("paypal: failed to get access token: %w", err)
	}

	order, err := client.CreateOrder(ctx, paypalgo.OrderIntentCapture, []paypalgo.PurchaseUnitRequest{
		{
			Amount: &paypalgo.PurchaseUnitAmount{
				Value:    fmt.Sprintf("%.2f", amount),
				Currency: currency,
			},
			ReferenceID: referenceID,
		},
	}, nil, nil)
	if err != nil {
		return "", fmt.Errorf("paypal: failed to create order: %w", err)
	}

	return order.ID, nil
}

// CaptureOrder captures an approved PayPal order and returns the capture ID.
func (c *Client) CaptureOrder(ctx context.Context, orderID string) (string, error) {
	if !c.IsConfigured() {
		return "", fmt.Errorf("paypal: credentials are not configured")
	}

	client, err := paypalgo.NewClient(c.clientID, c.secret, string(c.apiBase))
	if err != nil {
		return "", fmt.Errorf("paypal: failed to create client: %w", err)
	}

	_, err = client.GetAccessToken(ctx)
	if err != nil {
		return "", fmt.Errorf("paypal: failed to get access token: %w", err)
	}

	capture, err := client.CaptureOrder(ctx, orderID, paypalgo.CaptureOrderRequest{})
	if err != nil {
		return "", fmt.Errorf("paypal: failed to capture order: %w", err)
	}

	if len(capture.PurchaseUnits) > 0 && len(capture.PurchaseUnits[0].Payments.Captures) > 0 {
		return capture.PurchaseUnits[0].Payments.Captures[0].ID, nil
	}

	return capture.ID, nil
}
