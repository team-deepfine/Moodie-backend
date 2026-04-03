package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
	"moodie-backend/internal/repository"
)

type TagService interface {
	List(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error)
	Create(ctx context.Context, userID uuid.UUID, name string) (*model.Tag, error)
}

type tagService struct {
	tagRepo repository.TagRepository
}

func NewTagService(tagRepo repository.TagRepository) TagService {
	return &tagService{tagRepo: tagRepo}
}

func (s *tagService) List(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error) {
	defaults, err := s.tagRepo.FindDefaults(ctx)
	if err != nil {
		return nil, fmt.Errorf("find default tags: %w", err)
	}

	customs, err := s.tagRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find custom tags: %w", err)
	}

	return append(defaults, customs...), nil
}

func (s *tagService) Create(ctx context.Context, userID uuid.UUID, name string) (*model.Tag, error) {
	if name == "" {
		return nil, fmt.Errorf("tag name required: %w", model.ErrInvalidInput)
	}

	id, _ := uuid.NewV7()
	tag := &model.Tag{
		ID:     id,
		Name:   name,
		UserID: &userID,
	}

	if err := s.tagRepo.Create(ctx, tag); err != nil {
		return nil, fmt.Errorf("create tag: %w", err)
	}
	return tag, nil
}
