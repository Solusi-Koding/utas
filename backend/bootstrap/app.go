package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"app/commands"
	"app/database/migrations"
	"app/database/seeders"
	"app/handlers/sociallogin"
	"app/models"
	"app/posts"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:  routes.Web,
			Bare: routes.Bare,
		},
		Configure: configure,
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"127.0.0.1/32", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}
			m.Web.Append(auth.Session[models.User]{})
		},
		Register: func(app *laravel.Registrar) error {
			if sso := services.LoadSSO(app.Env()); sso.Enabled() {
				app.SocialProvider(sociallogin.RouterSSO, social.OAuth2{
					AuthorizeURL: sso.Issuer + "/oauth/authorize",
					TokenURL:     sso.Issuer + "/oauth/token",
					Scopes:       []string{"openid", "email", "profile"},
					ClientID:     sso.ClientID,
					ClientSecret: sso.ClientSecret,
					// The router only accepts the registered https callback, whatever scheme the proxy hands us.
					RedirectURI: sso.AppURL + "/auth/google/callback",
					User:        social.UserInfo(sso.Issuer + "/oauth/userinfo"),
				})
			}
			return nil
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](auth.ModelUsers[models.User]{})},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Ticks: []laravel.Tick{
			{Name: "publish-due", Every: time.Minute, Immediately: true, When: serverOnly, Run: posts.PublishDue},
			{Name: "recover-stuck", Every: 5 * time.Minute, Immediately: true, When: serverOnly, Run: posts.RecoverStuck},
			{Name: "sync-hot", Every: 10 * time.Minute, Jitter: time.Minute, When: serverOnly, Run: posts.EachAccount(posts.SyncHotTick)},
			{Name: "sync-warm", Every: 2 * time.Hour, Jitter: 3 * time.Minute, When: serverOnly, Run: posts.EachAccount(posts.SyncWarm)},
			{Name: "sync-cold", Every: 24 * time.Hour, Jitter: 5 * time.Minute, When: serverOnly, Run: posts.EachAccount(posts.SyncInsights)},
			{Name: "sync-replies", Every: 10 * time.Minute, Jitter: time.Minute, When: serverOnly, Run: posts.EachAccount(posts.SyncRecentReplies)},
			{Name: "refresh-token", Every: 12 * time.Hour, Immediately: true, When: serverOnly, Run: posts.EachAccount(posts.RefreshToken)},
			{Name: "wal-checkpoint", Every: 6 * time.Hour, When: serverOnly, RunOnShutdown: true, Run: commands.Checkpoint},
		},

		Services: laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Init = []string{"pragma synchronous = normal", "pragma temp_store = memory"}
}

func serverOnly(host laravel.Host) bool { return host.IsServer() }
