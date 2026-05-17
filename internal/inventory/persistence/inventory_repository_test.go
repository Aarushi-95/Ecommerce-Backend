package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type InventoryRepoTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	db        *gorm.DB
	repo      InventoryRepository
}

func (s *InventoryRepoTestSuite) SetupSuite() {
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

	err = db.AutoMigrate(&model.Inventory{}, &model.InventoryLog{})
	if err != nil {
		s.T().Fatalf("failed to migrate: %s", err)
	}

	s.container = postgresContainer
	s.db = db
	s.repo = NewInventoryRepository(db, zap.NewNop())
}

func (s *InventoryRepoTestSuite) TearDownSuite() {
	if s.container == nil {
		return
	}
	s.container.Terminate(context.Background())
}

func (s *InventoryRepoTestSuite) SetupTest() {
	if s.db == nil {
		return
	}
	s.db.Exec("DELETE FROM inventory_logs")
	s.db.Exec("DELETE FROM inventories")
}

func (s *InventoryRepoTestSuite) TestSetAndGet() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	inv := &model.Inventory{
		ProductID:      1,
		QuantityOnHand: 100,
	}

	err := s.repo.Create(ctx, inv)
	assert.NoError(s.T(), err)

	found, err := s.repo.FindByProductID(ctx, 1)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), int(100), found.QuantityOnHand)
}

func (s *InventoryRepoTestSuite) TestAddLog() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	inv := &model.Inventory{ProductID: 2, QuantityOnHand: 50}
	_ = s.repo.Create(ctx, inv)

	inventoryLog := &model.InventoryLog{
		InventoryID: inv.ID,
		ProductID:   2,
		Change:      -5,
		Reason:      "order",
	}

	err := s.repo.AddLog(ctx, inventoryLog)
	assert.NoError(s.T(), err)
	assert.NotZero(s.T(), inventoryLog.ID)
}

func TestInventoryRepoIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	suite.Run(t, new(InventoryRepoTestSuite))
}
