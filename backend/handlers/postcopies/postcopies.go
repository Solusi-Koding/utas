package postcopies

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
)

func Store(r *web.Request) *web.Response {
	src, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	copy, err := db.TransactionValue(r, func(ctx context.Context) (models.Post, error) {
		p := models.Post{UserID: src.UserID, Title: strings.TrimSpace(src.Title + " (salinan)"), Status: models.StatusDraft, Source: "utas", TopicTag: src.TopicTag}
		if err := model.Create(ctx, &p); err != nil {
			return p, err
		}
		for _, it := range src.Items {
			item := models.PostItem{PostID: p.ID, Position: it.Position, Text: it.Text, MediaIDs: db.NewJSON(it.MediaIDs.V)}
			if err := model.Create(ctx, &item); err != nil {
				return p, err
			}
		}
		return p, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	fresh, err := posts.Find(r, copy.ID)
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, fresh)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"post": v})
}
