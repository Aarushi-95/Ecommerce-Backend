package categories

import (
	"github.com/ecommerce/backend/internal/categories/handler"
	"github.com/ecommerce/backend/internal/categories/persistence"
	"github.com/ecommerce/backend/internal/categories/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewCategoryRepository,
		service.NewCategoryService,
		handler.NewCategoryHandler,
	),
)
