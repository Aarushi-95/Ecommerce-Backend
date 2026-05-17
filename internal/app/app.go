package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ecommerce/backend/internal/common/config"
	"github.com/ecommerce/backend/internal/common/logger"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/notification"
	"github.com/ecommerce/backend/pkg/database"
	"github.com/ecommerce/backend/pkg/cache"
	jwtpkg "github.com/ecommerce/backend/pkg/jwt"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	// Domain modules
	"github.com/ecommerce/backend/internal/auth"
	authHandler "github.com/ecommerce/backend/internal/auth/handler"
	"github.com/ecommerce/backend/internal/users"
	userHandler "github.com/ecommerce/backend/internal/users/handler"
	"github.com/ecommerce/backend/internal/categories"
	catHandler "github.com/ecommerce/backend/internal/categories/handler"
	"github.com/ecommerce/backend/internal/products"
	prodHandler "github.com/ecommerce/backend/internal/products/handler"
	"github.com/ecommerce/backend/internal/inventory"
	invHandler "github.com/ecommerce/backend/internal/inventory/handler"
	"github.com/ecommerce/backend/internal/cart"
	cartHandler "github.com/ecommerce/backend/internal/cart/handler"
	"github.com/ecommerce/backend/internal/orders"
	orderHandler "github.com/ecommerce/backend/internal/orders/handler"
	"github.com/ecommerce/backend/internal/payments"
	payHandler "github.com/ecommerce/backend/internal/payments/handler"

	// Models for migration
	userModel "github.com/ecommerce/backend/internal/users/model"
	catModel "github.com/ecommerce/backend/internal/categories/model"
	prodModel "github.com/ecommerce/backend/internal/products/model"
	invModel "github.com/ecommerce/backend/internal/inventory/model"
	cartModel "github.com/ecommerce/backend/internal/cart/model"
	orderModel "github.com/ecommerce/backend/internal/orders/model"
	payModel "github.com/ecommerce/backend/internal/payments/model"
	cartServer "github.com/ecommerce/backend/internal/cart/server"
	userServer "github.com/ecommerce/backend/internal/users/server"
	catServer "github.com/ecommerce/backend/internal/categories/server"
	orderServer "github.com/ecommerce/backend/internal/orders/server"
	invServer "github.com/ecommerce/backend/internal/inventory/server"
	productServer "github.com/ecommerce/backend/internal/products/server"
	payServer "github.com/ecommerce/backend/internal/payments/server"
	authServer "github.com/ecommerce/backend/internal/auth/server"
)

func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	return logger.New(cfg.LogLevel, cfg.AppName)
}

func NewDatabase(cfg *config.Config, logger *zap.Logger) (*gorm.DB, error) {
	opts := database.DefaultOptions(cfg.DSN())
	return database.New(opts)
}

func NewCache(cfg *config.Config, logger *zap.Logger) (cache.Gateway, error) {
	if cfg.AppEnv == "test" {
		return &cache.NoopGateway{}, nil
	}
	return cache.NewRedisGateway(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
}

func NewJWTManager(cfg *config.Config) *jwtpkg.Manager {
	return jwtpkg.NewManager(cfg.JWTSecret, cfg.JWTExpiryMinutes, cfg.JWTRefreshDays)
}

func NewHTTPServer(lc fx.Lifecycle, cfg *config.Config, logger *zap.Logger, router *gin.Engine) *http.Server {
	srv := &http.Server{
		Addr:    cfg.ServerAddr(),
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting HTTP server", zap.String("addr", srv.Addr))
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Error("HTTP server failed", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping HTTP server")
			return srv.Shutdown(ctx)
		},
	})

	return srv
}

