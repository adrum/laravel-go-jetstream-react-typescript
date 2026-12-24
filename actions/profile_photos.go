package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/support/features"
)

// ProfilePhotoDisk is the disk that stores users' profile photos.
const ProfilePhotoDisk = "public"

// UpdateProfilePhoto stores the uploaded photo as the user's profile photo
// and deletes the one it replaces.
func UpdateProfilePhoto(ctx context.Context, user *models.User, photo *web.Upload) error {
	previous := user.ProfilePhotoPath

	path, err := photo.Store(ctx, storage.Use(ProfilePhotoDisk), "profile-photos")
	if err != nil {
		return err
	}

	if err := model.Update(ctx, user, db.Values{"profile_photo_path": path}); err != nil {
		return err
	}

	if previous != nil {
		return storage.Use(ProfilePhotoDisk).Delete(ctx, *previous)
	}

	return nil
}

// DeleteProfilePhoto deletes the user's profile photo, if they uploaded one.
func DeleteProfilePhoto(ctx context.Context, user *models.User) error {
	if !features.ProfilePhotos || user.ProfilePhotoPath == nil {
		return nil
	}

	if err := storage.Use(ProfilePhotoDisk).Delete(ctx, *user.ProfilePhotoPath); err != nil {
		return err
	}

	return model.Update(ctx, user, db.Values{"profile_photo_path": nil})
}
