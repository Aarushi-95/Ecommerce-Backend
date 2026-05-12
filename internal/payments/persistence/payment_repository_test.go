package persistence

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PaymentRepoTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	db        *gorm.DB
	repo      PaymentRepository
}

func (s *PaymentRepoTestSuite) SetupSuite() {
	ctx := context.Background()

	postgresContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(10 * time.Second)),
	)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to get connection string: %s", err)
	}

	db, err := gorm.Open(gormpostgres.Open(connStr), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %s", err)
	}

	err = db.AutoMigrate(&model.Payment{})
	if err != nil {
		log.Fatalf("failed to migrate: %s", err)
	}

	s.container = postgresContainer
	s.db = db
	s.repo = NewPaymentRepository(db, zap.NewNop())
}

func (s *PaymentRepoTestSuite) TearDownSuite() {
	ctx := context.Background()
	if err := s.container.Terminate(ctx); err != nil {
		log.Fatalf("failed to terminate container: %s", err)
	}
}

func (s *PaymentRepoTestSuite) SetupTest() {
	s.db.Exec("DELETE FROM payments")
}

func (s *PaymentRepoTestSuite) TestCreateAndFindByRef() {
	ctx := context.Background()
	p := &model.Payment{
		OrderID:     1,
		ProviderRef: "TXN_999",
		Status:      "PENDING",
	}
	_ = s.repo.Create(ctx, p)

	found, err := s.repo.FindByProviderRef(ctx, "TXN_999")
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), uint(1), found.OrderID)
}

func TestPaymentRepoIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	suite.Run(t, new(PaymentRepoTestSuite))
}
