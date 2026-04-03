package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
	"moodie-backend/internal/repository"
)

var nicknameRegexp = regexp.MustCompile(`^[a-zA-Z0-9가-힣_]{2,12}$`)
var notificationTimeRegexp = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

var validLanguages = map[string]bool{
	"ko": true,
	"en": true,
	"ja": true,
}

var adjectives = []string{"잔잔한", "포근한", "눈부신", "쓸쓸한", "먹먹한", "따뜻한", "고요한", "맑은"}
var nouns = []string{"무드", "하늘", "바람", "구름", "노을", "별빛", "달빛", "파도"}

type UserService interface {
	CheckNickname(ctx context.Context, nickname string) (bool, error)
	RandomNickname(ctx context.Context) (string, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, nickname *string, profileImageURL *string, preferredLanguage *string) (*model.User, error)
	UpdateNotificationSettings(ctx context.Context, userID uuid.UUID, notificationTime *string, notificationEnabled *bool, deviceToken *string) (*model.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) CheckNickname(ctx context.Context, nickname string) (bool, error) {
	if !nicknameRegexp.MatchString(nickname) {
		return false, fmt.Errorf("invalid nickname format: %w", model.ErrInvalidInput)
	}

	_, err := s.userRepo.FindByNickname(ctx, nickname)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

func (s *userService) RandomNickname(ctx context.Context) (string, error) {
	for range 10 {
		adj := adjectives[rand.Intn(len(adjectives))]
		noun := nouns[rand.Intn(len(nouns))]
		num := strconv.Itoa(rand.Intn(900) + 100) // 100-999

		nickname := adj + noun + num
		// Ensure 2~12 char limit
		runes := []rune(nickname)
		if len(runes) > 12 {
			nickname = string(runes[:12])
		}

		_, err := s.userRepo.FindByNickname(ctx, nickname)
		if errors.Is(err, model.ErrNotFound) {
			return nickname, nil
		}
	}
	return "", fmt.Errorf("failed to generate unique nickname: %w", model.ErrDuplicate)
}

func (s *userService) UpdateProfile(ctx context.Context, userID uuid.UUID, nickname *string, profileImageURL *string, preferredLanguage *string) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if nickname != nil {
		if !nicknameRegexp.MatchString(*nickname) {
			return nil, fmt.Errorf("invalid nickname format: %w", model.ErrInvalidInput)
		}
		existing, findErr := s.userRepo.FindByNickname(ctx, *nickname)
		if findErr == nil && existing.ID != userID {
			return nil, fmt.Errorf("nickname duplicate: %w", model.ErrDuplicate)
		}
		user.Nickname = *nickname
	}

	if profileImageURL != nil {
		user.ProfileImageURL = profileImageURL
	}

	if preferredLanguage != nil {
		if !validLanguages[*preferredLanguage] {
			return nil, fmt.Errorf("invalid language: %w", model.ErrInvalidInput)
		}
		user.PreferredLanguage = preferredLanguage
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}

func (s *userService) UpdateNotificationSettings(ctx context.Context, userID uuid.UUID, notificationTime *string, notificationEnabled *bool, deviceToken *string) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if notificationTime != nil {
		if !notificationTimeRegexp.MatchString(*notificationTime) {
			return nil, fmt.Errorf("invalid notification_time format: %w", model.ErrInvalidInput)
		}
		user.NotificationTime = notificationTime
	}
	if notificationEnabled != nil {
		user.NotificationEnabled = *notificationEnabled
	}
	if deviceToken != nil {
		user.DeviceToken = deviceToken
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("update notification settings: %w", err)
	}
	return user, nil
}
