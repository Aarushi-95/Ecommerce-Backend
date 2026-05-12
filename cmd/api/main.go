package main

import (
	"github.com/ecommerce/backend/internal/app"
	"go.uber.org/fx"
)

func main() {
	fx.New(app.AppModule).Run()
}
