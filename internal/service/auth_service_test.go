package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
	jwtpkg "moodie-backend/pkg/jwt"
)

func newTestJWTService() *jwtpkg.Service {
	return jwtpkg.NewService("test-secret-key-for-unit-tests-only")
}

// ---------------------------------------------------------------------------
// AppleSignIn
// ---------------------------------------------------------------------------

func TestAppleSignIn_NewUser(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())

	email := "new@example.com"
	accessToken, refreshToken, isNewUser, err := svc.AppleSignIn(context.Background(), "apple-id-001", &email)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNewUser {
		t.Error("expected isNewUser=true for brand-new provider ID")
	}
	if accessToken == "" {
		t.Error("expected non-empty access token")
	}
	if refreshToken == "" {
		t.Error("expected non-empty refresh token")
	}

	// user should be persisted
	if len(userRepo.users) != 1 {
		t.Errorf("expected 1 user in repo, got %d", len(userRepo.users))
	}
	// refresh token should be persisted
	if len(rtRepo.byHash) != 1 {
		t.Errorf("expected 1 refresh token in repo, got %d", len(rtRepo.byHash))
	}
}

func TestAppleSignIn_ExistingUser(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()

	existingID, _ := uuid.NewV7()
	email := "existing@example.com"
	userRepo.seed(&model.User{
		ID:             existingID,
		Email:          &email,
		AuthProvider:   "apple",
		AuthProviderID: "apple-id-existing",
		Timezone:       "Asia/Seoul",
	})

	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())
	_, _, isNewUser, err := svc.AppleSignIn(context.Background(), "apple-id-existing", &email)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isNewUser {
		t.Error("expected isNewUser=false for existing provider ID")
	}
}

func TestAppleSignIn_EmailConflict_DifferentProvider(t *testing.T) {
	// AD-020: same email but different auth_provider -> ErrDuplicate
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()

	email := "conflict@example.com"
	existingID, _ := uuid.NewV7()
	userRepo.seed(&model.User{
		ID:             existingID,
		Email:          &email,
		AuthProvider:   "kakao", // different provider
		AuthProviderID: "kakao-id-001",
		Timezone:       "Asia/Seoul",
	})

	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())
	_, _, _, err := svc.AppleSignIn(context.Background(), "apple-id-new", &email)

	if err == nil {
		t.Fatal("expected error for email conflict, got nil")
	}
	if !errors.Is(err, model.ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got: %v", err)
	}
}

func TestAppleSignIn_EmailConflict_SameProvider_NoError(t *testing.T) {
	// same email, same apple provider but different provider_id → still creates new user
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()

	email := "same@example.com"
	existingID, _ := uuid.NewV7()
	userRepo.seed(&model.User{
		ID:             existingID,
		Email:          &email,
		AuthProvider:   "apple",
		AuthProviderID: "apple-id-original",
		Timezone:       "Asia/Seoul",
	})

	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())
	_, _, isNewUser, err := svc.AppleSignIn(context.Background(), "apple-id-different", &email)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNewUser {
		t.Error("expected isNewUser=true for new provider_id even with same email+apple")
	}
}

func TestAppleSignIn_NilEmail_NoConflictCheck(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())

	_, _, isNewUser, err := svc.AppleSignIn(context.Background(), "apple-id-no-email", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNewUser {
		t.Error("expected isNewUser=true")
	}
}

func TestAppleSignIn_UserCreateError(t *testing.T) {
	userRepo := newMockUserRepo()
	userRepo.createErr = errors.New("db error")
	rtRepo := newMockRefreshTokenRepo()
	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())

	_, _, _, err := svc.AppleSignIn(context.Background(), "apple-id-fail", nil)
	if err == nil {
		t.Fatal("expected error when user create fails")
	}
}

func TestAppleSignIn_RefreshTokenCreateError(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	rtRepo.createErr = errors.New("db error")
	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())

	_, _, _, err := svc.AppleSignIn(context.Background(), "apple-id-rt-fail", nil)
	if err == nil {
		t.Fatal("expected error when refresh token create fails")
	}
}

// ---------------------------------------------------------------------------
// RefreshToken
// ---------------------------------------------------------------------------

func TestRefreshToken_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	jwtSvc := newTestJWTService()
	svc := NewAuthService(userRepo, rtRepo, jwtSvc)

	// first sign-in to get a valid refresh token
	_, rawRefresh, _, err := svc.AppleSignIn(context.Background(), "apple-id-rt-test", nil)
	if err != nil {
		t.Fatalf("sign-in failed: %v", err)
	}

	newAccess, newRefresh, err := svc.RefreshToken(context.Background(), rawRefresh)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newAccess == "" || newRefresh == "" {
		t.Error("expected non-empty tokens")
	}

	// old token must be deleted (rotation)
	oldHash := jwtpkg.HashToken(rawRefresh)
	if _, exists := rtRepo.byHash[oldHash]; exists {
		t.Error("expected old refresh token to be deleted after rotation")
	}
}

func TestRefreshToken_InvalidToken(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())

	_, _, err := svc.RefreshToken(context.Background(), "totally-invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
	if !errors.Is(err, jwtpkg.ErrTokenInvalid) {
		t.Errorf("expected ErrTokenInvalid, got: %v", err)
	}
}

func TestRefreshToken_ExpiredToken(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	svc := NewAuthService(userRepo, rtRepo, newTestJWTService())

	userID, _ := uuid.NewV7()
	rtID, _ := uuid.NewV7()
	raw := "some-raw-token"
	hash := jwtpkg.HashToken(raw)
	rtRepo.byHash[hash] = &model.RefreshToken{
		ID:        rtID,
		UserID:    userID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(-1 * time.Hour), // already expired
	}

	_, _, err := svc.RefreshToken(context.Background(), raw)
	if err == nil {
		t.Fatal("expected error for expired token")
	}
	if !errors.Is(err, jwtpkg.ErrTokenExpired) {
		t.Errorf("expected ErrTokenExpired, got: %v", err)
	}
}

func TestRefreshToken_Rotation_OldTokenDeleted(t *testing.T) {
	userRepo := newMockUserRepo()
	rtRepo := newMockRefreshTokenRepo()
	jwtSvc := newTestJWTService()
	svc := NewAuthService(userRepo, rtRepo, jwtSvc)

	_, rawRefresh, _, _ := svc.AppleSignIn(context.Background(), "apple-rotate", nil)
	oldHash := jwtpkg.HashToken(rawRefresh)

	if _, ok := rtRepo.byHash[oldHash]; !ok {
		t.Fatal("setup: old refresh token not in repo")
	}

	svc.RefreshToken(context.Background(), rawRefresh)

	if _, ok := rtRepo.byHash[oldHash]; ok {
		t.Error("old refresh token should be deleted after rotation")
	}
}
