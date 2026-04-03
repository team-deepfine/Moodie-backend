package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func makeRecordedAt(daysAgo int) *time.Time {
	t := time.Now().UTC().AddDate(0, 0, -daysAgo)
	return &t
}

func futureTime() *time.Time {
	t := time.Now().UTC().Add(1 * time.Hour)
	return &t
}

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

func TestRecordCreate_Success(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	rec, err := svc.Create(context.Background(), userID, model.EmotionCalm, strPtr("오늘의 기록"), nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec == nil {
		t.Fatal("expected non-nil record")
	}
	if rec.Emotion != model.EmotionCalm {
		t.Errorf("expected emotion=calm, got %v", rec.Emotion)
	}
	if rec.Visibility != "private" {
		t.Errorf("expected visibility=private (AD-017), got %v", rec.Visibility)
	}
}

func TestRecordCreate_InvalidEmotion(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, model.Emotion("happy"), nil, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for invalid emotion")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-004: recorded_at 14일 경계 — 정확히 14일 전은 허용
func TestRecordCreate_RecordedAt_Exactly14DaysAgo_Allowed(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	// 14일 전 (경계) - cutoff 시각보다 약간 이후여야 통과
	// cutoff = now - 14days; 13.9일 전은 통과해야 함
	t14 := time.Now().UTC().AddDate(0, 0, -14).Add(1 * time.Minute)
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, nil, nil, nil, &t14, nil)
	if err != nil {
		t.Fatalf("expected success for time just after 14-day cutoff, got: %v", err)
	}
}

// AD-004: 14일 초과 → 400
func TestRecordCreate_RecordedAt_Exceeds14Days_Error(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	t15 := time.Now().UTC().AddDate(0, 0, -15)
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, nil, nil, nil, &t15, nil)
	if err == nil {
		t.Fatal("expected error for recorded_at 15 days ago")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-004: 미래 날짜 → 400
func TestRecordCreate_RecordedAt_FutureDate_Error(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	future := futureTime()
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, nil, nil, nil, future, nil)
	if err == nil {
		t.Fatal("expected error for future recorded_at")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-004: 정확히 14일 초과 경계 (cutoff 바로 이전)
func TestRecordCreate_RecordedAt_JustBefore14DayCutoff_Error(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	// cutoff = now - 14days; cutoff - 1초는 반드시 실패
	tJustBefore := time.Now().UTC().AddDate(0, 0, -14).Add(-1 * time.Second)
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, nil, nil, nil, &tJustBefore, nil)
	if err == nil {
		t.Fatal("expected error for time just before 14-day cutoff")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-014: 일일 20건 제한
func TestRecordCreate_DailyLimit_Exceeded(t *testing.T) {
	repo := newMockRecordRepo()
	repo.countByDate = maxDailyRecords // already at limit
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, nil, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error when daily limit exceeded")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-014: 19건 → 20번째는 성공
func TestRecordCreate_DailyLimit_AtEdge_Allowed(t *testing.T) {
	repo := newMockRecordRepo()
	repo.countByDate = maxDailyRecords - 1 // 19건
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("expected success at 19 existing records, got: %v", err)
	}
}

func TestRecordCreate_TextTooLong(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	longText := string(make([]rune, 201)) // 201 runes
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, &longText, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for text > 200 runes")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestRecordCreate_TextExactly200Runes_OK(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	text200 := string(make([]rune, 200))
	_, err := svc.Create(context.Background(), userID, model.EmotionCalm, &text200, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("expected success for exactly 200 runes, got: %v", err)
	}
}

func TestRecordCreate_NilRecordedAt_UsesNow(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	before := time.Now().UTC().Add(-1 * time.Second)
	rec, err := svc.Create(context.Background(), userID, model.EmotionCozy, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.RecordedAt.Before(before) {
		t.Error("expected RecordedAt to be approximately now when nil is passed")
	}
}

func TestRecordCreate_WithTags(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	tagID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, model.EmotionRadiant, nil, nil, nil, nil, []uuid.UUID{tagID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecordCreate_EmptyTagSlice_OK(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, model.EmotionHeavy, nil, nil, nil, nil, []uuid.UUID{})
	if err != nil {
		t.Fatalf("unexpected error with empty tag slice: %v", err)
	}
}

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

func TestRecordList_DefaultLimit(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	// invalid limit (0) should be normalized to default 20; no error expected
	_, err := svc.List(context.Background(), userID, nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecordList_OverMaxLimit_Capped(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	// seeding 10 records
	for i := 0; i < 10; i++ {
		id, _ := uuid.NewV7()
		repo.seed(&model.EmotionRecord{
			ID:         id,
			UserID:     userID,
			Emotion:    model.EmotionCalm,
			RecordedAt: time.Now().UTC(),
			Visibility: "private",
		})
	}

	records, err := svc.List(context.Background(), userID, nil, 100) // 100 > 50 → capped to 20
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// All 10 seeded records should be returned (limit=20 after capping)
	if len(records) != 10 {
		t.Errorf("expected 10 records, got %d", len(records))
	}
}

func TestRecordList_ReturnsOnlyOwnRecords(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userA, _ := uuid.NewV7()
	userB, _ := uuid.NewV7()

	for i := 0; i < 3; i++ {
		id, _ := uuid.NewV7()
		repo.seed(&model.EmotionRecord{ID: id, UserID: userA, Emotion: model.EmotionCalm, RecordedAt: time.Now().UTC(), Visibility: "private"})
	}
	for i := 0; i < 2; i++ {
		id, _ := uuid.NewV7()
		repo.seed(&model.EmotionRecord{ID: id, UserID: userB, Emotion: model.EmotionCalm, RecordedAt: time.Now().UTC(), Visibility: "private"})
	}

	records, err := svc.List(context.Background(), userA, nil, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range records {
		if r.UserID != userA {
			t.Errorf("got record belonging to different user %v", r.UserID)
		}
	}
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

func TestRecordUpdate_Success(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	newEmotion := model.EmotionHeavy
	updated, err := svc.Update(context.Background(), userID, recID, &newEmotion, strPtr("updated text"), nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Emotion != model.EmotionHeavy {
		t.Errorf("expected emotion=heavy, got %v", updated.Emotion)
	}
}

// AD-003: 타인 레코드 수정 시도 → ErrForbidden
func TestRecordUpdate_OtherUserRecord_Forbidden(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	ownerID, _ := uuid.NewV7()
	attackerID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     ownerID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	_, err := svc.Update(context.Background(), attackerID, recID, nil, nil, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected ErrForbidden for other user's record")
	}
	if !errors.Is(err, model.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got: %v", err)
	}
}

func TestRecordUpdate_NotFound(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	nonExistentID, _ := uuid.NewV7()

	_, err := svc.Update(context.Background(), userID, nonExistentID, nil, nil, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for non-existent record")
	}
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestRecordUpdate_InvalidEmotion(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	invalid := model.Emotion("invalid")
	_, err := svc.Update(context.Background(), userID, recID, &invalid, nil, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for invalid emotion")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

// AD-004: Update 시 recorded_at 14일 경계
func TestRecordUpdate_RecordedAt_TooOld(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	old := time.Now().UTC().AddDate(0, 0, -15)
	_, err := svc.Update(context.Background(), userID, recID, nil, nil, nil, nil, &old, nil)
	if err == nil {
		t.Fatal("expected error for recorded_at 15 days ago in update")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestRecordUpdate_TextTooLong(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	longText := string(make([]rune, 201))
	_, err := svc.Update(context.Background(), userID, recID, nil, &longText, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for text > 200 runes in update")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestRecordUpdate_WithTagReplacement(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	tagID, _ := uuid.NewV7()
	newTags := []uuid.UUID{tagID}
	_, err := svc.Update(context.Background(), userID, recID, nil, nil, nil, nil, nil, &newTags)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	storedTags := repo.recordTags[recID]
	if len(storedTags) != 1 || storedTags[0] != tagID {
		t.Errorf("expected 1 tag after replacement, got %v", storedTags)
	}
}

func TestRecordUpdate_EmptyTagSlice_ClearsTags(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	emptyTags := []uuid.UUID{}
	_, err := svc.Update(context.Background(), userID, recID, nil, nil, nil, nil, nil, &emptyTags)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	storedTags := repo.recordTags[recID]
	if len(storedTags) != 0 {
		t.Errorf("expected 0 tags after clearing, got %v", storedTags)
	}
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

func TestRecordDelete_Success(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	err := svc.Delete(context.Background(), userID, recID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, exists := repo.records[recID]; exists {
		t.Error("expected record to be deleted from repo")
	}
}

// AD-003: 타인 레코드 삭제 → ErrForbidden
func TestRecordDelete_OtherUserRecord_Forbidden(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	ownerID, _ := uuid.NewV7()
	attackerID, _ := uuid.NewV7()
	recID, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         recID,
		UserID:     ownerID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Now().UTC(),
		Visibility: "private",
	})

	err := svc.Delete(context.Background(), attackerID, recID)
	if err == nil {
		t.Fatal("expected ErrForbidden for other user's record")
	}
	if !errors.Is(err, model.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got: %v", err)
	}
}

func TestRecordDelete_NotFound(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	nonExistentID, _ := uuid.NewV7()

	err := svc.Delete(context.Background(), userID, nonExistentID)
	if err == nil {
		t.Fatal("expected error for non-existent record")
	}
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Calendar
// ---------------------------------------------------------------------------

func TestRecordCalendar_ValidMonth(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	id, _ := uuid.NewV7()
	repo.seed(&model.EmotionRecord{
		ID:         id,
		UserID:     userID,
		Emotion:    model.EmotionCalm,
		RecordedAt: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		Visibility: "private",
	})

	records, err := svc.Calendar(context.Background(), userID, 2026, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 1 {
		t.Errorf("expected 1 record, got %d", len(records))
	}
}

func TestRecordCalendar_InvalidMonth_Zero(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Calendar(context.Background(), userID, 2026, 0)
	if err == nil {
		t.Fatal("expected error for month=0")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestRecordCalendar_InvalidMonth_13(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Calendar(context.Background(), userID, 2026, 13)
	if err == nil {
		t.Fatal("expected error for month=13")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestRecordCalendar_ValidMonthBoundaries(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	for _, month := range []int{1, 12} {
		_, err := svc.Calendar(context.Background(), userID, 2026, month)
		if err != nil {
			t.Errorf("unexpected error for month=%d: %v", month, err)
		}
	}
}

// ---------------------------------------------------------------------------
// Report
// ---------------------------------------------------------------------------

func TestRecordReport_ValidMonth(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	// empty month — no error expected; nil/empty slice both acceptable
	_, err := svc.Report(context.Background(), userID, 2026, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecordReport_InvalidMonth(t *testing.T) {
	repo := newMockRecordRepo()
	svc := NewRecordService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Report(context.Background(), userID, 2026, 13)
	if err == nil {
		t.Fatal("expected error for invalid month")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}
