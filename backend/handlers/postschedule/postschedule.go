package postschedule

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
)

type Form struct {
	ScheduledAt time.Time `json:"scheduled_at"`
}

func Store(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	if !p.Editable() {
		return web.JSON(map[string]string{"message": "Utas ini sudah terbit."}).WithStatus(409)
	}
	if len(p.Items) == 0 {
		return web.Invalid("scheduled_at", "Utas belum punya isi.")
	}
	form, err := r.Bind[Form]()
	if err != nil || form.ScheduledAt.IsZero() {
		return web.Invalid("scheduled_at", "Pilih tanggal dan jam.")
	}
	if form.ScheduledAt.Before(time.Now().Add(time.Minute)) {
		return web.Invalid("scheduled_at", "Waktu harus di masa depan.")
	}
	if err := model.Update(r, &p, db.Values{"status": models.StatusScheduled, "scheduled_at": form.ScheduledAt.UTC(), "error": nil}); err != nil {
		return web.Fail(err)
	}
	return show(r, p.ID)
}

func Destroy(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	if p.Status != models.StatusScheduled {
		return web.JSON(map[string]string{"message": "Utas ini tidak terjadwal."}).WithStatus(409)
	}
	if err := model.Update(r, &p, db.Values{"status": models.StatusDraft, "scheduled_at": nil}); err != nil {
		return web.Fail(err)
	}
	return show(r, p.ID)
}

func show(r *web.Request, id int64) *web.Response {
	p, err := posts.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, p)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"post": v})
}
