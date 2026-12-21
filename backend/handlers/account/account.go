package account

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/media"
	"app/models"
)

type Form struct {
	Confirm string `json:"confirm"`
}

// Destroy deletes the signed-in user with their whole workspace. The user types their email to confirm.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Bind[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.EqualFold(strings.TrimSpace(form.Confirm), user.Email) {
		return web.Invalid("confirm", "Ketik email Anda persis untuk konfirmasi.")
	}
	files, err := model.Query[models.Media]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, m := range files {
		_ = media.Delete(r, m)
	}
	u := *user
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &u); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
