package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateRecordRequest struct {
	Emotion           string     `json:"emotion" binding:"required"`
	Text              *string    `json:"text,omitempty"`
	PhotoURL          *string    `json:"photo_url,omitempty"`
	PhotoThumbnailURL *string    `json:"photo_thumbnail_url,omitempty"`
	RecordedAt        *time.Time `json:"recorded_at,omitempty"`
	TagIDs            []string   `json:"tag_ids,omitempty"`
}

type UpdateRecordRequest struct {
	Emotion           *string    `json:"emotion,omitempty"`
	Text              *string    `json:"text,omitempty"`
	PhotoURL          *string    `json:"photo_url,omitempty"`
	PhotoThumbnailURL *string    `json:"photo_thumbnail_url,omitempty"`
	RecordedAt        *time.Time `json:"recorded_at,omitempty"`
	TagIDs            *[]string  `json:"tag_ids,omitempty"`
}

type RecordResponse struct {
	ID                string     `json:"id"`
	Emotion           string     `json:"emotion"`
	Text              *string    `json:"text,omitempty"`
	PhotoURL          *string    `json:"photo_url,omitempty"`
	PhotoThumbnailURL *string    `json:"photo_thumbnail_url,omitempty"`
	Visibility        string     `json:"visibility"`
	RecordedAt        time.Time  `json:"recorded_at"`
	CreatedAt         time.Time  `json:"created_at"`
	Tags              []TagBrief `json:"tags"`
}

type TagBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ListRecordsRequest struct {
	Cursor *uuid.UUID `form:"cursor"`
	Limit  int        `form:"limit,default=20"`
}

type CalendarRequest struct {
	Year  int `form:"year" binding:"required"`
	Month int `form:"month" binding:"required,min=1,max=12"`
}

type CalendarDayResponse struct {
	Date    string `json:"date"`
	Emotion string `json:"emotion"`
	Color   string `json:"color"`
}

type ReportRequest struct {
	Year  int `form:"year" binding:"required"`
	Month int `form:"month" binding:"required,min=1,max=12"`
}

type EmotionRatio struct {
	Emotion string  `json:"emotion"`
	Count   int     `json:"count"`
	Ratio   float64 `json:"ratio"`
}

type ReportResponse struct {
	RecordCount  int            `json:"record_count"`
	EmotionRatio []EmotionRatio `json:"emotion_ratio"`
}
