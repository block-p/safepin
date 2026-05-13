package service

import (
	"context"
	"errors"
	"safepin/internal/db"
	"safepin/internal/model"
	"safepin/internal/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GenerateUniqueSlug(DB db.DB) (string, error) {
	for {
		slug := uuid.New().String()[:8]

		_, err := repository.FindBySlug(context.Background(), &DB, slug)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return slug, nil // slug is free
		}
		if err != nil {
			return "", err // real DB error
		}
		// no error = slug exists, loop and try again
	}
}

func CheckAccessebility(ctx context.Context, DB db.DB, slug string) (*model.Paste, bool, error) {
	data, err := gorm.G[model.Paste](DB.GetDB()).Where("Slug = ?", slug).First(ctx)
	if err != nil {
		return nil, false, err
	}
	if data.MaxViews != 0 && data.MaxViews <= data.Views {
		return nil, false, nil
	}
	if !data.ExpiresAt.IsZero() && time.Now().After(data.ExpiresAt) {
		return nil, false, nil

	} else {
		err := repository.AddView(ctx, DB, slug)
		if err != nil {
			return nil, false, err
		}
		return &data, true, nil
	}
}
