package auth

import (
	"github.com/ecommerce/backend/internal/auth/handler"
	"github.com/ecommerce/backend/internal/auth/service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		service.NewAuthService,
		handler.NewAuthHandler,
	),
)
