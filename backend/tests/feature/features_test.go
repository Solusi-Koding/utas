package feature

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/posts"
	"app/threads"
)

func TestQueuePicksTheNextFreeSlot(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)
	as.PutJSON("/api/settings", map[string]any{"queue_slots": []string{"25:00"}}).AssertStatus(422).AssertInvalid("queue_slots")
	as.PutJSON("/api/settings", map[string]any{"queue_slots": []string{"21:00", "08:00"}}).AssertOK().AssertJSONPath("queue_slots.0", "08:00")

	as.PostJSON("/api/posts", map[string]any{"title": "a", "items": []map[string]any{{"text": "satu"}}}).AssertCreated()
	as.PostJSON("/api/posts", map[string]any{"title": "b", "items": []map[string]any{{"text": "dua"}}}).AssertCreated()

	first := as.PostJSON("/api/posts/1/queue", nil).AssertOK().AssertJSONPath("post.status", "scheduled").JSON[map[string]any]()
	second := as.PostJSON("/api/posts/2/queue", nil).AssertOK().JSON[map[string]any]()
	a, _ := time.Parse(time.RFC3339, first["post"].(map[string]any)["scheduled_at"].(string))
	b, _ := time.Parse(time.RFC3339, second["post"].(map[string]any)["scheduled_at"].(string))
	if !b.After(a) {
		t.Fatalf("second post should take a later slot: %v then %v", a, b)
	}
	wib := time.FixedZone("WIB", 7*3600)
	for _, at := range []time.Time{a, b} {
		if hm := at.In(wib).Format("15:04"); hm != "08:00" && hm != "21:00" {
			t.Fatalf("slot %s is not one of the queue times", hm)
		}
	}
	as.GetJSON("/api/queue/next").AssertOK().AssertJSONPath("slots.1", "21:00")
	as.GetJSON("/api/dashboard").AssertOK().AssertJSONPath("setup.first_post", true).AssertJSONPath("setup.threads", false)
}

func TestIdeasAreSavedPerWorkspace(t *testing.T) {
	client, u := setup(t)
	bob := models.User{Name: "Bob", Email: "bob@test.local"}
	if err := model.Create(client.Context(), &bob); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&u)
	as.PostJSON("/api/ideas", map[string]any{"items": []map[string]any{{"text": "hook satu", "angle": "angka"}, {"text": "  "}, {"text": "hook dua"}}}).
		AssertCreated().AssertJSONCount("data", 2)
	as.PutJSON("/api/ideas/1", map[string]any{"used": true}).AssertOK()
	as.GetJSON("/api/ideas").AssertOK().AssertJSONPath("data.0.text", "hook dua").AssertJSONPath("data.1.angle", "angka")
	client.NewBrowser().ActingAs(&bob).GetJSON("/api/ideas").AssertOK().AssertJSONCount("data", 0)
	client.NewBrowser().ActingAs(&bob).DeleteJSON("/api/ideas/1").AssertNotFound()
	as.DeleteJSON("/api/ideas/1").AssertNoContent()
	as.PostJSON("/api/ai/ideas", map[string]any{"topic": "x"}).AssertStatus(503)
}

func TestRepliesInboxSyncsAndAnswers(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{replies: map[string][]map[string]string{
		"m1": {
			{"id": "r1", "text": "berapa watt kalau idle?", "username": "budi", "timestamp": "2026-12-18T01:00:00+0000"},
			{"id": "r2", "text": "balasan saya sendiri", "username": "me", "timestamp": "2026-12-18T01:05:00+0000"},
		},
	}}
	connect(t, client, u, fake)
	if _, err := db.Table("settings").WhereEq("user_id", u.ID).Update(client.Context(), db.Values{"threads_username": "me"}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "t", "items": []map[string]any{{"text": "mac mini 4,3 W"}}}).AssertCreated()
	as.PostJSON("/api/posts/1/publish", nil).AssertOK().AssertJSONPath("post.status", "published")

	as.PostJSON("/api/replies/refresh", nil).AssertOK().AssertJSONPath("added", float64(1))
	as.PostJSON("/api/replies/refresh", nil).AssertOK().AssertJSONPath("added", float64(0))
	as.GetJSON("/api/replies").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("open", float64(1)).
		AssertJSONPath("data.0.username", "budi").
		AssertJSONPath("data.0.post_text", "mac mini 4,3 W")

	as.PostJSON("/api/replies/1/answer", map[string]any{"text": "sekitar 4 W kak"}).AssertOK()
	last := fake.posts[len(fake.posts)-1]
	if last["reply_to_id"] != "r1" || last["text"] != "sekitar 4 W kak" {
		t.Fatalf("answer should reply to r1, got %+v", last)
	}
	as.PostJSON("/api/replies/1/answer", map[string]any{"text": "lagi"}).AssertStatus(409)
	as.GetJSON("/api/replies").AssertOK().AssertJSONCount("data", 0)
	as.GetJSON("/api/replies?status=answered").AssertOK().AssertJSONPath("data.0.answer_text", "sekitar 4 W kak")

	if err := posts.EachAccount(posts.SyncRecentReplies)(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestAnswersMadeInTheThreadsAppCloseTheReply(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{replies: map[string][]map[string]string{
		"m1": {
			{"id": "r1", "text": "pakai apa kak?", "username": "budi", "timestamp": "2026-12-18T01:00:00+0000"},
			{"id": "r2", "text": "tailscale kak", "username": "me", "timestamp": "2026-12-18T01:10:00+0000", "replied_to": "r1"},
			{"id": "r3", "text": "oke makasih", "username": "budi", "timestamp": "2026-12-18T01:20:00+0000", "replied_to": "r2"},
			{"id": "r4", "text": "ikut nimbrung", "username": "sari", "timestamp": "2026-12-18T01:30:00+0000", "replied_to": "r1"},
			{"id": "r5", "text": "mac mini idle berapa watt?", "username": "sari", "timestamp": "2026-12-18T01:40:00+0000"},
		},
	}}
	connect(t, client, u, fake)
	if _, err := db.Table("settings").WhereEq("user_id", u.ID).Update(client.Context(), db.Values{"threads_username": "me"}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "t", "items": []map[string]any{{"text": "mac mini"}}}).AssertCreated()
	as.PostJSON("/api/posts/1/publish", nil).AssertOK()

	as.PostJSON("/api/replies/refresh", nil).AssertOK().AssertJSONPath("added", float64(3))
	as.GetJSON("/api/replies").AssertOK().AssertJSONCount("data", 2).AssertJSONPath("open", float64(2))
	as.GetJSON("/api/replies?status=answered").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.username", "budi").
		AssertJSONPath("data.0.answer_text", "tailscale kak")
}

