package feature

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/threads"
)

func TestCampaignCRUDAndFlexibleGrouping(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)

	// Create two campaigns
	as.PostJSON("/api/campaigns", map[string]any{
		"name":        "Endorse Brand X",
		"client_name": "Brand X",
		"description": "3 utas review",
	}).AssertCreated().
		AssertJSONPath("campaign.name", "Endorse Brand X").
		AssertJSONPath("campaign.client_name", "Brand X")

	as.PostJSON("/api/campaigns", map[string]any{
		"name": "Top Threads Des",
	}).AssertCreated()

	// Create a post assigned to both campaigns (many-to-many)
	as.PostJSON("/api/posts", map[string]any{
		"title":        "Review Brand X",
		"campaign_ids": []int64{1, 2},
		"items":        []map[string]any{{"text": "Bagus banget"}},
	}).AssertCreated().
		AssertJSONCount("post.campaigns", 2)

	// Create another post and bulk add to campaign 1
	as.PostJSON("/api/posts", map[string]any{
		"title": "Teaser Brand X",
		"items": []map[string]any{{"text": "Besok launching"}},
	}).AssertCreated()

	as.PostJSON("/api/posts/bulk", map[string]any{
		"ids":         []int64{2},
		"action":      "add_to_campaign",
		"campaign_id": 1,
	}).AssertOK().AssertJSONPath("affected", 1)

	// Filter posts by campaign_id
	as.GetJSON("/api/posts?campaign_id=1").AssertOK().AssertJSONCount("data", 2)
	as.GetJSON("/api/posts?campaign_id=2").AssertOK().AssertJSONCount("data", 1)

	// Detach post 2 from campaign 1
	as.DeleteJSON("/api/campaigns/1/posts/2").AssertOK().AssertJSONCount("posts", 1)

	// Delete campaign 2; post 1 must still exist
	as.DeleteJSON("/api/campaigns/2").AssertStatus(http.StatusNoContent)
	as.GetJSON("/api/posts/1").AssertOK().AssertJSONCount("post.campaigns", 1)
}

func TestCampaignPublicShareDraftToggleAndPin(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)

	// Create 1 draft and 1 published post with metrics
	as.PostJSON("/api/posts", map[string]any{
		"title": "Draft Endorse",
		"items": []map[string]any{{"text": "Konsep awal"}},
	}).AssertCreated()

	pubPost := models.Post{
		UserID:      u.ID,
		Title:       "Published Endorse",
		Status:      models.StatusPublished,
		Source:      "utas",
		PublishedAt: ptrTime(time.Now().Add(-2 * time.Hour)),
	}
	if err := model.Create(client.Context(), &pubPost); err != nil {
		t.Fatal(err)
	}
	pubItem := models.PostItem{
		PostID:   pubPost.ID,
		Position: 0,
		Text:     "Sudah tayang!",
	}
	if err := model.Create(client.Context(), &pubItem); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ItemMetric{
		PostItemID: pubItem.ID,
		Views:      1200,
		Likes:      80,
		Replies:    10,
		Reposts:    5,
		Quotes:     2,
		Shares:     3,
		FetchedAt:  time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	// Create campaign with share disabled initially
	res := as.PostJSON("/api/campaigns", map[string]any{
		"name":                 "Campaign Share Test",
		"client_name":          "Agency Pro",
		"share_enabled":        false,
		"share_include_drafts": false,
		"post_ids":             []int64{1, pubPost.ID},
	}).AssertCreated()

	var created struct {
		Campaign struct {
			ID         int64  `json:"id"`
			ShareToken string `json:"share_token"`
		} `json:"campaign"`
	}
	if err := json.Unmarshal([]byte(res.Body), &created); err != nil {
		t.Fatal(err)
	}
	tok := created.Campaign.ShareToken
	if tok == "" {
		t.Fatal("expected share_token")
	}

	// Disabled share returns 404
	client.GetJSON("/api/public/campaigns/" + tok).AssertStatus(404)

	// Enable share (published only)
	as.PutJSON("/api/campaigns/1", map[string]any{
		"name":          "Campaign Share Test",
		"share_enabled": true,
	}).AssertOK()

	client.GetJSON("/api/public/campaigns/"+tok).AssertOK().
		AssertJSONPath("locked", false).
		AssertJSONCount("posts", 1).
		AssertJSONPath("campaign.summary.views", 1200).
		AssertJSONPath("campaign.summary.likes", 80)

	// Enable share_include_drafts + set PIN
	as.PutJSON("/api/campaigns/1", map[string]any{
		"name":                 "Campaign Share Test",
		"share_include_drafts": true,
		"pin":                  "2026",
	}).AssertOK().AssertJSONPath("campaign.has_pin", true)

	// Missing PIN -> locked: true, no posts
	client.GetJSON("/api/public/campaigns/"+tok).AssertOK().
		AssertJSONPath("locked", true)

	// Wrong PIN -> 403
	client.WithHeader("X-Campaign-Pin", "0000").GetJSON("/api/public/campaigns/" + tok).AssertStatus(403)

	// Correct PIN -> unlocked + 2 posts (draft + published)
	client.WithHeader("X-Campaign-Pin", "2026").GetJSON("/api/public/campaigns/"+tok).AssertOK().
		AssertJSONPath("locked", false).
		AssertJSONCount("posts", 2)

	// Public CSV export with PIN
	csvRes := client.Get("/api/public/campaigns/" + tok + "/export?pin=2026").AssertOK()
	if !strings.Contains(csvRes.Body, "Campaign Share Test") || !strings.Contains(csvRes.Body, "Published Endorse") {
		t.Fatalf("unexpected CSV body: %s", csvRes.Body)
	}

	// Authenticated and Public PDF export
	authPDF := as.Get("/api/campaigns/1/pdf").AssertOK()
	if !strings.HasPrefix(authPDF.Body, "%PDF-") {
		t.Fatalf("expected valid PDF header for auth export, got %q", authPDF.Body[:min(16, len(authPDF.Body))])
	}
	pubPDF := client.Get("/api/public/campaigns/" + tok + "/pdf?pin=2026").AssertOK()
	if !strings.HasPrefix(pubPDF.Body, "%PDF-") {
		t.Fatalf("expected valid PDF header for public export, got %q", pubPDF.Body[:min(16, len(pubPDF.Body))])
	}
}

