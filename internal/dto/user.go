package dto

type CheckNicknameResponse struct {
	Available bool `json:"available"`
}

type RandomNicknameResponse struct {
	Nickname string `json:"nickname"`
}

type UpdateProfileRequest struct {
	Nickname          *string `json:"nickname,omitempty"`
	ProfileImageURL   *string `json:"profile_image_url,omitempty"`
	PreferredLanguage *string `json:"preferred_language,omitempty"`
}

type UpdateNotificationSettingsRequest struct {
	NotificationTime    *string `json:"notification_time,omitempty"`
	NotificationEnabled *bool   `json:"notification_enabled,omitempty"`
	DeviceToken         *string `json:"device_token,omitempty"`
}

type UserResponse struct {
	ID                string  `json:"id"`
	Nickname          string  `json:"nickname"`
	ProfileImageURL   *string `json:"profile_image_url,omitempty"`
	Timezone          string  `json:"timezone"`
	PreferredLanguage *string `json:"preferred_language,omitempty"`
}
