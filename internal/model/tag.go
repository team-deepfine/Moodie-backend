package model

import (
	"time"

	"github.com/google/uuid"
)

type Tag struct {
	ID        uuid.UUID  `gorm:"type:text;primaryKey" json:"id"`
	Name      string     `gorm:"type:varchar;not null" json:"name"`
	IsDefault bool       `gorm:"default:false" json:"is_default"`
	UserID    *uuid.UUID `gorm:"type:text" json:"user_id,omitempty"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

var DefaultTags = []string{"일상", "운동", "업무", "관계", "취미", "음식", "여행"}
