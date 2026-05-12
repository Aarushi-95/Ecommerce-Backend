package payments

import (
	"github.com/ecommerce/backend/internal/common/config"
	"github.com/ecommerce/backend/internal/payments/handler"
	"github.com/ecommerce/backend/internal/payments/persistence"
	"github.com/ecommerce/backend/internal/payments/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewPaymentRepository,
		
		// Register Stripe Gateway
		fx.Annotate(
			func(cfg *config.Config) service.PaymentGateway {
				return service.NewStripeGateway(cfg.StripeKey)
			},
			fx.ResultTags(`group:"payment-gateways"`),
		),

		// Register PayPal Gateway
		fx.Annotate(
			func(cfg *config.Config) service.PaymentGateway {
				return service.NewPayPalGateway(cfg.PayPalClientID, cfg.PayPalSecret, cfg.PayPalMode)
			},
			fx.ResultTags(`group:"payment-gateways"`),
		),

		// Inject gateways into PaymentService
		fx.Annotate(
			service.NewPaymentService,
			fx.ParamTags(``, ``, ``, `group:"payment-gateways"`, ``, ``),
		),
		
		handler.NewPaymentHandler,
	),
)
