package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required.Message("Email wajib diisi."), rule.Email.Message("Format email tidak valid.")),
		rule.Field(&f.Password, rule.Required.Message("Password wajib diisi.")),
	)
}

// Show answers 200 with a null user for guests, so the SPA can probe the session quietly.
func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"user": models.CurrentUser(r)})
}

func Store(r *web.Request) *web.Response {
	if services.From(r).SSO.Enabled() {
		return web.Invalid("email", "Masuk dengan akun Google.")
	}
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi."))
		}
		return web.Fail(err)
	}
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)
		return web.Invalid("email", "Email atau password salah.")
	}
	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)
	return web.JSON(map[string]any{"user": user})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

type PasswordForm struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required.Message("Password saat ini wajib diisi.")),
		rule.Field(&f.NewPassword, rule.Required.Message("Password baru wajib diisi.")),
		rule.Field(&f.ConfirmPassword, rule.Required.Message("Ulangi password baru.")),
	)
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.NewPassword) < 8 {
		return web.Invalid("new_password", "Password baru minimal 8 karakter.")
	}
	if form.NewPassword != form.ConfirmPassword {
		return web.Invalid("confirm_password", "Konfirmasi password tidak cocok.")
	}
	user, err := model.Find[models.User](r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Invalid("current_password", "Password saat ini salah.")
	}
	hashed, err := hash.Make(r, form.NewPassword)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true})
}