func TestCampaignWorkspaceIsolation(t *testing.T) {
	client, u1 := setup(t)
	u2 := models.User{Name: "Other", Email: "other@test.local", Password: u1.Password}
	if err := model.Create(client.Context(), &u2); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&u1).PostJSON("/api/campaigns", map[string]any{
		"name": "Private Campaign",
	}).AssertCreated()

	// u2 cannot see or modify u1's campaign
	as2 := client.ActingAs(&u2)
	as2.GetJSON("/api/campaigns").AssertOK().AssertJSONCount("data", 0)
	as2.GetJSON("/api/campaigns/1").AssertStatus(404)
	as2.DeleteJSON("/api/campaigns/1").AssertStatus(404)

	// Ensure campaign_posts table wasn't touched
	count, err := db.SelectOne[int64](client.Context(), "select count(*) from campaigns")
	if err != nil || count != 1 {
		t.Fatalf("expected 1 campaign, got %d (err=%v)", count, err)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }

func TestRefreshPostDiscoversSubUtasChainFromThreads(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{
		replies: map[string][]map[string]string{
			"root_1": {
				{"id": "sub_2", "text": "Sub utas 2/5", "username": "demo", "timestamp": time.Now().Add(-4 * time.Minute).Format("2006-01-02T15:04:05-0700"), "permalink": "https://threads.net/@demo/post/sub_2", "replied_to": "root_1"},
				{"id": "sub_3", "text": "Sub utas 3/5", "username": "demo", "timestamp": time.Now().Add(-3 * time.Minute).Format("2006-01-02T15:04:05-0700"), "permalink": "https://threads.net/@demo/post/sub_3", "replied_to": "sub_2"},
				{"id": "reader_1", "text": "Keren bang!", "username": "pembaca", "timestamp": time.Now().Add(-2 * time.Minute).Format("2006-01-02T15:04:05-0700"), "permalink": "https://threads.net/@pembaca/post/r1", "replied_to": "root_1"},
			},
		},
	}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	oldGraph := threads.Graph
	threads.Graph = srv.URL
	defer func() { threads.Graph = oldGraph }()

	if err := model.Create(client.Context(), &models.Setting{
		UserID:          u.ID,
		ThreadsToken:    new(crypt.NewEncrypted("tok")),
		ThreadsUserID:   "u1",
		ThreadsUsername: "demo",
		Timezone:        "Asia/Jakarta",
	}); err != nil {
		t.Fatal(err)
	}

	rootID := "root_1"
	p := models.Post{
		UserID:      u.ID,
		Title:       "Utas 5 bagian",
		Status:      models.StatusPublished,
		Source:      "threads",
		PublishedAt: ptrTime(time.Now().Add(-5 * time.Minute)),
	}
	if err := model.Create(client.Context(), &p); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.PostItem{
		PostID:         p.ID,
		Position:       0,
		Text:           "Utas 1/5",
		MediaIDs:       db.NewJSON([]int64{}),
		ThreadsMediaID: &rootID,
		PublishedAt:    p.PublishedAt,
	}); err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&u)
	as.PostJSON("/api/posts/1/refresh", nil).AssertOK().
		AssertJSONCount("post.items", 3).
		AssertJSONPath("post.items.1.text", "Sub utas 2/5").
		AssertJSONPath("post.items.2.text", "Sub utas 3/5")

	// Second call via /api/sync/context immediately after should hit DB freshness/cooldown and skip (updated: false)
	as.PostJSON("/api/sync/context", map[string]any{"context": "post", "post_id": 1}).AssertOK().
		AssertJSONPath("updated", false)

	// Dashboard context sync should succeed cleanly
	as.PostJSON("/api/sync/context", map[string]any{"context": "dashboard"}).AssertOK()
}
