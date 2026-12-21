package search

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type postHit struct {
	ID     int64  `db:"id" json:"id"`
	Title  string `db:"title" json:"title"`
	Status string `db:"status" json:"status"`
	Snippet string `db:"snippet" json:"snippet"`
}

type campaignHit struct {
	ID         int64  `db:"id" json:"id"`
	Name       string `db:"name" json:"name"`
	ClientName string `db:"client_name" json:"client_name"`
}

type ideaHit struct {
	ID    int64  `db:"id" json:"id"`
	Text  string `db:"text" json:"text"`
	Angle string `db:"angle" json:"angle"`
}

func Index(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		return web.JSON(map[string]any{"posts": []postHit{}, "campaigns": []campaignHit{}, "ideas": []ideaHit{}})
	}
	like := "%" + q + "%"
	ownerID := models.OwnerID(r)

	posts, err := db.Select[postHit](r, `
		select p.id, p.title, p.status,
			coalesce((select pi.text from post_items pi where pi.post_id = p.id order by pi.position asc limit 1), '') as snippet
		from posts p
		where p.user_id = ? and (
			p.title like ? or exists (select 1 from post_items pi where pi.post_id = p.id and pi.text like ?)
		)
		order by p.updated_at desc
		limit 6`, ownerID, like, like)
	if err != nil {
		posts = []postHit{}
	}

	campaigns, err := db.Select[campaignHit](r, `
		select id, name, client_name
		from campaigns
		where user_id = ? and (name like ? or client_name like ?)
		order by id desc
		limit 4`, ownerID, like, like)
	if err != nil {
		campaigns = []campaignHit{}
	}

	ideas, err := db.Select[ideaHit](r, `
		select id, text, angle
		from ideas
		where user_id = ? and used_at is null and (text like ? or angle like ?)
		order by id desc
		limit 4`, ownerID, like, like)
	if err != nil {
		ideas = []ideaHit{}
	}

	return web.JSON(map[string]any{
		"posts":     posts,
		"campaigns": campaigns,
		"ideas":     ideas,
	})
}
