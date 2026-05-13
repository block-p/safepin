package repository

import (
	"context"
	"safepin/internal/db"
	"safepin/internal/model"
	"safepin/internal/types"
	"time"

	"gorm.io/gorm"
)

func FindBySlug(ctx context.Context, DB *db.DB, slug string) (*model.Paste, error) {

	data, err := gorm.G[model.Paste](DB.GetDB()).Where("Slug = ?", slug).First(ctx)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func CreatMessage(ctx context.Context, DB *db.DB, slug string, params types.CreatePasteRequest) (*model.Paste, error) {

	var cModel = model.Paste{
		Slug:      slug,
		IV:        params.IV,
		Salt:      params.Salt,
		Mode:      params.Mode,
		Data:      params.Data,
		MaxViews:  params.MaxViews,
		ExpiresAt: time.Now().Add(time.Duration(params.ExpiresIn) * time.Second),
	}

	err := gorm.G[model.Paste](DB.GetDB()).Create(ctx, &cModel)

	if err != nil {
		return nil, err
	}
	return &cModel, err

}

func AddView(ctx context.Context, DB db.DB, slug string) error {
	cModel, err := FindBySlug(ctx, &DB, slug)
	if err != nil {
		return err
	}
	_, err = gorm.G[model.Paste](DB.GetDB()).Where("Slug = ?", slug).Update(ctx, "Views", cModel.Views+1)
	if err != nil {
		return err
	}
	return nil

}
