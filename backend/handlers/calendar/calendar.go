package calendar

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
)

type Range struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[Range]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := s.Location()
	from, err := time.ParseInLocation("2006-01-02", q.From, loc)
	if err != nil {
		return web.Invalid("from", "Format tanggal harus YYYY-MM-DD.")
	}
	to, err := time.ParseInLocation("2006-01-02", q.To, loc)
	if err != nil {
		return web.Invalid("to", "Format tanggal harus YYYY-MM-DD.")
	}
	start, end := from.UTC(), to.AddDate(0, 0, 1).UTC()
	list, err := posts.Query(r).WhereGroup(func(w *model.Builder[models.Post]) *model.Builder[models.Post] {
		return w.Where("scheduled_at", ">=", start).Where("scheduled_at", "<", end).
			OrWhereGroup(func(o *model.Builder[models.Post]) *model.Builder[models.Post] {
				return o.Where("published_at", ">=", start).Where("published_at", "<", end)
			})
	}).OrderByRaw("coalesce(published_at, scheduled_at)").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := posts.Present(r, list)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": views})
}