func TestDeletingTheAccountRemovesTheWorkspace(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "t", "items": []map[string]any{{"text": "x"}}}).AssertCreated()
	as.DeleteJSON("/api/account", map[string]any{"confirm": "salah@test.local"}).AssertStatus(422).AssertInvalid("confirm")
	as.DeleteJSON("/api/account", map[string]any{"confirm": "ADMIN@test.local"}).AssertNoContent()
	client.AssertDatabaseCount("users", 0)
	client.AssertDatabaseCount("posts", 0)
}

func TestSettingsRowsFromBeforeTheQueueStillLoad(t *testing.T) {
	client, u := setup(t)
	s := models.Setting{UserID: u.ID, Timezone: "Asia/Jakarta"}
	if err := model.Create(client.Context(), &s); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `update settings set queue_slots = null`); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&u)
	as.GetJSON("/api/dashboard").AssertOK().AssertJSONPath("queue_slots.0", "07:00")
	as.GetJSON("/api/settings").AssertOK().AssertJSONPath("queue_slots.2", "19:30")
}

func TestPostsMadeInTheThreadsAppAreImported(t *testing.T) {
	client, u := setup(t)
	recent := time.Now().Add(-2 * time.Hour).UTC().Format("2006-01-02T15:04:05-0700")
	fake := &fakeThreads{existing: []map[string]string{
		{"id": "t1", "text": "Posting langsung dari HP\nbaris kedua", "timestamp": recent, "permalink": "https://www.threads.com/@me/post/t1", "media_type": "TEXT_POST"},
		{"id": "t2", "text": "", "timestamp": recent, "permalink": "https://www.threads.com/@me/post/t2", "media_type": "REPOST_FACADE"},
	}}
	connect(t, client, u, fake)
	ctx := models.WithOwner(client.Context(), u.ID)
	c, _, err := threads.FromSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := posts.ImportThreads(ctx, c, 90); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseCount("posts", 1)
	client.AssertDatabaseHas("posts", map[string]any{"user_id": u.ID, "title": "Posting langsung dari HP", "status": "published", "source": "threads"})
	client.AssertDatabaseHas("post_items", map[string]any{"threads_media_id": "t1"})

	fake.replies = map[string][]map[string]string{"t1": {{"id": "r1", "text": "mantap", "username": "budi", "timestamp": recent}}}
	client.ActingAs(&u).PostJSON("/api/replies/refresh", nil).AssertOK().AssertJSONPath("added", float64(1))
}

func TestOnePublishedPostCanBeRefreshedWithItsReplies(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{replies: map[string][]map[string]string{
		"m1": {{"id": "r1", "text": "keren kak", "username": "budi", "timestamp": "2026-12-18T01:00:00+0000"}},
	}}
	connect(t, client, u, fake)
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "t", "items": []map[string]any{{"text": "satu"}}}).AssertCreated()
	as.PostJSON("/api/posts/1/refresh", nil).AssertStatus(409)
	as.PostJSON("/api/posts/1/publish", nil).AssertOK()
	as.PostJSON("/api/posts", map[string]any{"title": "lain", "items": []map[string]any{{"text": "dua"}}}).AssertCreated()

	as.PostJSON("/api/posts/1/refresh", nil).AssertOK().AssertJSONPath("added", float64(1)).AssertJSONPath("post.id", float64(1))
	as.GetJSON("/api/replies?status=all&post_id=1").AssertOK().AssertJSONCount("data", 1)
	as.GetJSON("/api/replies?status=all&post_id=2").AssertOK().AssertJSONCount("data", 0)
}
