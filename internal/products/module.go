package products

import (
	"github.com/ecommerce/backend/internal/products/handler"
	"github.com/ecommerce/backend/internal/products/persistence"
	"github.com/ecommerce/backend/internal/products/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewProductRepository,
		service.NewProductService,
		handler.NewProductHandler,
	),
)
