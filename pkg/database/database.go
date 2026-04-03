package database

import (
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"moodie-backend/internal/model"
)

func New(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.EmotionRecord{},
		&model.Tag{},
		&model.RefreshToken{},
	); err != nil {
		return nil, err
	}

	seedDefaultTags(db)

	slog.Info("database initialized", "dsn", dsn)
	return db, nil
}

func seedDefaultTags(db *gorm.DB) {
	for _, name := range model.DefaultTags {
		var count int64
		db.Model(&model.Tag{}).Where("name = ? AND is_default = ?", name, true).Count(&count)
		if count == 0 {
			id, _ := uuid.NewV7()
			tag := model.Tag{
				ID:        id,
				Name:      name,
				IsDefault: true,
			}
			db.Create(&tag)
		}
	}
}