func NewRouter(
	logger *zap.Logger,
	cfg *config.Config,
	jwtManager *jwtpkg.Manager,
	// Handlers
	ah *authHandler.AuthHandler,
	uh *userHandler.UserHandler,
	ch *catHandler.CategoryHandler,
	ph *prodHandler.ProductHandler,
	ih *invHandler.InventoryHandler,
	cth *cartHandler.CartHandler,
	oh *orderHandler.OrderHandler,
	pyh *payHandler.PaymentHandler,
) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.CorrelationID())
	r.Use(middleware.RequestLogger(logger))
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.TokenParser(jwtManager))
	r.Use(middleware.CacheRequestBody())

	authGroup := r.Group("")
	authServer.RegisterHandlers(authGroup, authServer.NewStrictHandler(ah, nil))
	userGroup := r.Group("", middleware.AuthRequired())
	userServer.RegisterHandlers(userGroup, userServer.NewStrictHandler(uh, nil))
	catGroup := r.Group("")
	catServer.RegisterHandlers(catGroup, catServer.NewStrictHandler(ch, nil))
	prodGroup := r.Group("")
	productServer.RegisterHandlers(prodGroup, productServer.NewStrictHandler(ph, nil))
	invGroup := r.Group("", middleware.AuthRequired())
	invServer.RegisterHandlers(invGroup, invServer.NewStrictHandler(ih, nil))
	cartGroup := r.Group("", middleware.AuthRequired(), middleware.RoleRequired("CUSTOMER"))
	cartServer.RegisterHandlers(cartGroup, cartServer.NewStrictHandler(cth, nil))
	orderGroup := r.Group("", middleware.AuthRequired())
	orderServer.RegisterHandlers(orderGroup, orderServer.NewStrictHandler(oh, nil))
	payGroup := r.Group("", middleware.AuthRequired())
	payServer.RegisterHandlers(payGroup, payServer.NewStrictHandler(pyh, nil))

	// API Documentation
	r.GET("/docs", func(c *gin.Context) {
		html := `
		<!doctype html>
		<html>
		  <head>
			<title>ECommerce API Reference</title>
			<meta charset="utf-8" />
			<meta name="viewport" content="width=device-width, initial-scale=1" />
			<style> body { margin: 0; } </style>
		  </head>
		  <body>
			<script id="api-reference" data-url="/api/openapi.yaml"></script>
			<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
		  </body>
		</html>`
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	})

	r.StaticFile("/api/openapi.yaml", "./api/openapi.yaml")

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

func Migrate(db *gorm.DB, logger *zap.Logger) error {
	logger.Info("Running database migrations")
	err := db.AutoMigrate(
		&userModel.User{},
		&userModel.Address{},
		&catModel.Category{},
		&prodModel.Product{},
		&invModel.Inventory{},
		&invModel.InventoryLog{},
		&cartModel.Cart{},
		&cartModel.CartItem{},
		&orderModel.Order{},
		&orderModel.OrderItem{},
		&orderModel.OrderStatusHistory{},
		&payModel.Payment{},
	)
	if err != nil {
		return err
	}

	// Seed Initial Admin if no admin exists
	var adminCount int64
	db.Model(&userModel.User{}).Where("role = ?", "ADMIN").Count(&adminCount)
	if adminCount == 0 {
		logger.Info("Seeding initial admin user")
		password, _ := bcrypt.GenerateFromPassword([]byte("admin123456"), bcrypt.DefaultCost)
		admin := &userModel.User{
			FirstName: "System",
			LastName:  "Admin",
			Email:     "admin@ecommerce.com",
			Password:  string(password),
			Role:      "ADMIN",
			IsActive:  true,
		}
		if err := db.Create(admin).Error; err != nil {
			logger.Error("Failed to seed admin user", zap.Error(err))
		} else {
			logger.Info("Initial admin seeded: admin@ecommerce.com / admin123456")
		}
	}

	// Sync PostgreSQL sequences to MAX(id) for each table so new rows always
	// get the next sequential integer, even after deletes or rolled-back inserts.
	tableColumns := [][2]string{
		{"users", "id"},
		{"addresses", "id"},
		{"categories", "id"},
		{"products", "id"},
		{"inventories", "id"},
		{"inventory_logs", "id"},
		{"carts", "id"},
		{"cart_items", "id"},
		{"orders", "id"},
		{"order_items", "id"},
		{"order_status_history", "id"},
		{"payments", "id"},
	}
	for _, tc := range tableColumns {
		table, col := tc[0], tc[1]
		sql := fmt.Sprintf(`
			DO $$
			DECLARE seq TEXT;
			BEGIN
				seq := pg_get_serial_sequence('%s', '%s');
				IF seq IS NOT NULL THEN
					PERFORM setval(
						seq,
						CASE WHEN (SELECT COUNT(*) FROM "%s") = 0
							THEN 1
							ELSE (SELECT MAX(%s) FROM "%s")
						END,
						(SELECT COUNT(*) FROM "%s") > 0
					);
				END IF;
			END $$;`, table, col, table, col, table, table)
		if err := db.Exec(sql).Error; err != nil {
			logger.Warn("sequence sync skipped", zap.String("table", table), zap.Error(err))
		}
	}

	return nil
}

var CommonModule = fx.Options(
	fx.Provide(
		config.Load,
		NewLogger,
		NewDatabase,
		NewCache,
		NewJWTManager,
		repository.NewTxManager,
		notification.NewNotificationService,
		NewRouter,
	),
	fx.Invoke(Migrate, NewHTTPServer),
)

var AppModule = fx.Options(
	CommonModule,
	auth.Module,
	users.Module,
	categories.Module,
	products.Module,
	inventory.Module,
	cart.Module,
	orders.Module,
	payments.Module,
)
