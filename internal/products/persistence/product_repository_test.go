package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/common/types"
	catModel "github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type ProductRepoTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	db        *gorm.DB
	repo      ProductRepository
}

func (s *ProductRepoTestSuite) SetupSuite() {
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

	// Run migrations for product and category modules
	err = db.AutoMigrate(&model.Product{}, &catModel.Category{})
	s.NoError(err)

	s.repo = NewProductRepository(db, zap.NewNop())
}

func (s *ProductRepoTestSuite) TearDownSuite() {
	if s.container != nil {
		s.container.Terminate(context.Background())
	}
}

func (s *ProductRepoTestSuite) SetupTest() {
	if s.db == nil {
		return
	}
	// Clean tables before each test
	s.db.Exec("TRUNCATE TABLE products RESTART IDENTITY CASCADE")
}

func (s *ProductRepoTestSuite) TestCreateAndGet() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	p := &model.Product{
		Name: "Test Phone",
		Slug: "test-phone",
		SKU:  "PHN-001",
		Price: 500.00,
	}

	err := s.repo.Create(ctx, p)
	s.NoError(err)
	s.NotZero(p.ID)

	// Get by ID
	found, err := s.repo.GetByID(ctx, p.ID)
	s.NoError(err)
	s.Equal("Test Phone", found.Name)

	// Get by SKU
	found, err = s.repo.FindBySKU(ctx, "PHN-001")
	s.NoError(err)
	s.Equal(p.ID, found.ID)

	// Get by Slug
	found, err = s.repo.FindBySlug(ctx, "test-phone")
	s.NoError(err)
	s.Equal(p.ID, found.ID)
}

func (s *ProductRepoTestSuite) TestListFiltering() {
	if s.db == nil {
		s.T().Skip("docker not available")
	}
	ctx := context.Background()
	
	// Seed 3 products
	err1 := s.repo.Create(ctx, &model.Product{Name: "Apple iPhone", Brand: "Apple", Price: 1000, CategoryID: 1, IsActive: true, SKU: "SKU1", Slug: "slug1"})
	err2 := s.repo.Create(ctx, &model.Product{Name: "Samsung Galaxy", Brand: "Samsung", Price: 800, CategoryID: 1, IsActive: true, SKU: "SKU2", Slug: "slug2"})
	err3 := s.repo.Create(ctx, &model.Product{Name: "Apple Mac", Brand: "Apple", Price: 2000, CategoryID: 2, IsActive: true, SKU: "SKU3", Slug: "slug3"})
	
	s.NoError(err1)
	s.NoError(err2)
	s.NoError(err3)

	pageSize := 10
	sortBy := types.SortBy{Field: "id", Order: "ASC"}

	// 1. Filter by Brand
	products, _, err := s.repo.ListProducts(ctx, "brand = 'Apple'", &pageSize, nil, sortBy)
	s.NoError(err)
	s.Len(products, 2)

	// 2. Filter by Price Range
	products, _, err = s.repo.ListProducts(ctx, "price < 1500", &pageSize, nil, sortBy)
	s.NoError(err)
	s.Len(products, 2)
}

func TestProductRepoSuite(t *testing.T) {
	suite.Run(t, new(ProductRepoTestSuite))
}
