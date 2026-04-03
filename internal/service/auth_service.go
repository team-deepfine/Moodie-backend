package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
	"moodie-backend/internal/repository"
	jwtpkg "moodie-backend/pkg/jwt"
)

type AuthService interface {
	AppleSignIn(ctx context.Context, providerID string, email *string) (accessToken, refreshToken string, isNewUser bool, err error)
	RefreshToken(ctx context.Context, rawRefreshToken string) (newAccessToken, newRefreshToken string, err error)
}

type authService struct {
	userRepo         repository.UserRepository
	refreshTokenRepo repository.RefreshTokenRepository
	jwtService       *jwtpkg.Service
}

func NewAuthService(
	userRepo repository.UserRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	jwtService *jwtpkg.Service,
) AuthService {
	return &authService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtService:       jwtService,
	}
}

func (s *authService) AppleSignIn(ctx context.Context, providerID string, email *string) (string, string, bool, error) {
	// Check if user exists by auth provider
	user, err := s.userRepo.FindByAuthProvider(ctx, "apple", providerID)
	isNewUser := false

	if err != nil {
		if !errors.Is(err, model.ErrNotFound) {
			return "", "", false, fmt.Errorf("find by auth provider: %w", err)
		}

		// Check email conflict (AD-020)
		if email != nil && *email != "" {
			existingUser, findErr := s.userRepo.FindByEmail(ctx, *email)
			if findErr == nil && existingUser.AuthProvider != "apple" {
				return "", "", false, fmt.Errorf("email conflict: %w", model.ErrDuplicate)
			}
		}

		// Create new user
		id, _ := uuid.NewV7()
		user = &model.User{
			ID:             id,
			Email:          email,
			AuthProvider:   "apple",
			AuthProviderID: providerID,
			Timezone:       "Asia/Seoul",
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			return "", "", false, fmt.Errorf("create user: %w", err)
		}
		isNewUser = true
		slog.Info("new user created", "user_id", id, "provider", "apple")
	}

	// Update last_login_at
	now := time.Now()
	user.LastLoginAt = &now
	if err := s.userRepo.Update(ctx, user); err != nil {
		slog.Error("failed to update last_login_at", "error", err)
	}

	// Generate tokens
	accessToken, err := s.jwtService.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", false, fmt.Errorf("generate access token: %w", err)
	}

	rawRefresh, hashRefresh, expiresAt, err := s.jwtService.GenerateRefreshToken()
	if err != nil {
		return "", "", false, fmt.Errorf("generate refresh token: %w", err)
	}

	rtID, _ := uuid.NewV7()
	rt := &model.RefreshToken{
		ID:        rtID,
		UserID:    user.ID,
		TokenHash: hashRefresh,
		ExpiresAt: expiresAt,
	}
	if err := s.refreshTokenRepo.Create(ctx, rt); err != nil {
		return "", "", false, fmt.Errorf("save refresh token: %w", err)
	}

	return accessToken, rawRefresh, isNewUser, nil
}

func (s *authService) RefreshToken(ctx context.Context, rawRefreshToken string) (string, string, error) {
	hash := jwtpkg.HashToken(rawRefreshToken)

	existing, err := s.refreshTokenRepo.FindByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return "", "", fmt.Errorf("refresh token not found: %w", jwtpkg.ErrTokenInvalid)
		}
		return "", "", fmt.Errorf("find refresh token: %w", err)
	}

	if time.Now().After(existing.ExpiresAt) {
		_ = s.refreshTokenRepo.DeleteByHash(ctx, hash)
		return "", "", fmt.Errorf("refresh token expired: %w", jwtpkg.ErrTokenExpired)
	}

	// Rotation: delete old, create new
	_ = s.refreshTokenRepo.DeleteByHash(ctx, hash)

	accessToken, err := s.jwtService.GenerateAccessToken(existing.UserID)
	if err != nil {
		return "", "", fmt.Errorf("generate access token: %w", err)
	}

	rawRefresh, hashRefresh, expiresAt, err := s.jwtService.GenerateRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}

	rtID, _ := uuid.NewV7()
	rt := &model.RefreshToken{
		ID:        rtID,
		UserID:    existing.UserID,
		TokenHash: hashRefresh,
		ExpiresAt: expiresAt,
	}
	if err := s.refreshTokenRepo.Create(ctx, rt); err != nil {
		return "", "", fmt.Errorf("save refresh token: %w", err)
	}

	return accessToken, rawRefresh, nil
}
