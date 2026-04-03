package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"moodie-backend/internal/dto"
	"moodie-backend/internal/model"
	"moodie-backend/internal/repository"
)

const (
	maxDailyRecords   = 20
	maxRecordedAtDays = 14
)

type RecordService interface {
	Create(ctx context.Context, userID uuid.UUID, emotion model.Emotion, text *string, photoURL *string, photoThumbnailURL *string, recordedAt *time.Time, tagIDs []uuid.UUID) (*model.EmotionRecord, error)
	List(ctx context.Context, userID uuid.UUID, cursor *uuid.UUID, limit int) ([]*model.EmotionRecord, error)
	Update(ctx context.Context, userID, recordID uuid.UUID, emotion *model.Emotion, text *string, photoURL *string, photoThumbnailURL *string, recordedAt *time.Time, tagIDs *[]uuid.UUID) (*model.EmotionRecord, error)
	Delete(ctx context.Context, userID, recordID uuid.UUID) error
	Calendar(ctx context.Context, userID uuid.UUID, year, month int) ([]dto.CalendarDayResponse, error)
	Report(ctx context.Context, userID uuid.UUID, year, month int) (*dto.ReportResponse, error)
}

type recordService struct {
	recordRepo repository.RecordRepository
}

func NewRecordService(recordRepo repository.RecordRepository) RecordService {
	return &recordService{recordRepo: recordRepo}
}

func (s *recordService) Create(ctx context.Context, userID uuid.UUID, emotion model.Emotion, text *string, photoURL *string, photoThumbnailURL *string, recordedAt *time.Time, tagIDs []uuid.UUID) (*model.EmotionRecord, error) {
	if !emotion.IsValid() {
		return nil, fmt.Errorf("invalid emotion: %w", model.ErrInvalidInput)
	}

	if text != nil && len([]rune(*text)) > 200 {
		return nil, fmt.Errorf("text too long: %w", model.ErrInvalidInput)
	}

	now := time.Now().UTC()
	actualRecordedAt := now
	if recordedAt != nil {
		actualRecordedAt = recordedAt.UTC()
		cutoff := now.AddDate(0, 0, -maxRecordedAtDays)
		if actualRecordedAt.Before(cutoff) || actualRecordedAt.After(now) {
			return nil, fmt.Errorf("recorded_at out of range: %w", model.ErrInvalidInput)
		}
	}

	count, err := s.recordRepo.CountByUserAndDate(ctx, userID, actualRecordedAt)
	if err != nil {
		return nil, fmt.Errorf("count records: %w", err)
	}
	if count >= maxDailyRecords {
		return nil, fmt.Errorf("daily limit exceeded: %w", model.ErrInvalidInput)
	}

	id, _ := uuid.NewV7()
	record := &model.EmotionRecord{
		ID:                id,
		UserID:            userID,
		Emotion:           emotion,
		Text:              text,
		PhotoURL:          photoURL,
		PhotoThumbnailURL: photoThumbnailURL,
		Visibility:        "private",
		RecordedAt:        actualRecordedAt,
	}

	if err := s.recordRepo.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("create record: %w", err)
	}

	if len(tagIDs) > 0 {
		if err := s.recordRepo.ReplaceTags(ctx, id, tagIDs); err != nil {
			return nil, fmt.Errorf("associate tags: %w", err)
		}
	}

	return s.recordRepo.FindByID(ctx, id)
}

func (s *recordService) List(ctx context.Context, userID uuid.UUID, cursor *uuid.UUID, limit int) ([]*model.EmotionRecord, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.recordRepo.FindByUserID(ctx, userID, cursor, limit)
}

