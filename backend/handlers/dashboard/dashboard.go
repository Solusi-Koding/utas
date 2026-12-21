package dashboard

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
	"app/stats"
)

type countRow struct {
	Status string `db:"status"`
	Total  int64  `db:"total"`
}

type campaignDashRow struct {
	ID             int64  `db:"id" json:"id"`
	Name           string `db:"name" json:"name"`
	ClientName     string `db:"client_name" json:"client_name"`
	ShareEnabled   bool   `db:"share_enabled" json:"share_enabled"`
	TotalPosts     int64  `db:"total_posts" json:"total_posts"`
	PublishedCount int64  `db:"published_count" json:"published_count"`
	Views          int64  `db:"views" json:"views"`
}

func Show(r *web.Request) *web.Response {
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[countRow](r, "select status, count(*) as total from posts where user_id = ? group by status", models.OwnerID(r))
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int64{models.StatusDraft: 0, models.StatusScheduled: 0, models.StatusPublished: 0, models.StatusFailed: 0}
	for _, c := range rows {
		counts[c.Status] = c.Total
	}

	next, err := posts.Query(r).WhereEq("status", models.StatusScheduled).OrderBy("scheduled_at").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := posts.Query(r).WhereEq("status", models.StatusPublished).OrderByDesc("published_at").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	nextViews, err := posts.Present(r, next)
	if err != nil {
		return web.Fail(err)
	}
	recentViews, err := posts.Present(r, recent)
	if err != nil {
		return web.Fail(err)
	}
	week, err := stats.Build(r, 7)
	if err != nil {
		return web.Fail(err)
	}

	hasToken := s.ThreadsTokenValue() != ""
	var expires *time.Time
	if hasToken {
		expires = s.ThreadsTokenExpiresAt
	}
	openReplies, err := db.Table("replies").WhereEq("user_id", s.UserID).WhereNull("done_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	ideas, err := db.Table("ideas").WhereEq("user_id", s.UserID).WhereNull("used_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	latestIdeas, err := model.Query[models.Idea]().WhereEq("user_id", s.UserID).WhereNull("used_at").OrderByDesc("id").Limit(2).Get(r)
	if err != nil {
		latestIdeas = []models.Idea{}
	}
	var nextSlot *time.Time
	if at, err := posts.NextSlot(r, s, time.Now()); err == nil {
		nextSlot = &at
	}
	var bestHour *stats.Hour
	for i, h := range week.BestHours {
		if bestHour == nil || h.AvgViews > bestHour.AvgViews {
			bestHour = &week.BestHours[i]
		}
	}
	total := counts[models.StatusDraft] + counts[models.StatusScheduled] + counts[models.StatusPublished] + counts[models.StatusFailed]
	campaigns, err := db.Select[campaignDashRow](r, `
		select
			c.id,
			c.name,
			c.client_name,
			c.share_enabled,
			count(distinct p.id) as total_posts,
			count(distinct case when p.status = 'published' then p.id end) as published_count,
			coalesce(sum(im.views), 0) as views
		from campaigns c
		left join campaign_posts cp on cp.campaign_id = c.id
		left join posts p on p.id = cp.post_id
		left join post_items pi on pi.post_id = p.id
		left join item_metrics im on im.post_item_id = pi.id
		where c.user_id = ?
		group by c.id
		order by c.id desc
		limit 3
	`, s.UserID)
	if err != nil {
		campaigns = []campaignDashRow{}
	}
	return web.JSON(map[string]any{
		"setup": map[string]bool{
			"threads":    hasToken && s.ThreadsUserID != "",
			"openai":     s.OpenAIKeyValue() != "",
			"first_post": total > 0,
			"published":  counts[models.StatusPublished] > 0,
		},
		"daily":           week.Daily,
		"previous_7_days": week.Previous,
		"best_hour":       bestHour,
		"replies_open":    openReplies,
		"ideas_open":      ideas,
		"latest_ideas":    latestIdeas,
		"next_queue_slot": nextSlot,
		"queue_slots":     s.Slots(),
		"refreshed_at":    s.InsightsRefreshedAt,
		"campaigns":       campaigns,
		"account": map[string]any{
			"connected":           hasToken && s.ThreadsUserID != "",
			"username":            s.ThreadsUsername,
			"profile_picture_url": s.ThreadsPicture,
			"followers_count":     s.FollowersCount,
			"token_expires_at":    expires,
		},
		"counts":           counts,
		"next_scheduled":   nextViews,
		"recent_published": recentViews,
		"last_7_days":      week.Totals,
	})
}
