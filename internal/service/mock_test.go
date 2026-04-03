package service

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"moodie-backend/internal/model"
)

// ---------------------------------------------------------------------------
// mockUserRepo
// ---------------------------------------------------------------------------

type mockUserRepo struct {
	mu      sync.Mutex
	users   map[uuid.UUID]*model.User
	byEmail map[string]*model.User
	byAuth  map[string]*model.User // key: "provider:providerID"
	byNick  map[string]*model.User

	// injectable errors
	createErr       error
	findByIDErr     error
	findByAuthErr   error
	findByEmailErr  error
	findByNickErr   error
	updateErr       error
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:   make(map[uuid.UUID]*model.User),
		byEmail: make(map[string]*model.User),
		byAuth:  make(map[string]*model.User),
		byNick:  make(map[string]*model.User),
	}
}

func (r *mockUserRepo) Create(_ context.Context, user *model.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID] = user
	if user.Email != nil && *user.Email != "" {
		r.byEmail[*user.Email] = user
	}
	r.byAuth[user.AuthProvider+":"+user.AuthProviderID] = user
	if user.Nickname != "" {
		r.byNick[user.Nickname] = user
	}
	return nil
}

func (r *mockUserRepo) FindByID(_ context.Context, id uuid.UUID) (*model.User, error) {
	if r.findByIDErr != nil {
		return nil, r.findByIDErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return u, nil
}

func (r *mockUserRepo) FindByAuthProvider(_ context.Context, provider, providerID string) (*model.User, error) {
	if r.findByAuthErr != nil {
		return nil, r.findByAuthErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byAuth[provider+":"+providerID]
	if !ok {
		return nil, model.ErrNotFound
	}
	return u, nil
}

func (r *mockUserRepo) FindByEmail(_ context.Context, email string) (*model.User, error) {
	if r.findByEmailErr != nil {
		return nil, r.findByEmailErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byEmail[email]
	if !ok {
		return nil, model.ErrNotFound
	}
	return u, nil
}

func (r *mockUserRepo) FindByNickname(_ context.Context, nickname string) (*model.User, error) {
	if r.findByNickErr != nil {
		return nil, r.findByNickErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byNick[nickname]
	if !ok {
		return nil, model.ErrNotFound
	}
	return u, nil
}

func (r *mockUserRepo) Update(_ context.Context, user *model.User) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID] = user
	if user.Nickname != "" {
		r.byNick[user.Nickname] = user
	}
	return nil
}

// helper: pre-seed a user
func (r *mockUserRepo) seed(user *model.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID] = user
	if user.Email != nil && *user.Email != "" {
		r.byEmail[*user.Email] = user
	}
	r.byAuth[user.AuthProvider+":"+user.AuthProviderID] = user
	if user.Nickname != "" {
		r.byNick[user.Nickname] = user
	}
}

// ---------------------------------------------------------------------------
// mockRefreshTokenRepo
// ---------------------------------------------------------------------------

type mockRefreshTokenRepo struct {
	mu        sync.Mutex
	byHash    map[string]*model.RefreshToken
	createErr error
	findErr   error
}

func newMockRefreshTokenRepo() *mockRefreshTokenRepo {
	return &mockRefreshTokenRepo{byHash: make(map[string]*model.RefreshToken)}
}

func (r *mockRefreshTokenRepo) Create(_ context.Context, token *model.RefreshToken) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byHash[token.TokenHash] = token
	return nil
}

func (r *mockRefreshTokenRepo) FindByHash(_ context.Context, hash string) (*model.RefreshToken, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.byHash[hash]
	if !ok {
		return nil, model.ErrNotFound
	}
	return t, nil
}

func (r *mockRefreshTokenRepo) DeleteByHash(_ context.Context, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byHash, hash)
	return nil
}

func (r *mockRefreshTokenRepo) DeleteByUserID(_ context.Context, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for h, t := range r.byHash {
		if t.UserID == userID {
			delete(r.byHash, h)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// mockRecordRepo
// ---------------------------------------------------------------------------

type mockRecordRepo struct {
	mu         sync.Mutex
	records    map[uuid.UUID]*model.EmotionRecord
	recordTags map[uuid.UUID][]uuid.UUID

	createErr    error
	findByIDErr  error
	updateErr    error
	deleteErr    error
	countByDate  int64
	countErr     error
}

func newMockRecordRepo() *mockRecordRepo {
	return &mockRecordRepo{
		records:    make(map[uuid.UUID]*model.EmotionRecord),
		recordTags: make(map[uuid.UUID][]uuid.UUID),
	}
}

func (r *mockRecordRepo) Create(_ context.Context, record *model.EmotionRecord) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[record.ID] = record
	return nil
}

func (r *mockRecordRepo) FindByID(_ context.Context, id uuid.UUID) (*model.EmotionRecord, error) {
	if r.findByIDErr != nil {
		return nil, r.findByIDErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return rec, nil
}

func (r *mockRecordRepo) FindByUserID(_ context.Context, userID uuid.UUID, _ *uuid.UUID, limit int) ([]*model.EmotionRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*model.EmotionRecord
	for _, rec := range r.records {
		if rec.UserID == userID {
			out = append(out, rec)
			if len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

func (r *mockRecordRepo) Update(_ context.Context, record *model.EmotionRecord) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[record.ID] = record
	return nil
}

func (r *mockRecordRepo) Delete(_ context.Context, id uuid.UUID) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.records, id)
	return nil
}

func (r *mockRecordRepo) CountByUserAndDate(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	if r.countErr != nil {
		return 0, r.countErr
	}
	return r.countByDate, nil
}

func (r *mockRecordRepo) FindByUserAndMonth(_ context.Context, userID uuid.UUID, year, month int) ([]*model.EmotionRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*model.EmotionRecord
	for _, rec := range r.records {
		if rec.UserID == userID &&
			rec.RecordedAt.Year() == year &&
			int(rec.RecordedAt.Month()) == month {
			out = append(out, rec)
		}
	}
	return out, nil
}

func (r *mockRecordRepo) ReplaceTags(_ context.Context, recordID uuid.UUID, tagIDs []uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.recordTags[recordID] = tagIDs
	return nil
}

// helper: seed a record directly
func (r *mockRecordRepo) seed(rec *model.EmotionRecord) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[rec.ID] = rec
}

// ---------------------------------------------------------------------------
// mockTagRepo
// ---------------------------------------------------------------------------

type mockTagRepo struct {
	mu        sync.Mutex
	tags      map[uuid.UUID]*model.Tag
	createErr error
}

func newMockTagRepo() *mockTagRepo {
	return &mockTagRepo{tags: make(map[uuid.UUID]*model.Tag)}
}

func (r *mockTagRepo) Create(_ context.Context, tag *model.Tag) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tags[tag.ID] = tag
	return nil
}

func (r *mockTagRepo) FindByID(_ context.Context, id uuid.UUID) (*model.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tags[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return t, nil
}

func (r *mockTagRepo) FindByUserID(_ context.Context, userID uuid.UUID) ([]*model.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*model.Tag
	for _, t := range r.tags {
		if t.UserID != nil && *t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *mockTagRepo) FindDefaults(_ context.Context) ([]*model.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*model.Tag
	for _, t := range r.tags {
		if t.IsDefault {
			out = append(out, t)
		}
	}
	return out, nil
}

// helper: seed a tag
func (r *mockTagRepo) seed(tag *model.Tag) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tags[tag.ID] = tag
}

// ---------------------------------------------------------------------------
// test helpers
// ---------------------------------------------------------------------------

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }
