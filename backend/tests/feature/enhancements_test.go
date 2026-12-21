package feature

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/media"
	"app/models"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 204, B: 0, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPostsPaginationCountsAndBulkActions(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)
	as.PutJSON("/api/settings", map[string]any{"queue_slots": []string{"09:00", "19:00"}}).AssertOK()

	for i := 0; i < 12; i++ {
		as.PostJSON("/api/posts", map[string]any{
			"title": strings.Repeat("Draft ", 1) + string(rune('A'+i)),
			"items": []map[string]any{{"text": "isi utas"}},
		}).AssertCreated()
	}

	as.GetJSON("/api/posts?per_page=10&page=1").AssertOK().
		AssertJSONCount("data", 10).
		AssertJSONPath("meta.total", float64(12)).
		AssertJSONPath("meta.last_page", float64(2)).
		AssertJSONPath("counts.draft", float64(12)).
		AssertJSONPath("counts.all", float64(12))

	as.GetJSON("/api/posts?per_page=10&page=2").AssertOK().AssertJSONCount("data", 2)

	as.PostJSON("/api/posts/bulk", map[string]any{"ids": []int64{1, 2}, "action": "queue"}).
		AssertOK().AssertJSONPath("affected", float64(2))

	as.GetJSON("/api/posts?status=scheduled").AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("counts.draft", float64(10)).
		AssertJSONPath("counts.scheduled", float64(2))

	as.PostJSON("/api/posts/bulk", map[string]any{"ids": []int64{1}, "action": "unschedule"}).
		AssertOK().AssertJSONPath("affected", float64(1))

	as.PostJSON("/api/posts/bulk", map[string]any{"ids": []int64{3, 4}, "action": "delete"}).
		AssertOK().AssertJSONPath("affected", float64(2))

	as.GetJSON("/api/posts").AssertOK().AssertJSONPath("counts.all", float64(10))
}

func TestIdeasPaginationAndFilters(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)

	items := make([]map[string]any, 0, 14)
	for i := 0; i < 14; i++ {
		angle := "cerita"
		if i%2 == 0 {
			angle = "angka"
		}
		items = append(items, map[string]any{"text": "ide listrik mac mini " + string(rune('A'+i)), "angle": angle})
	}
	as.PostJSON("/api/ideas", map[string]any{"items": items}).AssertCreated()
	as.PutJSON("/api/ideas/1", map[string]any{"used": true}).AssertOK()

	as.GetJSON("/api/ideas?per_page=10&page=1").AssertOK().
		AssertJSONCount("data", 10).
		AssertJSONPath("meta.total", float64(14)).
		AssertJSONPath("meta.last_page", float64(2)).
		AssertJSONPath("counts.open", float64(13)).
		AssertJSONPath("counts.used", float64(1))

	as.GetJSON("/api/ideas?status=used").AssertOK().AssertJSONCount("data", 1)
	as.GetJSON("/api/ideas?angle=angka&status=open").AssertOK().AssertJSONCount("data", 6)
	as.GetJSON("/api/ideas?q=mac+mini").AssertOK().AssertJSONPath("meta.total", float64(14))
}

func TestMediaPaginationAndCleanup(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)
	raw := pngBytes(t)

	ownerCtx := models.WithOwner(client.Context(), u.ID)
	m1, err := media.Save(ownerCtx, raw, "upload")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := media.Save(ownerCtx, raw, "upload"); err != nil {
		t.Fatal(err)
	}

	as.PostJSON("/api/posts", map[string]any{
		"title": "pakai gambar",
		"items": []map[string]any{{"text": "halo", "media_ids": []int64{m1.ID}}},
	}).AssertCreated()

	as.GetJSON("/api/media?per_page=12&page=1").AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("unused_count", float64(1))

	as.GetJSON("/api/media?unused=true").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.in_use", false)

	as.PostJSON("/api/media/cleanup", map[string]any{}).AssertOK().
		AssertJSONPath("deleted", float64(1))

	as.GetJSON("/api/media").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("unused_count", float64(0))
}

func TestRepliesSearchPaginationAndBulkDone(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{replies: map[string][]map[string]string{
		"m1": {
			{"id": "r1", "text": "berapa watt?", "username": "budi", "timestamp": "2026-12-18T01:00:00+0000"},
			{"id": "r2", "text": "keren banget", "username": "sari", "timestamp": "2026-12-18T01:05:00+0000"},
		},
	}}
	connect(t, client, u, fake)
	if _, err := db.Table("settings").WhereEq("user_id", u.ID).Update(client.Context(), db.Values{"threads_username": "me"}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "Mac mini", "items": []map[string]any{{"text": "4,3 W"}}}).AssertCreated()
	as.PostJSON("/api/posts/1/publish", nil).AssertOK()
	as.PostJSON("/api/replies/refresh", nil).AssertOK()

	as.GetJSON("/api/replies?q=watt&per_page=10").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.username", "budi").
		AssertJSONCount("posts", 1)

	as.PostJSON("/api/replies/bulk-done", map[string]any{"post_id": 1}).AssertOK().
		AssertJSONPath("marked", float64(2))
	as.GetJSON("/api/replies").AssertOK().AssertJSONCount("data", 0).AssertJSONPath("open", float64(0))
}

func TestAnalyticsPaginationTopicsAndExport(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/insights") {
			json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
				{"name": "views", "values": []map[string]any{{"value": 1000}}},
				{"name": "likes", "values": []map[string]any{{"value": 50}}},
				{"name": "replies", "values": []map[string]any{{"value": 10}}},
			}})
			return
		}
		fake.ServeHTTP(w, r)
	}))
	defer srv.Close()

	// Create a published post with metrics directly to test analytics summary, pagination & CSV export
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "Topik Mac", "topic_tag": "Hardware", "items": []map[string]any{{"text": "mac mini"}}}).AssertCreated()
	p, _ := model.Find[models.Post](client.Context(), 1)
	now := p.CreatedAt
	_ = model.Update(client.Context(), &p, db.Values{"status": models.StatusPublished, "published_at": now})
	it, _ := model.Query[models.PostItem]().WhereEq("post_id", 1).First(client.Context())
	_, _, _ = model.UpdateOrCreate[models.ItemMetric](client.Context(), db.Values{"post_item_id": it.ID}, db.Values{
		"views": 1000, "likes": 50, "replies": 10, "reposts": 5, "quotes": 5, "shares": 2, "fetched_at": now,
	})

	as.GetJSON("/api/analytics/summary?days=30").AssertOK().
		AssertJSONCount("topics", 1).
		AssertJSONPath("topics.0.topic", "Hardware")

	as.GetJSON("/api/analytics/posts?days=30&sort=engagement&per_page=10&page=1").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.engagement_rate", float64(7)).
		AssertJSONPath("meta.total", float64(1))

	as.Get("/api/analytics/export?days=30").AssertOK().AssertSee("Topik Mac").AssertSee("7.00")
}
