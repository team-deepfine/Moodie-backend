package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
)

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

func TestTagList_DefaultTagsOnly(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	// seed 3 default tags
	for _, name := range []string{"일상", "운동", "음식"} {
		id, _ := uuid.NewV7()
		repo.seed(&model.Tag{ID: id, Name: name, IsDefault: true})
	}

	userID, _ := uuid.NewV7()
	tags, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tags) != 3 {
		t.Errorf("expected 3 default tags, got %d", len(tags))
	}
}

func TestTagList_DefaultAndCustomTags(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()

	// 2 default tags
	for _, name := range []string{"일상", "운동"} {
		id, _ := uuid.NewV7()
		repo.seed(&model.Tag{ID: id, Name: name, IsDefault: true})
	}
	// 1 custom tag for this user
	customID, _ := uuid.NewV7()
	repo.seed(&model.Tag{ID: customID, Name: "커스텀", IsDefault: false, UserID: &userID})

	// 1 custom tag for another user (should not appear)
	otherUser, _ := uuid.NewV7()
	othersID, _ := uuid.NewV7()
	repo.seed(&model.Tag{ID: othersID, Name: "타인태그", IsDefault: false, UserID: &otherUser})

	tags, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 2 defaults + 1 custom = 3
	if len(tags) != 3 {
		t.Errorf("expected 3 tags (2 default + 1 custom), got %d", len(tags))
	}
}

func TestTagList_EmptyRepo(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()
	tags, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tags) != 0 {
		t.Errorf("expected 0 tags for empty repo, got %d", len(tags))
	}
}

func TestTagList_DefaultsAndUserCustomsCombined(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()

	// 7 default tags (as per model.DefaultTags)
	for _, name := range model.DefaultTags {
		id, _ := uuid.NewV7()
		repo.seed(&model.Tag{ID: id, Name: name, IsDefault: true})
	}
	// 2 custom tags for user
	for _, name := range []string{"독서", "영화"} {
		id, _ := uuid.NewV7()
		repo.seed(&model.Tag{ID: id, Name: name, IsDefault: false, UserID: &userID})
	}

	tags, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tags) != 9 {
		t.Errorf("expected 9 tags (7 default + 2 custom), got %d", len(tags))
	}
}

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

func TestTagCreate_Success(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()
	tag, err := svc.Create(context.Background(), userID, "독서")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tag == nil {
		t.Fatal("expected non-nil tag")
	}
	if tag.Name != "독서" {
		t.Errorf("expected name=독서, got %q", tag.Name)
	}
	if tag.UserID == nil || *tag.UserID != userID {
		t.Errorf("expected tag.UserID=%v, got %v", userID, tag.UserID)
	}
	if tag.ID == uuid.Nil {
		t.Error("expected non-nil tag ID")
	}
}

func TestTagCreate_EmptyName_Error(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, "")
	if err == nil {
		t.Fatal("expected error for empty tag name")
	}
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestTagCreate_RepoError(t *testing.T) {
	repo := newMockTagRepo()
	repo.createErr = errors.New("db error")
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()
	_, err := svc.Create(context.Background(), userID, "태그")
	if err == nil {
		t.Fatal("expected error when repo.Create fails")
	}
}

func TestTagCreate_TagPersistedInRepo(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()
	tag, err := svc.Create(context.Background(), userID, "여행")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, exists := repo.tags[tag.ID]; !exists {
		t.Error("expected tag to be persisted in repo")
	}
}

func TestTagCreate_MultipleTagsSameUser(t *testing.T) {
	repo := newMockTagRepo()
	svc := NewTagService(repo)

	userID, _ := uuid.NewV7()
	names := []string{"독서", "영화", "게임"}
	for _, name := range names {
		tag, err := svc.Create(context.Background(), userID, name)
		if err != nil {
			t.Fatalf("unexpected error creating tag %q: %v", name, err)
		}
		if tag.Name != name {
			t.Errorf("expected name=%q, got %q", name, tag.Name)
		}
	}

	if len(repo.tags) != 3 {
		t.Errorf("expected 3 tags in repo, got %d", len(repo.tags))
	}
}
