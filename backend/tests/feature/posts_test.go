package feature

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/posts"
	"app/tests"
	"app/threads"
)

func setup(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	client := tests.New(t)
	u := models.User{Name: "Admin", Email: "admin@test.local", Password: "$2a$04$abcdefghijklmnopqrstuuJ0q1sUkJk2t7l2Zf3mWm4qYvW6bQmK"}
	if err := model.Create(client.Context(), &u); err != nil {
		t.Fatal(err)
	}
	return client, u
}

func TestGuestsAreRejected(t *testing.T) {
	client, _ := setup(t)
	client.GetJSON("/api/posts").AssertStatus(401)
	client.GetJSON("/api/auth/me").AssertOK().AssertJSONPath("user", nil)
}

func TestCreateAndUpdatePost(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)

	as.PostJSON("/api/posts", map[string]any{
		"title": "Mac mini", "topic_tag": "Kerja Remote",
		"items": []map[string]any{{"text": "satu", "media_ids": []int{}}, {"text": "dua"}},
	}).AssertCreated().
		AssertJSONPath("post.status", "draft").
		AssertJSONCount("post.items", 2).
		AssertJSONPath("post.items.1.text", "dua")

	as.PostJSON("/api/posts", map[string]any{"title": "x", "items": []map[string]any{{"text": strings.Repeat("a", 501)}}}).
		AssertStatus(422).AssertInvalid("items.0.text")
	as.PostJSON("/api/posts", map[string]any{"title": "x", "items": []map[string]any{}}).
		AssertStatus(422).AssertInvalid("items")

	as.PutJSON("/api/posts/1", map[string]any{"title": "Baru", "items": []map[string]any{{"text": "cuma satu"}}}).
		AssertOK().AssertJSONPath("post.title", "Baru").AssertJSONCount("post.items", 1)

	as.GetJSON("/api/posts?q=cuma").AssertOK().AssertJSONCount("data", 1)
	as.GetJSON("/api/posts?q=nothing").AssertOK().AssertJSONCount("data", 0)
}

func TestScheduleAndUnschedule(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "t", "items": []map[string]any{{"text": "halo"}}}).AssertCreated()

	as.PostJSON("/api/posts/1/schedule", map[string]any{"scheduled_at": time.Now().Add(-time.Hour).Format(time.RFC3339)}).
		AssertStatus(422).AssertInvalid("scheduled_at")
	at := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	as.PostJSON("/api/posts/1/schedule", map[string]any{"scheduled_at": at.Format(time.RFC3339)}).
		AssertOK().AssertJSONPath("post.status", "scheduled")

	day := at.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
	as.GetJSON("/api/schedule?from="+day+"&to="+day).AssertOK().AssertJSONCount("data", 1)

	as.PostJSON("/api/posts/1/unschedule", nil).AssertOK().AssertJSONPath("post.status", "draft")
}

// fakeThreads answers the Graph endpoints the publisher uses and records each post.
type fakeThreads struct {
	mu       sync.Mutex
	posts    []map[string]string
	failText string
	replies  map[string][]map[string]string
	existing []map[string]string
}

