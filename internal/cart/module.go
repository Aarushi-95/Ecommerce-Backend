package cart

import (
	"github.com/ecommerce/backend/internal/cart/handler"
	"github.com/ecommerce/backend/internal/cart/persistence"
	"github.com/ecommerce/backend/internal/cart/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewCartRepository,
		service.NewCartService,
		handler.NewCartHandler,
	),
)
