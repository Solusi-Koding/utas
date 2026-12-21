package postinsights

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/web"

	"app/models"
	"app/posts"
	"app/threads"
)

// Store refreshes the numbers and replies of one published post.
func Store(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	if p.Status != models.StatusPublished {
		return web.JSON(map[string]string{"message": "Utas ini belum terbit."}).WithStatus(http.StatusConflict)
	}
	added, err := posts.RefreshPost(r, p)
	if errors.Is(err, threads.ErrNotConnected) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
	}
	if err != nil && added == 0 {
		return web.JSON(map[string]string{"message": "Data gagal diambil dari Threads: " + err.Error()}).WithStatus(http.StatusBadGateway)
	}
	fresh, err := posts.Find(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, fresh)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"post": v, "added": added})
}

type ContextSyncInput struct {
	Context    string `json:"context"`
	PostID     int64  `json:"post_id"`
	CampaignID int64  `json:"campaign_id"`
}

// Context performs lightweight, cooldown-guarded sync tailored to the active page.
func Context(r *web.Request) *web.Response {
	in, err := r.Bind[ContextSyncInput]()
	if err != nil {
		return web.Fail(err)
	}

	switch in.Context {
	case "dashboard":
		updated, err := posts.SyncHot(r, 10*time.Minute)
		if err != nil {
			return web.JSON(map[string]any{"updated": false, "skipped": true})
		}
		return web.JSON(map[string]any{"updated": updated})

	case "posts":
		updated, err := posts.SyncHot(r, 5*time.Minute)
		if err != nil {
			return web.JSON(map[string]any{"updated": false, "skipped": true})
		}
		return web.JSON(map[string]any{"updated": updated})

	case "replies":
		updated, err := posts.SyncRepliesIfStale(r, 5*time.Minute)
		if err != nil {
			return web.JSON(map[string]any{"updated": false, "skipped": true})
		}
		return web.JSON(map[string]any{"updated": updated})

	case "analytics":
		updated, err := posts.SyncHot(r, 5*time.Minute)
		if err != nil {
			return web.JSON(map[string]any{"updated": false, "skipped": true})
		}
		return web.JSON(map[string]any{"updated": updated})

	case "post":
		if in.PostID <= 0 {
			return web.JSON(map[string]any{"updated": false})
		}
		p, err := posts.Find(r, in.PostID)
		if err != nil || p.Status != models.StatusPublished {
			return web.JSON(map[string]any{"updated": false})
		}
		updated, err := posts.SyncPostIfStale(r, p)
		if err != nil || !updated {
			return web.JSON(map[string]any{"updated": false})
		}
		fresh, err := posts.Find(r, p.ID)
		if err != nil {
			return web.JSON(map[string]any{"updated": false})
		}
		v, err := posts.PresentOne(r, fresh)
		if err != nil {
			return web.JSON(map[string]any{"updated": false})
		}
		return web.JSON(map[string]any{"updated": true, "post": v})

	case "campaign":
		updated := false
		if in.CampaignID > 0 {
			updated = posts.SyncCampaignIfStale(r, models.OwnerID(r), in.CampaignID)
		}
		return web.JSON(map[string]any{"updated": updated})

	default:
		return web.Invalid("context", "Konteks sync tidak dikenal.")
	}
}
