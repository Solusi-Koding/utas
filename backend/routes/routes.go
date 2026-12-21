package routes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/analytics"
	"app/handlers/calendar"
	"app/handlers/campaigns"
	"app/handlers/compositions"
	"app/handlers/dashboard"
	"app/handlers/ideas"
	"app/handlers/inbox"
	"app/handlers/mediafiles"
	"app/handlers/postcopies"
	"app/handlers/postexports"
	"app/handlers/postinsights"
	"app/handlers/postpublish"
	"app/handlers/postqueue"
	"app/handlers/posts"
	"app/handlers/postschedule"
	"app/handlers/search"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/sociallogin"
	"app/handlers/spa"
	"app/handlers/writer"
	"app/media"
)

// Web holds the session API used by the SPA (CSRF-protected) and the SPA pages themselves.
func Web(route *routing.Router, cfg *config.Config) {
	route.Prefix("/api/auth").Group(func(route *routing.Router) {
		route.Get("/me", sessions.Show)
		route.Get("/providers", sociallogin.Providers)
		route.Post("/login", sessions.Store)
		route.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{})
		route.Put("/password", sessions.UpdatePassword).Middleware(auth.Authenticate{})
	})

	route.Get("/auth/google/redirect", sociallogin.Redirect)
	route.Get("/auth/google/callback", sociallogin.Callback)

	route.Prefix("/api").Middleware(auth.Authenticate{}).Where("post", routing.Number).Where("media", routing.Number).Where("idea", routing.Number).Where("reply", routing.Number).Where("campaign", routing.Number).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show)
		route.Get("/search", search.Index)

		route.Get("/posts", posts.Index)
		route.Post("/posts", posts.Store)
		route.Post("/posts/bulk", posts.Bulk)
		route.Get("/posts/{post}", posts.Show)
		route.Put("/posts/{post}", posts.Update)
		route.Put("/posts/{post}/campaigns", posts.SetCampaigns)
		route.Delete("/posts/{post}", posts.Destroy)
		route.Post("/posts/{post}/schedule", postschedule.Store)
		route.Post("/posts/{post}/unschedule", postschedule.Destroy)
		route.Post("/posts/{post}/publish", postpublish.Store).Timeout(5 * time.Minute)
		route.Post("/posts/{post}/duplicate", postcopies.Store)
		route.Post("/posts/{post}/queue", postqueue.Store)
		route.Get("/posts/{post}/export", postexports.Show)
		route.Post("/posts/{post}/refresh", postinsights.Store).Timeout(2 * time.Minute)
		route.Get("/queue/next", postqueue.Next)

		route.Get("/campaigns", campaigns.Index)
		route.Post("/campaigns", campaigns.Store)
		route.Get("/campaigns/{campaign}", campaigns.Show)
		route.Put("/campaigns/{campaign}", campaigns.Update)
		route.Delete("/campaigns/{campaign}", campaigns.Destroy)
		route.Post("/campaigns/{campaign}/posts", campaigns.AttachPosts)
		route.Delete("/campaigns/{campaign}/posts/{post}", campaigns.DetachPost)
		route.Get("/campaigns/{campaign}/export", campaigns.Export)
		route.Get("/campaigns/{campaign}/pdf", campaigns.ExportPDF)

		route.Get("/ideas", ideas.Index)
		route.Post("/ideas", ideas.Store)
		route.Post("/ideas/bulk", ideas.Bulk)
		route.Put("/ideas/{idea}", ideas.Update)
		route.Delete("/ideas/{idea}", ideas.Destroy)

		route.Get("/replies", inbox.Index)
		route.Post("/replies/refresh", inbox.Refresh).Timeout(3 * time.Minute)
		route.Post("/replies/bulk-done", inbox.BulkDone)
		route.Post("/replies/{reply}/answer", inbox.Answer).Timeout(2 * time.Minute)
		route.Post("/replies/{reply}/done", inbox.Done)

		route.Delete("/account", account.Destroy)

		route.Get("/schedule", calendar.Index)

		route.Get("/media", mediafiles.Index)
		route.Post("/media", mediafiles.Store).Limits(web.Limits{Uploads: media.MaxSize + 1<<20})
		route.Post("/media/cleanup", mediafiles.Cleanup)
		route.Delete("/media/{media}", mediafiles.Destroy)

		route.Post("/compose/preview", compositions.Preview).Timeout(3 * time.Minute)
		route.Post("/compose", compositions.Store).Timeout(3 * time.Minute)

		route.Post("/ai/thread", writer.Thread).Timeout(3 * time.Minute)
		route.Post("/ai/rewrite", writer.Rewrite).Timeout(3 * time.Minute)
		route.Post("/ai/overlay", writer.Overlay).Timeout(3 * time.Minute)
		route.Post("/ai/ideas", writer.Ideas).Timeout(3 * time.Minute)
		route.Post("/ai/picture", writer.Picture).Timeout(4 * time.Minute)
		route.Post("/ai/design", writer.Design).Timeout(3 * time.Minute)
		route.Post("/ai/replies/{reply}", writer.SuggestReply).Timeout(3 * time.Minute)
		route.Post("/ai/remix", writer.Remix).Timeout(3 * time.Minute)

		route.Get("/analytics/summary", analytics.Summary)
		route.Get("/analytics/posts", analytics.Posts)
		route.Get("/analytics/export", analytics.Export)
		route.Post("/analytics/refresh", analytics.Refresh).Timeout(4 * time.Minute)
		route.Post("/sync/context", postinsights.Context).Timeout(1 * time.Minute)

		route.Get("/settings", settings.Show)
		route.Put("/settings", settings.Update).Timeout(time.Minute)
		route.Post("/settings/threads/test", settings.TestThreads).Timeout(time.Minute)
		route.Post("/settings/threads/refresh", settings.RefreshThreads).Timeout(time.Minute)
		route.Post("/settings/openai/test", settings.TestOpenAI).Timeout(3 * time.Minute)
	})

	route.Fallback(spa.Page)
}

// Bare routes skip sessions and CSRF: health checks, built assets and the public images Threads fetches.
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/up", spa.Health)
	route.Get("/assets/{path...}", spa.Asset)
	route.Get("/media/{name}", mediafiles.Show)
	route.Get("/api/public/campaigns/{token}", campaigns.PublicShow)
	route.Get("/api/public/campaigns/{token}/export", campaigns.PublicExport)
	route.Get("/api/public/campaigns/{token}/pdf", campaigns.PublicExportPDF)
}
