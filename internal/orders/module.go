package orders

import (
	"github.com/ecommerce/backend/internal/orders/handler"
	"github.com/ecommerce/backend/internal/orders/persistence"
	"github.com/ecommerce/backend/internal/orders/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewOrderRepository,
		service.NewOrderService,
		handler.NewOrderHandler,
	),
)
