package users

import (
	"github.com/ecommerce/backend/internal/users/handler"
	"github.com/ecommerce/backend/internal/users/persistence"
	"github.com/ecommerce/backend/internal/users/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		persistence.NewUserRepository,
		service.NewUserService,
		handler.NewUserHandler,
	),
)
