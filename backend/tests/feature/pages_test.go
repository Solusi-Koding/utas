package feature

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
)

func TestDashboardAnalyticsAndSettingsRespond(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)

	as.GetJSON("/api/dashboard").AssertOK().AssertJSONPath("account.connected", false).AssertJSONPath("counts.draft", float64(0))
	as.GetJSON("/api/analytics/summary?days=7").AssertOK().AssertJSONCount("daily", 7)
	as.GetJSON("/api/analytics/posts?days=30").AssertOK().AssertJSONCount("data", 0)
	as.GetJSON("/api/settings").AssertOK().AssertJSONPath("timezone", "Asia/Jakarta").AssertJSONPath("openai.has_key", false)
	as.PostJSON("/api/ai/thread", map[string]any{"brief": "tes"}).AssertStatus(503)
	as.PutJSON("/api/settings", map[string]any{"timezone": "Mars/Base"}).AssertStatus(422).AssertInvalid("timezone")
}

func TestAnalyticsCreditsMetricsToThePublishDay(t *testing.T) {
	client, u := setup(t)
	ctx := client.Context()
	now := time.Now().UTC()
	p := models.Post{UserID: u.ID, Title: "t", Status: models.StatusPublished, PublishedAt: &now}
	if err := model.Create(ctx, &p); err != nil {
		t.Fatal(err)
	}
	id := "m1"
	item := models.PostItem{PostID: p.ID, Text: "x", ThreadsMediaID: &id, PublishedAt: &now}
	if err := model.Create(ctx, &item); err != nil {
		t.Fatal(err)
	}
	m := models.ItemMetric{PostItemID: item.ID, Views: 120, Likes: 9, FetchedAt: now}
	if err := model.Create(ctx, &m); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&u).GetJSON("/api/analytics/summary?days=7").AssertOK().
		AssertJSONPath("totals.likes", float64(9)).
		AssertJSONPath("daily.6.likes", float64(9)).
		AssertJSONCount("best_hours", 1).
		AssertJSONPath("best_hours.0.avg_views", float64(120))
	client.ActingAs(&u).GetJSON("/api/analytics/posts").AssertOK().AssertJSONPath("data.0.metrics.views", float64(120))
}
