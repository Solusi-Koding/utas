package postqueue

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
)

// Store schedules the post at the next free queue time.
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
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	at, err := posts.NextSlot(r, s, time.Now())
	if err != nil {
		return web.Invalid("scheduled_at", err.Error())
	}
	if err := model.Update(r, &p, db.Values{"status": models.StatusScheduled, "scheduled_at": at, "error": nil}); err != nil {
		return web.Fail(err)
	}
	fresh, err := posts.Find(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, fresh)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"post": v})
}

// Next tells the editor which time "Masukkan antrean" would pick, without scheduling anything.
func Next(r *web.Request) *web.Response {
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	at, err := posts.NextSlot(r, s, time.Now())
	if err != nil {
		return web.JSON(map[string]any{"next": nil, "message": err.Error(), "slots": s.Slots()})
	}
	return web.JSON(map[string]any{"next": at, "slots": s.Slots()})
}
