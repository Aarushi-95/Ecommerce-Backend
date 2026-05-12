package inventory

import (
	"github.com/ecommerce/backend/internal/inventory/handler"
	"github.com/ecommerce/backend/internal/inventory/persistence"
	"github.com/ecommerce/backend/internal/inventory/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewInventoryRepository,
		service.NewInventoryService,
		handler.NewInventoryHandler,
	),
)
