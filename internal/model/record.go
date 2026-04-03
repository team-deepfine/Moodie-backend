package model

import (
	"time"

	"github.com/google/uuid"
)

type EmotionRecord struct {
	ID                uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	UserID            uuid.UUID `gorm:"type:text;not null;index:idx_record_user_date" json:"user_id"`
	Emotion           Emotion   `gorm:"type:varchar;not null" json:"emotion"`
	Text              *string   `gorm:"type:varchar(200)" json:"text,omitempty"`
	PhotoURL          *string   `gorm:"type:varchar" json:"photo_url,omitempty"`
	PhotoThumbnailURL *string   `gorm:"type:varchar" json:"photo_thumbnail_url,omitempty"`
	Visibility        string    `gorm:"type:varchar;default:private" json:"visibility"`
	RecordedAt        time.Time `gorm:"not null;index:idx_record_user_recorded,priority:2" json:"recorded_at"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Tags []Tag `gorm:"many2many:record_tags" json:"tags,omitempty"`
}
