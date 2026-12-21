package sociallogin

import (
	"cmp"
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// RouterSSO signs in through the apps router, which sends the user straight on to Google.
const RouterSSO social.Provider = "apps_router"

const retryKey = "social_login_retried"

func Providers(r *web.Request) *web.Response {
	google := services.From(r).SSO.Enabled()
	return web.JSON(map[string]any{"google": google, "password": !google})
}

func Redirect(r *web.Request) *web.Response {
	if !services.From(r).SSO.Enabled() {
		return web.Redirect("/login?error=google_off")
	}
	return social.Redirect(r, RouterSSO)
}

func Callback(r *web.Request) *web.Response {
	if !services.From(r).SSO.Enabled() {
		return web.Redirect("/login?error=google_off")
	}
	profile, err := social.User(r, RouterSSO)
	if errors.Is(err, social.ErrDenied) {
		return web.Redirect("/login?error=google_denied")
	}
	// The state lives in the session, so a login started before a deploy comes back without it.
	// Google still remembers the account, so one silent restart finishes the login.
	if errors.Is(err, social.ErrInvalidState) {
		if _, retried := r.Session().Value[bool](retryKey); !retried {
			r.Session().Put(retryKey, true)
			return web.Redirect("/auth/google/redirect")
		}
		r.Session().Forget(retryKey)
		return web.Redirect("/login?error=google_expired")
	}
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(retryKey)

	user, err := findOrCreate(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect("/login?error=google_unverified")
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}

// findOrCreate matches the router's stable sub first, then a verified email, and otherwise opens a new workspace.
// It returns nil when the Google email is not verified.
func findOrCreate(ctx context.Context, profile *social.Profile) (*models.User, error) {
	var avatar *string
	if profile.Avatar != "" {
		avatar = &profile.Avatar
	}

	linked, err := model.Query[models.User]().WhereEq("sso_id", profile.ID).First(ctx)
	if err == nil {
		if avatar != nil && (linked.AvatarURL == nil || *linked.AvatarURL != *avatar) {
			return &linked, model.Update(ctx, &linked, db.Values{"avatar_url": *avatar})
		}
		return &linked, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		sub := profile.ID
		user = models.User{Name: cmp.Or(profile.Name, email), Email: email, SSOID: &sub, AvatarURL: avatar}
		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}
	updates := db.Values{"sso_id": profile.ID}
	if avatar != nil {
		updates["avatar_url"] = *avatar
	}
	return &user, model.Update(ctx, &user, updates)
}
