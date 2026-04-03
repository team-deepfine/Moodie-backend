package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                  uuid.UUID  `gorm:"type:text;primaryKey" json:"id"`
	Email               *string    `gorm:"type:varchar;uniqueIndex" json:"email,omitempty"`
	AuthProvider        string     `gorm:"type:varchar;not null;uniqueIndex:idx_auth_provider" json:"auth_provider"`
	AuthProviderID      string     `gorm:"type:varchar;not null;uniqueIndex:idx_auth_provider" json:"auth_provider_id"`
	Nickname            string     `gorm:"type:varchar(12);uniqueIndex" json:"nickname"`
	ProfileImageURL     *string    `gorm:"type:varchar" json:"profile_image_url,omitempty"`
	Timezone            string     `gorm:"type:varchar;default:'Asia/Seoul'" json:"timezone"`
	PreferredLanguage   *string    `gorm:"type:varchar" json:"preferred_language,omitempty"`
	NotificationTime    *string    `gorm:"type:varchar(5)" json:"notification_time,omitempty"`
	NotificationEnabled bool       `gorm:"default:false" json:"notification_enabled"`
	DeviceToken         *string    `gorm:"type:varchar" json:"device_token,omitempty"`
	CreatedAt           time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	LastLoginAt         *time.Time `json:"last_login_at,omitempty"`
}
