package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/cart/model"
	productModel "github.com/ecommerce/backend/internal/products/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type CartRepoTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	db        *gorm.DB
	repo      CartRepository
}

func (s *CartRepoTestSuite) SetupSuite() {
	ctx := context.Background()

	postgresContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(10*time.Second)),
	)
	if err != nil {
		s.T().Skipf("skipping integration test: docker not available: %s", err)
		return
	}

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		s.T().Fatalf("failed to get connection string: %s", err)
	}

	db, err := gorm.Open(gormpostgres.Open(connStr), &gorm.Config{})
	if err != nil {
		s.T().Fatalf("failed to connect to database: %s", err)
	}

	err = db.AutoMigrate(&productModel.Product{}, &model.Cart{}, &model.CartItem{})
	if err != nil {
		s.T().Fatalf("failed to migrate: %s", err)
	}

	s.container = postgresContainer
	s.db = db
	s.repo = NewCartRepository(db, zap.NewNop())
}

func (s *CartRepoTestSuite) TearDownSuite() {
	if s.container == nil {
		return
	}
	ctx := context.Background()
	s.container.Terminate(ctx)
}

func (s *CartRepoTestSuite) SetupTest() {
	if s.db == nil {
		return
	}
	s.db.Exec("DELETE FROM cart_items")
	s.db.Exec("DELETE FROM carts")
	s.db.Exec("DELETE FROM products")

	// Seed product with ID 101 to satisfy foreign key constraint in CartItem
	s.db.Create(&productModel.Product{
		ID:         101,
		Name:       "Test Product",
		Slug:       "test-product",
		SKU:        "SKU-101",
		Price:      50.0,
		CategoryID: 1,
		SellerID:   1,
		IsActive:   true,
	})
}

func (s *CartRepoTestSuite) TestCreateAndFindByUser() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	cart := &model.Cart{UserID: 1}
	_ = s.repo.Create(ctx, cart)

	found, err := s.repo.FindByUserID(ctx, 1)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), uint(1), found.UserID)
}

func (s *CartRepoTestSuite) TestAddItem() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	cart := &model.Cart{UserID: 2}
	_ = s.repo.Create(ctx, cart)

	item := &model.CartItem{
		CartID:    cart.ID,
		ProductID: 101,
		Quantity:  2,
	}

	err := s.repo.AddItem(ctx, item)
	assert.NoError(s.T(), err)

	found, err := s.repo.GetItem(ctx, cart.ID, 101)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), 2, found.Quantity)
}

func TestCartRepoIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	suite.Run(t, new(CartRepoTestSuite))
}

