package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/orders/model"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type OrderRepoTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	db        *gorm.DB
	repo      OrderRepository
}

func (s *OrderRepoTestSuite) SetupSuite() {
	ctx := context.Background()

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(15*time.Second)),
	)
	if err != nil {
		s.T().Skipf("skipping integration test: docker not available: %v", err)
		return
	}
	s.container = pgContainer

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	s.NoError(err)

	db, err := gorm.Open(gormpostgres.Open(connStr), &gorm.Config{})
	s.NoError(err)
	s.db = db

	err = db.AutoMigrate(&model.Order{}, &model.OrderItem{}, &model.OrderStatusHistory{})
	s.NoError(err)

	s.repo = NewOrderRepository(db, zap.NewNop())
}

func (s *OrderRepoTestSuite) TearDownSuite() {
	if s.container != nil {
		s.container.Terminate(context.Background())
	}
}

func (s *OrderRepoTestSuite) SetupTest() {
	if s.db == nil {
		return
	}
	s.db.Exec("TRUNCATE TABLE orders, order_items, order_status_histories RESTART IDENTITY CASCADE")
}

func (s *OrderRepoTestSuite) TestCreateOrder() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	order := &model.Order{
		UserID:      1,
		TotalAmount: 100.0,
		Status:      "PENDING",
		Items: []model.OrderItem{
			{ProductID: 101, Quantity: 2, UnitPrice: 50.0},
		},
	}

	err := s.repo.Create(ctx, order)
	s.NoError(err)
	s.NotZero(order.ID)

	found, err := s.repo.GetOrderWithDetails(ctx, order.ID)
	s.NoError(err)
	s.Len(found.Items, 1)
	s.Equal(uint(101), found.Items[0].ProductID)
}

func TestOrderRepoSuite(t *testing.T) {
	suite.Run(t, new(OrderRepoTestSuite))
}

