package seeders

import (
	"context"
	"errors"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// database only fills what is missing, so re-running it never touches real data.
func database(ctx context.Context) error {
	// With Google sign-in on, every account comes from Google, so no password admin is created.
	if os.Getenv("SSO_CLIENT_ID") != "" {
		return nil
	}
	exists, err := model.Query[models.User]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if config.From(ctx).App.Env == "production" && len(password) < 8 {
		return errors.New("SEED_ADMIN_PASSWORD (at least 8 characters) is required to seed in production")
	}
	if password == "" {
		password = "password"
	}
	email := os.Getenv("SEED_ADMIN_EMAIL")
	if email == "" {
		email = "admin@utas.local"
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	user := models.User{Name: "Admin", Email: email, Password: hashed}
	return model.Create(ctx, &user)
}
