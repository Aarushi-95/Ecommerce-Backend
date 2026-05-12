package persistence

import (
	"context"
	"testing"

	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserRepoTestSuite struct {
	suite.Suite
	db   *gorm.DB
	repo UserRepository
}

func (s *UserRepoTestSuite) SetupSuite() {
	db, _ := testutils.SetupTestDB(s.T())
	s.db = db
	s.repo = NewUserRepository(db, zap.NewNop())
}

func (s *UserRepoTestSuite) SetupTest() {
	// Clean table before each test
	s.db.Exec("DELETE FROM addresses")
	s.db.Exec("DELETE FROM users")
}

func (s *UserRepoTestSuite) TestCreateAndGet() {
	ctx := context.Background()
	user := &model.User{
		FirstName: "Integration",
		LastName:  "Test",
		Email:     "test@integration.com",
		Password:  "hashed",
	}

	err := s.repo.Create(ctx, user)
	assert.NoError(s.T(), err)
	assert.NotZero(s.T(), user.ID)

	found, err := s.repo.GetByID(ctx, user.ID)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), user.Email, found.Email)
}

func (s *UserRepoTestSuite) TestFindByEmail() {
	ctx := context.Background()
	email := "find@me.com"
	user := &model.User{
		FirstName: "Find",
		LastName:  "Me",
		Email:     email,
		Password:  "secret",
	}

	_ = s.repo.Create(ctx, user)

	found, err := s.repo.FindByEmail(ctx, email)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), user.ID, found.ID)

	_, err = s.repo.FindByEmail(ctx, "nonexistent@example.com")
	assert.Error(s.T(), err)
	assert.Equal(s.T(), gorm.ErrRecordNotFound, err)
}

func TestUserRepoIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	suite.Run(t, new(UserRepoTestSuite))
}
