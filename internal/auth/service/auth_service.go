// Package service contains the authentication business logic.
package service

import (
	"context"
	"fmt"

	"github.com/ecommerce/backend/internal/auth/model"
	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/config"
	userModel "github.com/ecommerce/backend/internal/users/model"
	userService "github.com/ecommerce/backend/internal/users/service"
	jwtpkg "github.com/ecommerce/backend/pkg/jwt"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

//go:generate mockgen -source=auth_service.go -destination=auth_service_mock.go -package=service

// AuthService handles registration, login, and token refresh.
type AuthService interface {
	Register(ctx context.Context, req model.RegisterRequest) (*model.TokenResponse, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.TokenResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*model.TokenResponse, error)
}

type authServiceImpl struct {
	userService userService.UserService
	jwtManager  *jwtpkg.Manager
	logger      *zap.Logger
	expiryMins  int
}

// NewAuthService constructs an AuthService.
func NewAuthService(
	userSvc userService.UserService,
	jwtManager *jwtpkg.Manager,
	logger *zap.Logger,
	cfg *config.Config,
) AuthService {
	return &authServiceImpl{
		userService: userSvc,
		jwtManager:  jwtManager,
		logger:      logger,
		expiryMins:  cfg.JWTExpiryMinutes,
	}
}

func (s *authServiceImpl) Register(ctx context.Context, req model.RegisterRequest) (*model.TokenResponse, error) {
	userReq := userModel.CreateUserRequest{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
		Phone:     req.Phone,
	}

	userResp, err := s.userService.CreateUser(ctx, userReq)
	if err != nil {
		return nil, err
	}

	return s.issueTokens(userResp.ID, userResp.Email, userResp.Role)
}

func (s *authServiceImpl) Login(ctx context.Context, req model.LoginRequest) (*model.TokenResponse, error) {
	user, err := s.userService.GetUserByEmail(ctx, req.Email)
	if err != nil {
		// Return generic message to avoid email enumeration
		return nil, apperror.NewUnauthorizedError("invalid email or password")
	}

	if !user.IsActive {
		return nil, apperror.NewForbiddenError("account is deactivated")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, apperror.NewUnauthorizedError("invalid email or password")
	}

	return s.issueTokens(user.ID, user.Email, user.Role)
}

func (s *authServiceImpl) RefreshToken(ctx context.Context, refreshToken string) (*model.TokenResponse, error) {
	claims, err := s.jwtManager.ValidateToken(refreshToken)
	if err != nil {
		return nil, apperror.NewUnauthorizedError("invalid or expired refresh token")
	}

	// Verify the user still exists and is active
	user, err := s.userService.GetUserByEmail(ctx, claims.Email)
	if err != nil {
		return nil, apperror.NewUnauthorizedError("user not found")
	}
	if !user.IsActive {
		return nil, apperror.NewForbiddenError("account is deactivated")
	}

	return s.issueTokens(user.ID, user.Email, user.Role)
}

func (s *authServiceImpl) issueTokens(userID uint, email, role string) (*model.TokenResponse, error) {
	accessToken, err := s.jwtManager.GenerateAccessToken(userID, email, role)
	if err != nil {
		return nil, fmt.Errorf("auth: generate access token: %w", err)
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(userID, email, role)
	if err != nil {
		return nil, fmt.Errorf("auth: generate refresh token: %w", err)
	}

	return &model.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    s.expiryMins * 60,
	}, nil
}