func (s *recordService) Update(ctx context.Context, userID, recordID uuid.UUID, emotion *model.Emotion, text *string, photoURL *string, photoThumbnailURL *string, recordedAt *time.Time, tagIDs *[]uuid.UUID) (*model.EmotionRecord, error) {
	record, err := s.recordRepo.FindByID(ctx, recordID)
	if err != nil {
		return nil, err
	}

	if record.UserID != userID {
		return nil, model.ErrForbidden
	}

	if emotion != nil {
		if !emotion.IsValid() {
			return nil, fmt.Errorf("invalid emotion: %w", model.ErrInvalidInput)
		}
		record.Emotion = *emotion
	}

	if text != nil {
		if len([]rune(*text)) > 200 {
			return nil, fmt.Errorf("text too long: %w", model.ErrInvalidInput)
		}
		record.Text = text
	}

	if photoURL != nil {
		record.PhotoURL = photoURL
	}
	if photoThumbnailURL != nil {
		record.PhotoThumbnailURL = photoThumbnailURL
	}

	if recordedAt != nil {
		now := time.Now().UTC()
		rat := recordedAt.UTC()
		cutoff := now.AddDate(0, 0, -maxRecordedAtDays)
		if rat.Before(cutoff) || rat.After(now) {
			return nil, fmt.Errorf("recorded_at out of range: %w", model.ErrInvalidInput)
		}

		// AD-014: check daily limit for the new date
		count, err := s.recordRepo.CountByUserAndDate(ctx, userID, rat)
		if err != nil {
			return nil, fmt.Errorf("count records: %w", err)
		}
		if count >= maxDailyRecords {
			return nil, fmt.Errorf("daily limit exceeded: %w", model.ErrInvalidInput)
		}

		record.RecordedAt = rat
	}

	if err := s.recordRepo.Update(ctx, record); err != nil {
		return nil, fmt.Errorf("update record: %w", err)
	}

	if tagIDs != nil {
		uuids := make([]uuid.UUID, len(*tagIDs))
		for i, id := range *tagIDs {
			uuids[i] = id
		}
		if err := s.recordRepo.ReplaceTags(ctx, recordID, uuids); err != nil {
			return nil, fmt.Errorf("replace tags: %w", err)
		}
	}

	return s.recordRepo.FindByID(ctx, recordID)
}

func (s *recordService) Delete(ctx context.Context, userID, recordID uuid.UUID) error {
	record, err := s.recordRepo.FindByID(ctx, recordID)
	if err != nil {
		return err
	}

	if record.UserID != userID {
		return model.ErrForbidden
	}

	if err := s.recordRepo.ReplaceTags(ctx, recordID, nil); err != nil {
		slog.Error("failed to delete tag associations", "record_id", recordID, "error", err)
	}

	if err := s.recordRepo.Delete(ctx, recordID); err != nil {
		return fmt.Errorf("delete record: %w", err)
	}
	return nil
}

func (s *recordService) Calendar(ctx context.Context, userID uuid.UUID, year, month int) ([]dto.CalendarDayResponse, error) {
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("invalid month: %w", model.ErrInvalidInput)
	}

	records, err := s.recordRepo.FindByUserAndMonth(ctx, userID, year, month)
	if err != nil {
		return nil, fmt.Errorf("find records: %w", err)
	}

	// TODO: MOOD-72 대표 감정 선택 정책 미결정 (디자이너 협의 필요). 현재 임시로 첫 번째 기록 사용.
	dayMap := make(map[string]model.Emotion)
	for _, r := range records {
		dateStr := r.RecordedAt.Format("2006-01-02")
		if _, exists := dayMap[dateStr]; !exists {
			dayMap[dateStr] = r.Emotion
		}
	}

	var days []dto.CalendarDayResponse
	for date, emotion := range dayMap {
		days = append(days, dto.CalendarDayResponse{
			Date:    date,
			Emotion: string(emotion),
			Color:   model.EmotionColors[emotion],
		})
	}

	if days == nil {
		days = []dto.CalendarDayResponse{}
	}
	return days, nil
}

func (s *recordService) Report(ctx context.Context, userID uuid.UUID, year, month int) (*dto.ReportResponse, error) {
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("invalid month: %w", model.ErrInvalidInput)
	}

	records, err := s.recordRepo.FindByUserAndMonth(ctx, userID, year, month)
	if err != nil {
		return nil, fmt.Errorf("find records: %w", err)
	}

	emotionCounts := make(map[string]int)
	for _, r := range records {
		emotionCounts[string(r.Emotion)]++
	}

	total := len(records)
	var ratios []dto.EmotionRatio
	for emotion, count := range emotionCounts {
		ratio := 0.0
		if total > 0 {
			ratio = float64(count) / float64(total)
		}
		ratios = append(ratios, dto.EmotionRatio{
			Emotion: emotion,
			Count:   count,
			Ratio:   ratio,
		})
	}
	if ratios == nil {
		ratios = []dto.EmotionRatio{}
	}

	return &dto.ReportResponse{
		RecordCount:  total,
		EmotionRatio: ratios,
	}, nil
}