func (f *fakeThreads) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case strings.HasSuffix(r.URL.Path, "/threads") && r.Method == http.MethodPost:
		if f.failText != "" && r.Form.Get("text") == f.failText {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"message":"boom"}}`)
			return
		}
		f.posts = append(f.posts, map[string]string{
			"text": r.Form.Get("text"), "reply_to_id": r.Form.Get("reply_to_id"), "media_type": r.Form.Get("media_type"),
			"image_url": r.Form.Get("image_url"), "topic_tag": r.Form.Get("topic_tag"),
		})
		fmt.Fprintf(w, `{"id":"c%d"}`, len(f.posts))
	case strings.HasSuffix(r.URL.Path, "/threads") && r.Method == http.MethodGet:
		json.NewEncoder(w).Encode(map[string]any{"data": f.existing})
	case strings.HasSuffix(r.URL.Path, "/conversation"):
		media := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1.0/"), "/conversation")
		var data []map[string]any
		for _, reply := range f.replies[media] {
			row := map[string]any{"replied_to": map[string]string{"id": media}}
			for k, v := range reply {
				if k == "replied_to" {
					row[k] = map[string]string{"id": v}
				} else {
					row[k] = v
				}
			}
			data = append(data, row)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	case strings.HasSuffix(r.URL.Path, "/threads_publish"):
		fmt.Fprintf(w, `{"id":"m%s"}`, strings.TrimPrefix(r.Form.Get("creation_id"), "c"))
	case r.URL.Query().Get("fields") == "status,error_message":
		fmt.Fprint(w, `{"status":"FINISHED"}`)
	case r.URL.Query().Get("fields") == "permalink":
		json.NewEncoder(w).Encode(map[string]string{"permalink": "https://www.threads.com/@me/post" + r.URL.Path})
	default:
		w.WriteHeader(404)
	}
}

func connect(t *testing.T, client *laraveltest.Client, u models.User, fake *fakeThreads) {
	t.Helper()
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	old := threads.Graph
	threads.Graph = server.URL
	t.Cleanup(func() { threads.Graph = old })

	s := models.Setting{UserID: u.ID, Timezone: "Asia/Jakarta", ThreadsUserID: "42", ThreadsToken: new(crypt.NewEncrypted("tok"))}
	if err := model.Create(client.Context(), &s); err != nil {
		t.Fatal(err)
	}
}

func TestPublishChainsRepliesAndResumesAfterFailure(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{failText: "tiga"}
	connect(t, client, u, fake)
	as := client.ActingAs(&u)

	as.PostJSON("/api/posts", map[string]any{"title": "t", "topic_tag": "Mac", "items": []map[string]any{
		{"text": "satu"}, {"text": "dua"}, {"text": "tiga"},
	}}).AssertCreated()

	as.PostJSON("/api/posts/1/publish", nil).AssertOK().
		AssertJSONPath("post.status", "failed").
		AssertJSONPath("post.items.0.threads_media_id", "m1").
		AssertJSONPath("post.items.1.threads_media_id", "m2")

	if len(fake.posts) != 2 || fake.posts[0]["topic_tag"] != "Mac" || fake.posts[1]["reply_to_id"] != "m1" || fake.posts[1]["topic_tag"] != "" {
		t.Fatalf("unexpected calls: %+v", fake.posts)
	}

	// The third post is fixed and published again: only that one goes out, replying to the second.
	as.PutJSON("/api/posts/1", map[string]any{"title": "t", "topic_tag": "Mac", "items": []map[string]any{
		{"text": "satu"}, {"text": "dua"}, {"text": "tiga, diperbaiki"},
	}}).AssertOK().AssertJSONCount("post.items", 3)

	fake.failText = ""
	as.PostJSON("/api/posts/1/publish", nil).AssertOK().
		AssertJSONPath("post.status", "published").
		AssertJSONPath("post.items.2.threads_media_id", "m3")
	if len(fake.posts) != 3 || fake.posts[2]["reply_to_id"] != "m2" || fake.posts[2]["text"] != "tiga, diperbaiki" {
		t.Fatalf("unexpected calls: %+v", fake.posts)
	}

	as.PostJSON("/api/posts/1/publish", nil).AssertStatus(409)
	as.PutJSON("/api/posts/1", map[string]any{"title": "x", "items": []map[string]any{{"text": "x"}}}).AssertStatus(409)
}

func TestScheduledPostsPublishWhenDue(t *testing.T) {
	client, u := setup(t)
	fake := &fakeThreads{}
	connect(t, client, u, fake)
	as := client.ActingAs(&u)
	as.PostJSON("/api/posts", map[string]any{"title": "t", "items": []map[string]any{{"text": "halo"}}}).AssertCreated()
	as.PostJSON("/api/posts/1/schedule", map[string]any{"scheduled_at": time.Now().Add(10 * time.Minute).Format(time.RFC3339)}).AssertOK()

	ctx := client.Context()
	if err := posts.PublishDue(ctx); err != nil {
		t.Fatal(err)
	}
	if len(fake.posts) != 0 {
		t.Fatal("published before it was due")
	}

	if _, err := db.Table("posts").WhereEq("id", 1).Update(ctx, db.Values{"scheduled_at": time.Now().UTC().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if err := posts.PublishDue(ctx); err != nil {
		t.Fatal(err)
	}
	as.GetJSON("/api/posts/1").AssertOK().AssertJSONPath("post.status", "published")
}
