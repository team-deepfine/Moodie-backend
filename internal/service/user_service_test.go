package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
)

// ---------------------------------------------------------------------------
// CheckNickname
// ---------------------------------------------------------------------------

func TestCheckNickname_Available(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	available, err := svc.CheckNickname(context.Background(), "hello123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !available {
		t.Error("expected nickname to be available")
	}
}

func TestCheckNickname_Taken(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{
		ID:             id,
		Nickname:       "taken",
		AuthProvider:   "apple",
		AuthProviderID: "x",
		Timezone:       "Asia/Seoul",
	})
	svc := NewUserService(repo)

	available, err := svc.CheckNickname(context.Background(), "taken")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if available {
		t.Error("expected nickname to be unavailable")
	}
}

// AD-012: 2자 경계값
func TestCheckNickname_TwoChars_Valid(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	available, err := svc.CheckNickname(context.Background(), "ab")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !available {
		t.Error("2-char nickname should be valid")
	}
}

func TestCheckNickname_OneChar_Invalid(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	_, err := svc.CheckNickname(context.Background(), "a")
	if err == nil {
		t.Fatal("expected error for 1-char nickname")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-012: 12자 경계값
func TestCheckNickname_TwelveChars_Valid(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	available, err := svc.CheckNickname(context.Background(), "abcdefghijkl") // 12 chars
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !available {
		t.Error("12-char nickname should be valid")
	}
}

func TestCheckNickname_ThirteenChars_Invalid(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	_, err := svc.CheckNickname(context.Background(), "abcdefghijklm") // 13 chars
	if err == nil {
		t.Fatal("expected error for 13-char nickname")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestCheckNickname_EmptyString_Invalid(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	_, err := svc.CheckNickname(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty nickname")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestCheckNickname_InvalidChars(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	cases := []string{"hi!", "hello world", "nick@name", "한글ok!", "nick#1"}
	for _, tc := range cases {
		_, err := svc.CheckNickname(context.Background(), tc)
		if err == nil {
			t.Errorf("expected error for invalid nickname %q", tc)
		}
		if !errors.Is(err, model.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for %q, got: %v", tc, err)
		}
	}
}

func TestCheckNickname_KoreanEnglishUnderscore_Valid(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	cases := []string{"한글닉", "hello_123", "아_bc12", "잔잔한"}
	for _, tc := range cases {
		available, err := svc.CheckNickname(context.Background(), tc)
		if err != nil {
			t.Errorf("unexpected error for %q: %v", tc, err)
		}
		if !available {
			t.Errorf("expected %q to be available", tc)
		}
	}
}

// ---------------------------------------------------------------------------
// RandomNickname
// ---------------------------------------------------------------------------

func TestRandomNickname_Success(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	nickname, err := svc.RandomNickname(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if nickname == "" {
		t.Error("expected non-empty nickname")
	}
	runes := []rune(nickname)
	if len(runes) < 2 || len(runes) > 12 {
		t.Errorf("nickname %q length %d out of range 2~12", nickname, len(runes))
	}
}

func TestRandomNickname_AllTaken_ReturnsError(t *testing.T) {
	repo := newMockUserRepo()

	// Force FindByNickname to always return a user (never ErrNotFound)
	repo.findByNickErr = nil
	// We'll override via a custom approach: seed a user with all possible combos is impractical,
	// instead use a custom mockUserRepo that always returns a user for FindByNickname
	alwaysTakenRepo := &alwaysTakenNickRepo{mockUserRepo: newMockUserRepo()}
	svc := NewUserService(alwaysTakenRepo)

	_, err := svc.RandomNickname(context.Background())
	if err == nil {
		t.Fatal("expected error when all nicknames are taken")
	}
	if !errors.Is(err, model.ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got: %v", err)
	}
}

// alwaysTakenNickRepo overrides FindByNickname to always return a user (nickname always taken)
type alwaysTakenNickRepo struct {
	*mockUserRepo
}

func (r *alwaysTakenNickRepo) FindByNickname(_ context.Context, nickname string) (*model.User, error) {
	id, _ := uuid.NewV7()
	return &model.User{ID: id, Nickname: nickname}, nil
}

// ---------------------------------------------------------------------------
// UpdateProfile
// ---------------------------------------------------------------------------

func TestUpdateProfile_Nickname_Success(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{
		ID:             id,
		AuthProvider:   "apple",
		AuthProviderID: "x",
		Timezone:       "Asia/Seoul",
	})
	svc := NewUserService(repo)

	user, err := svc.UpdateProfile(context.Background(), id, strPtr("newnick"), nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Nickname != "newnick" {
		t.Errorf("expected nickname=newnick, got %q", user.Nickname)
	}
}

func TestUpdateProfile_Nickname_TooShort(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	_, err := svc.UpdateProfile(context.Background(), id, strPtr("a"), nil, nil)
	if err == nil {
		t.Fatal("expected error for 1-char nickname")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestUpdateProfile_Nickname_TooLong(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	_, err := svc.UpdateProfile(context.Background(), id, strPtr("abcdefghijklm"), nil, nil) // 13 chars
	if err == nil {
		t.Fatal("expected error for 13-char nickname")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestUpdateProfile_Nickname_Duplicate_OtherUser(t *testing.T) {
	repo := newMockUserRepo()
	id1, _ := uuid.NewV7()
	id2, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id1, Nickname: "existing", AuthProvider: "apple", AuthProviderID: "a1", Timezone: "Asia/Seoul"})
	repo.seed(&model.User{ID: id2, AuthProvider: "apple", AuthProviderID: "a2", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	_, err := svc.UpdateProfile(context.Background(), id2, strPtr("existing"), nil, nil)
	if err == nil {
		t.Fatal("expected error for duplicate nickname")
	}
	if !errors.Is(err, model.ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got: %v", err)
	}
}

func TestUpdateProfile_Nickname_SameUser_NoDuplicate(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, Nickname: "myname", AuthProvider: "apple", AuthProviderID: "a", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	// Setting same nickname as own should not error
	user, err := svc.UpdateProfile(context.Background(), id, strPtr("myname"), nil, nil)
	if err != nil {
		t.Fatalf("unexpected error setting own existing nickname: %v", err)
	}
	if user.Nickname != "myname" {
		t.Errorf("expected nickname=myname, got %q", user.Nickname)
	}
}

func TestUpdateProfile_ProfileImageURL(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	imgURL := "https://cdn.example.com/img.jpg"
	user, err := svc.UpdateProfile(context.Background(), id, nil, &imgURL, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ProfileImageURL == nil || *user.ProfileImageURL != imgURL {
		t.Errorf("expected profile_image_url=%q", imgURL)
	}
}

func TestUpdateProfile_PreferredLanguage_Valid(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	for _, lang := range []string{"ko", "en", "ja"} {
		user, err := svc.UpdateProfile(context.Background(), id, nil, nil, strPtr(lang))
		if err != nil {
			t.Errorf("unexpected error for language %q: %v", lang, err)
		}
		if user == nil || user.PreferredLanguage == nil || *user.PreferredLanguage != lang {
			t.Errorf("expected preferred_language=%q", lang)
		}
	}
}

func TestUpdateProfile_PreferredLanguage_Invalid(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	_, err := svc.UpdateProfile(context.Background(), id, nil, nil, strPtr("fr"))
	if err == nil {
		t.Fatal("expected error for unsupported language")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestUpdateProfile_UserNotFound(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	unknownID, _ := uuid.NewV7()
	_, err := svc.UpdateProfile(context.Background(), unknownID, strPtr("nick"), nil, nil)
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestUpdateProfile_NilFields_NoChange(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	origNick := "original"
	repo.seed(&model.User{ID: id, Nickname: origNick, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	user, err := svc.UpdateProfile(context.Background(), id, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Nickname != origNick {
		t.Errorf("expected nickname to remain %q, got %q", origNick, user.Nickname)
	}
}

// AD-012: Korean nickname at 12-rune boundary
func TestUpdateProfile_Nickname_Korean12Runes_Valid(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	nick12 := strings.Repeat("가", 12) // 12 Korean runes = valid
	user, err := svc.UpdateProfile(context.Background(), id, &nick12, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error for 12-rune Korean nickname: %v", err)
	}
	if user.Nickname != nick12 {
		t.Errorf("expected nickname=%q, got %q", nick12, user.Nickname)
	}
}

// ---------------------------------------------------------------------------
// UpdateNotificationSettings
// ---------------------------------------------------------------------------

func TestUpdateNotificationSettings_Success(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	repo.seed(&model.User{ID: id, AuthProvider: "apple", AuthProviderID: "x", Timezone: "Asia/Seoul"})
	svc := NewUserService(repo)

	user, err := svc.UpdateNotificationSettings(context.Background(), id, strPtr("09:00"), boolPtr(true), strPtr("device-token-abc"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.NotificationTime == nil || *user.NotificationTime != "09:00" {
		t.Errorf("expected notification_time=09:00")
	}
	if !user.NotificationEnabled {
		t.Error("expected notification_enabled=true")
	}
	if user.DeviceToken == nil || *user.DeviceToken != "device-token-abc" {
		t.Errorf("expected device_token=device-token-abc")
	}
}

func TestUpdateNotificationSettings_Disable(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	enabled := true
	repo.seed(&model.User{
		ID:                  id,
		AuthProvider:        "apple",
		AuthProviderID:      "x",
		Timezone:            "Asia/Seoul",
		NotificationEnabled: enabled,
	})
	svc := NewUserService(repo)

	user, err := svc.UpdateNotificationSettings(context.Background(), id, nil, boolPtr(false), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.NotificationEnabled {
		t.Error("expected notification_enabled=false")
	}
}

func TestUpdateNotificationSettings_UserNotFound(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	unknownID, _ := uuid.NewV7()
	_, err := svc.UpdateNotificationSettings(context.Background(), unknownID, strPtr("10:00"), boolPtr(true), nil)
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestUpdateNotificationSettings_NilFields_NoChange(t *testing.T) {
	repo := newMockUserRepo()
	id, _ := uuid.NewV7()
	notifTime := "08:00"
	repo.seed(&model.User{
		ID:               id,
		AuthProvider:     "apple",
		AuthProviderID:   "x",
		Timezone:         "Asia/Seoul",
		NotificationTime: &notifTime,
	})
	svc := NewUserService(repo)

	user, err := svc.UpdateNotificationSettings(context.Background(), id, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.NotificationTime == nil || *user.NotificationTime != "08:00" {
		t.Errorf("expected notification_time to remain 08:00")
	}
}
