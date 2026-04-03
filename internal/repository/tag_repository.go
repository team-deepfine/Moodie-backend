package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"moodie-backend/internal/model"
)

type TagRepository interface {
	Create(ctx context.Context, tag *model.Tag) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Tag, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error)
	FindDefaults(ctx context.Context) ([]*model.Tag, error)
}

type tagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

func (r *tagRepository) Create(ctx context.Context, tag *model.Tag) error {
	return r.db.WithContext(ctx).Create(tag).Error
}

func (r *tagRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Tag, error) {
	var tag model.Tag
	err := r.db.WithContext(ctx).Where("id = ?", id.String()).First(&tag).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &tag, nil
}

func (r *tagRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error) {
	var tags []*model.Tag
	err := r.db.WithContext(ctx).Where("user_id = ?", userID.String()).Find(&tags).Error
	return tags, err
}

func (r *tagRepository) FindDefaults(ctx context.Context) ([]*model.Tag, error) {
	var tags []*model.Tag
	err := r.db.WithContext(ctx).Where("is_default = ?", true).Find(&tags).Error
	return tags, err
}
