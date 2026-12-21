package mediafiles

import (
	"context"
	"encoding/json"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/media"
	"app/models"
)

type Upload struct {
	File *web.Upload `json:"file"`
}

type Filters struct {
	Kind    string `json:"kind"`
	Unused  bool   `json:"unused"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

type MediaItem struct {
	media.View
	InUse bool `json:"in_use"`
}

func usedMediaIDs(ctx context.Context, ownerID int64) (map[int64]bool, error) {
	raws, err := db.Select[string](ctx, `
		select pi.media_ids
		from post_items pi
		join posts p on p.id = pi.post_id
		where p.user_id = ? and pi.media_ids is not null and pi.media_ids != '[]'`, ownerID)
	if err != nil {
		return nil, err
	}
	used := map[int64]bool{}
	for _, raw := range raws {
		var ids []int64
		if err := json.Unmarshal([]byte(raw), &ids); err == nil {
			for _, id := range ids {
				used[id] = true
			}
		}
	}
	return used, nil
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Page < 1 {
		f.Page = 1
	}
	perPage := f.PerPage
	if perPage < 12 {
		perPage = 24
	} else if perPage > 100 {
		perPage = 100
	}
	ownerID := models.OwnerID(r)
	used, err := usedMediaIDs(r, ownerID)
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Media]().WhereEq("user_id", ownerID).OrderByDesc("id")
	if f.Kind != "" {
		q = q.WhereEq("kind", f.Kind)
	}
	allRows, err := q.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unusedCount := 0
	filtered := make([]MediaItem, 0, len(allRows))
	for _, m := range allRows {
		inUse := used[m.ID]
		if !inUse {
			unusedCount++
		}
		if f.Unused && inUse {
			continue
		}
		filtered = append(filtered, MediaItem{View: media.Present(r, m), InUse: inUse})
	}

	total := int64(len(filtered))
	start := (f.Page - 1) * perPage
	if start > len(filtered) {
		start = len(filtered)
	}
	end := min(start+perPage, len(filtered))
	pageItems := filtered[start:end]
	last := int((total + int64(perPage) - 1) / int64(perPage))

	return web.JSON(map[string]any{
		"data":         pageItems,
		"meta":         map[string]any{"page": f.Page, "per_page": perPage, "total": total, "last_page": max(last, 1)},
		"unused_count": unusedCount,
	})
}

type CleanupForm struct {
	IDs []int64 `json:"ids"`
}

func Cleanup(r *web.Request) *web.Response {
	form, err := r.Bind[CleanupForm]()
	if err != nil {
		return web.Fail(err)
	}
	ownerID := models.OwnerID(r)
	used, err := usedMediaIDs(r, ownerID)
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Media]().WhereEq("user_id", ownerID)
	if len(form.IDs) > 0 {
		q = q.WhereIn("id", form.IDs)
	}
	rows, err := q.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	deleted := 0
	for _, m := range rows {
		if used[m.ID] {
			continue
		}
		if err := media.Delete(r, m); err != nil {
			return web.Fail(err)
		}
		deleted++
	}
	return web.JSON(map[string]any{"deleted": deleted})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Invalid("file", "Pilih gambar.")
	}
	m, err := media.SaveUpload(r, form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	return web.Created(map[string]any{"media": media.Present(r, m)})
}

func Destroy(r *web.Request) *web.Response {
	m, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(r)).Find(r, r.PathValue("media"))
	if err != nil {
		return web.Fail(err)
	}
	if err := media.Delete(r, m); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Show is public because Threads downloads post images from here. Names are random 128-bit values.
func Show(r *web.Request) *web.Response {
	name := path.Base(r.PathValue("name"))
	if strings.Count(name, ".") != 1 {
		return web.Abort(http.StatusNotFound)
	}
	m, err := model.Query[models.Media]().WhereEq("name", name).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	data, err := media.Read(r, m)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.Text(string(data)).
		WithHeader("Content-Type", m.Mime).
		WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}
