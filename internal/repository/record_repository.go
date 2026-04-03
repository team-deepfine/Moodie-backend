package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"moodie-backend/internal/model"
)

type RecordRepository interface {
	Create(ctx context.Context, record *model.EmotionRecord) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.EmotionRecord, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, cursor *uuid.UUID, limit int) ([]*model.EmotionRecord, error)
	Update(ctx context.Context, record *model.EmotionRecord) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByUserAndDate(ctx context.Context, userID uuid.UUID, date time.Time) (int64, error)
	FindByUserAndMonth(ctx context.Context, userID uuid.UUID, year, month int) ([]*model.EmotionRecord, error)
	ReplaceTags(ctx context.Context, recordID uuid.UUID, tagIDs []uuid.UUID) error
}

type recordRepository struct {
	db *gorm.DB
}

func NewRecordRepository(db *gorm.DB) RecordRepository {
	return &recordRepository{db: db}
}

func (r *recordRepository) Create(ctx context.Context, record *model.EmotionRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *recordRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.EmotionRecord, error) {
	var record model.EmotionRecord
	err := r.db.WithContext(ctx).Preload("Tags").Where("id = ?", id.String()).First(&record).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &record, nil
}

func (r *recordRepository) FindByUserID(ctx context.Context, userID uuid.UUID, cursor *uuid.UUID, limit int) ([]*model.EmotionRecord, error) {
	query := r.db.WithContext(ctx).
		Preload("Tags").
		Where("user_id = ?", userID.String()).
		Order("recorded_at DESC, id DESC").
		Limit(limit)

	if cursor != nil {
		var cursorRecord model.EmotionRecord
		if err := r.db.Where("id = ?", cursor.String()).First(&cursorRecord).Error; err == nil {
			query = query.Where(
				"(recorded_at < ? OR (recorded_at = ? AND id < ?))",
				cursorRecord.RecordedAt, cursorRecord.RecordedAt, cursor.String(),
			)
		}
	}

	var records []*model.EmotionRecord
	err := query.Find(&records).Error
	return records, err
}

func (r *recordRepository) Update(ctx context.Context, record *model.EmotionRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

func (r *recordRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id.String()).Delete(&model.EmotionRecord{}).Error
}

func (r *recordRepository) CountByUserAndDate(ctx context.Context, userID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db.WithContext(ctx).
		Model(&model.EmotionRecord{}).
		Where("user_id = ? AND recorded_at >= ? AND recorded_at < ?",
			userID.String(), startOfDay, endOfDay).
		Count(&count).Error
	return count, err
}

func (r *recordRepository) FindByUserAndMonth(ctx context.Context, userID uuid.UUID, year, month int) ([]*model.EmotionRecord, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	var records []*model.EmotionRecord
	err := r.db.WithContext(ctx).
		Preload("Tags").
		Where("user_id = ? AND recorded_at >= ? AND recorded_at < ?",
			userID.String(), start, end).
		Order("recorded_at ASC").
		Find(&records).Error
	return records, err
}

func (r *recordRepository) ReplaceTags(ctx context.Context, recordID uuid.UUID, tagIDs []uuid.UUID) error {
	// Delete existing tags
	if err := r.db.WithContext(ctx).
		Exec("DELETE FROM record_tags WHERE emotion_record_id = ?", recordID.String()).Error; err != nil {
		return err
	}
	// Insert new tags
	for _, tagID := range tagIDs {
		if err := r.db.WithContext(ctx).
			Exec("INSERT INTO record_tags (emotion_record_id, tag_id) VALUES (?, ?)",
				recordID.String(), tagID.String()).Error; err != nil {
			return err
		}
	}
	return nil
}
