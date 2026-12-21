package feature

import (
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/handlers/sociallogin"
	"app/models"
	"app/posts"
	"app/tests"
)

func TestWorkspacesAreIsolated(t *testing.T) {
	client, alice := setup(t)
	bob := models.User{Name: "Bob", Email: "bob@test.local"}
	if err := model.Create(client.Context(), &bob); err != nil {
		t.Fatal(err)
	}
	asAlice, asBob := client.ActingAs(&alice), client.NewBrowser().ActingAs(&bob)

	asAlice.PostJSON("/api/posts", map[string]any{"title": "rahasia", "items": []map[string]any{{"text": "punya alice"}}}).AssertCreated()
	asAlice.PutJSON("/api/settings", map[string]any{"writing_style": "santai", "timezone": "Asia/Makassar"}).AssertOK()

	asBob.GetJSON("/api/posts").AssertOK().AssertJSONCount("data", 0)
	asBob.GetJSON("/api/posts/1").AssertNotFound()
	asBob.PutJSON("/api/posts/1", map[string]any{"title": "x", "items": []map[string]any{{"text": "x"}}}).AssertNotFound()
	asBob.DeleteJSON("/api/posts/1").AssertNotFound()
	asBob.PostJSON("/api/posts/1/publish", nil).AssertNotFound()
	asBob.PostJSON("/api/posts/1/duplicate", nil).AssertNotFound()
	asBob.GetJSON("/api/dashboard").AssertOK().AssertJSONPath("counts.draft", float64(0))
	asBob.GetJSON("/api/settings").AssertOK().AssertJSONPath("timezone", "Asia/Jakarta").AssertJSONPath("writing_style", "")

	asAlice.GetJSON("/api/posts").AssertOK().AssertJSONCount("data", 1)
	asAlice.GetJSON("/api/dashboard").AssertOK().AssertJSONPath("counts.draft", float64(1))
}

func TestScheduledPostsPublishAsTheirOwner(t *testing.T) {
	client, alice := setup(t)
	bob := models.User{Name: "Bob", Email: "bob@test.local"}
	if err := model.Create(client.Context(), &bob); err != nil {
		t.Fatal(err)
	}
	fake := &fakeThreads{}
	connect(t, client, alice, fake)

	ctx := client.Context()
	for _, owner := range []models.User{alice, bob} {
		p := models.Post{UserID: owner.ID, Title: owner.Name, Status: models.StatusScheduled, ScheduledAt: new(time.Now().UTC().Add(-time.Minute))}
		if err := model.Create(ctx, &p); err != nil {
			t.Fatal(err)
		}
		item := models.PostItem{PostID: p.ID, Text: "dari " + owner.Name}
		if err := model.Create(ctx, &item); err != nil {
			t.Fatal(err)
		}
	}
	if err := posts.PublishDue(ctx); err == nil {
		t.Fatal("bob has no Threads account, his post should fail")
	}

	if len(fake.posts) != 1 || fake.posts[0]["text"] != "dari Admin" {
		t.Fatalf("only alice's post should reach her account, got %+v", fake.posts)
	}
	client.AssertDatabaseHas("posts", db.Values{"user_id": bob.ID, "status": models.StatusFailed})
}

func ssoClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"SSO_ROUTER_URL":    "https://sso.example.test",
		"SSO_CLIENT_ID":     "app_utas_test",
		"SSO_CLIENT_SECRET": "arsec_test",
	}))
}

func TestGoogleSignInOpensAWorkspace(t *testing.T) {
	client := ssoClient(t)
	client.GetJSON("/api/auth/providers").AssertOK().AssertJSONPath("google", true).AssertJSONPath("password", false)
	client.PostJSON("/api/auth/login", map[string]any{"email": "a@b.c", "password": "password"}).AssertStatus(422)

	router := client.FakeSocial(sociallogin.RouterSSO, &social.Profile{
		ID: "sub-1", Name: "Rina", Email: "rina@example.com", EmailVerified: true, Avatar: "https://img.test/r.png",
	})
	router.Get("/auth/google/redirect").AssertRedirect("https://social.fake/apps_router/authorize")
	router.Get("/auth/google/callback").AssertRedirect("/")
	router.GetJSON("/api/auth/me").AssertOK().AssertJSONPath("user.email", "rina@example.com")
	router.GetJSON("/api/settings").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "rina@example.com", "sso_id": "sub-1", "avatar_url": "https://img.test/r.png"})

	again := client.FakeSocial(sociallogin.RouterSSO, &social.Profile{ID: "sub-1", Email: "rina.baru@example.com", EmailVerified: true})
	again.Get("/auth/google/callback").AssertRedirect("/")
	client.AssertDatabaseCount("users", 1)
}

func TestGoogleSignInLinksByVerifiedEmailOnly(t *testing.T) {
	client := ssoClient(t)
	existing := models.User{Name: "Lama", Email: "lama@example.com"}
	if err := model.Create(client.Context(), &existing); err != nil {
		t.Fatal(err)
	}
	client.FakeSocial(sociallogin.RouterSSO, &social.Profile{ID: "sub-2", Email: "lama@example.com", EmailVerified: true}).
		Get("/auth/google/callback").AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"id": existing.ID, "sso_id": "sub-2"})

	client.FakeSocial(sociallogin.RouterSSO, &social.Profile{ID: "sub-3", Email: "palsu@example.com", EmailVerified: false}).
		Get("/auth/google/callback").AssertRedirect("/login?error=google_unverified")
	client.AssertDatabaseCount("users", 1)
}

func TestMediaBelongsToItsOwner(t *testing.T) {
	client, alice := setup(t)
	bob := models.User{Name: "Bob", Email: "bob@test.local"}
	if err := model.Create(client.Context(), &bob); err != nil {
		t.Fatal(err)
	}
	m := models.Media{UserID: alice.ID, Name: "a.png", Path: "media/a.png", Kind: "upload", Mime: "image/png", Width: 10, Height: 10}
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
	asBob := client.ActingAs(&bob)
	asBob.GetJSON("/api/media").AssertOK().AssertJSONCount("data", 0)
	asBob.DeleteJSON("/api/media/1").AssertNotFound()
	asBob.PostJSON("/api/compose", map[string]any{"source_id": m.ID, "target": []int{0, 0, 5, 5}, "big": "1"}).AssertStatus(422).AssertInvalid("source_id")
	asBob.PostJSON("/api/posts", map[string]any{"title": "x", "items": []map[string]any{{"text": "x", "media_ids": []int64{m.ID}}}}).AssertStatus(422)
	client.ActingAs(&alice).GetJSON("/api/media").AssertOK().AssertJSONCount("data", 1)
}
