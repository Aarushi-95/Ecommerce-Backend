package testutils

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"

	// Models for migration
	userModel "github.com/ecommerce/backend/internal/users/model"
	catModel "github.com/ecommerce/backend/internal/categories/model"
	prodModel "github.com/ecommerce/backend/internal/products/model"
	invModel "github.com/ecommerce/backend/internal/inventory/model"
	cartModel "github.com/ecommerce/backend/internal/cart/model"
	orderModel "github.com/ecommerce/backend/internal/orders/model"
	payModel "github.com/ecommerce/backend/internal/payments/model"
)

// SetupTestDB initializes a PostgreSQL container and returns a GORM DB connection.
// It also handles cleanup by registering a t.Cleanup function.
func SetupTestDB(t *testing.T) (*gorm.DB, *postgres.PostgresContainer) {
	ctx := context.Background()

	dbName := "test_db"
	dbUser := "postgres"
	dbPassword := "password"

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(15*time.Second)),
	)
	if err != nil {
		t.Skipf("skipping e2e test: docker not available: %s", err)
	}

	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			log.Printf("failed to terminate container: %s", err)
		}
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get connection string: %s", err)
	}

	db, err := gorm.Open(gormpostgres.Open(connStr), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to database: %s", err)
	}

	// Auto-migrate all models
	err = db.AutoMigrate(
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
		t.Fatalf("failed to migrate: %s", err)
	}

	return db, pgContainer
}
