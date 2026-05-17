package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type CategoryRepoTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	db        *gorm.DB
	repo      CategoryRepository
}

func (s *CategoryRepoTestSuite) SetupSuite() {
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

	err = db.AutoMigrate(&model.Category{})
	s.NoError(err)

	s.repo = NewCategoryRepository(db, zap.NewNop())
}

func (s *CategoryRepoTestSuite) TearDownSuite() {
	if s.container != nil {
		s.container.Terminate(context.Background())
	}
}

func (s *CategoryRepoTestSuite) SetupTest() {
	if s.db == nil {
		return
	}
	s.db.Exec("TRUNCATE TABLE categories RESTART IDENTITY CASCADE")
}

func (s *CategoryRepoTestSuite) TestHierarchy() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()

	// 1. Create Parent
	parent := &model.Category{
		Name: "Electronics",
		Slug: "electronics",
	}
	err := s.repo.Create(ctx, parent)
	s.NoError(err)

	// 2. Create Child
	child := &model.Category{
		Name:     "Laptops",
		Slug:     "laptops",
		ParentID: &parent.ID,
	}
	err = s.repo.Create(ctx, child)
	s.NoError(err)

	// 3. Get with Children
	found, err := s.repo.GetByID(ctx, parent.ID)
	s.NoError(err)
	s.Equal("Electronics", found.Name)
}

func TestCategoryRepoSuite(t *testing.T) {
	suite.Run(t, new(CategoryRepoTestSuite))
}
