package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var All = []db.Migration{
	{Name: "2026_12_18_000001_create_users_table", Run: createUsersTable},
	{Name: "2026_12_18_000002_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_18_000003_create_posts_tables", Run: createPostsTables},
	{Name: "2026_12_18_000004_create_metrics_tables", Run: createMetricsTables},
	{Name: "2026_12_18_000005_add_workspace_owners", Run: addWorkspaceOwners},
	{Name: "2026_12_18_000006_create_ideas_and_replies", Run: createIdeasAndReplies},
	{Name: "2026_12_18_000007_add_post_source", Run: addPostSource},
	{Name: "2026_12_18_000008_add_performance_indexes", Run: addPerformanceIndexes},
	{Name: "2026_12_18_000009_create_campaigns_tables", Run: createCampaignsTables},
	{Name: "2026_12_18_000010_add_enhancements_fields", Run: addEnhancementsFields},
}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.Text("threads_token_encrypted").Nullable()
		table.String("threads_user_id").Default("")
		table.String("threads_username").Default("")
		table.Text("threads_picture").Default("")
		table.Timestamp("threads_token_expires_at").Nullable()
		table.Text("openai_key_encrypted").Nullable()
		table.String("openai_model").Default("")
		table.Text("writing_style").Default("")
		table.String("default_topic_tag").Default("")
		table.String("timezone").Default("Asia/Jakarta")
		table.BigInteger("followers_count").Default(0)
		table.Timestamp("insights_refreshed_at").Nullable()
		table.Timestamps()
	})
}

func createPostsTables(ctx context.Context) error {
	err := schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Default("")
		table.String("status").Length(20).Default("draft").Index()
		table.String("topic_tag").Nullable()
		table.Timestamp("scheduled_at").Nullable().Index()
		table.Timestamp("published_at").Nullable().Index()
		table.Text("error").Nullable()
		table.Timestamps()
		table.Check("posts_status_check", "status in ('draft','scheduled','publishing','published','failed')")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "post_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.Integer("position").Default(0)
		table.Text("text").Default("")
		table.JSON("media_ids").Nullable()
		table.String("threads_media_id").Nullable().Index()
		table.Text("permalink").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "media", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("path")
		table.String("kind").Length(20).Default("upload")
		table.String("mime").Length(40)
		table.Integer("width").Default(0)
		table.Integer("height").Default(0)
		table.BigInteger("size").Default(0)
		table.Timestamps()
	})
}

func createMetricsTables(ctx context.Context) error {
	err := schema.Create(ctx, "item_metrics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("post_item_id").Unique().Constrained().CascadeOnDelete()
		table.BigInteger("views").Default(0)
		table.BigInteger("likes").Default(0)
		table.BigInteger("replies").Default(0)
		table.BigInteger("reposts").Default(0)
		table.BigInteger("quotes").Default(0)
		table.BigInteger("shares").Default(0)
		table.Timestamp("fetched_at")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "account_days", func(table *schema.Blueprint) {
		table.ID()
		table.String("date").Length(10).Unique()
		table.BigInteger("views").Default(0)
		table.BigInteger("followers").Nullable()
		table.Timestamps()
	})
}

// addWorkspaceOwners gives every workspace row a user. Rows from the single-account version go to the first user.
// account_days is only a cache of Threads numbers, so it is rebuilt with a per-user unique date.
func addWorkspaceOwners(ctx context.Context) error {
	statements := []string{
		`alter table users add column sso_id varchar null`,
		`alter table users add column avatar_url text null`,
		`create unique index users_sso_id_unique on users (sso_id)`,
		`alter table settings add column user_id integer null references users (id) on delete cascade`,
		`alter table posts add column user_id integer null references users (id) on delete cascade`,
		`alter table media add column user_id integer null references users (id) on delete cascade`,
		`update settings set user_id = (select min(id) from users)`,
		`update posts set user_id = (select min(id) from users)`,
		`update media set user_id = (select min(id) from users)`,
		`create unique index settings_user_id_unique on settings (user_id)`,
		`create index posts_user_id_status_index on posts (user_id, status)`,
		`create index media_user_id_index on media (user_id)`,
		`drop table account_days`,
	}
	for _, q := range statements {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return schema.Create(ctx, "account_days", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("date").Length(10)
		table.BigInteger("views").Default(0)
		table.BigInteger("followers").Nullable()
		table.Timestamps()
		table.Unique("user_id", "date")
	})
}

func createIdeasAndReplies(ctx context.Context) error {
	if _, err := db.Exec(ctx, `alter table settings add column queue_slots text null`); err != nil {
		return err
	}
	err := schema.Create(ctx, "ideas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("text")
		table.String("angle").Default("")
		table.Timestamp("used_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "replies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.ForeignID("post_item_id").Constrained().CascadeOnDelete()
		table.String("threads_id").Unique()
		table.String("username").Default("")
		table.Text("text").Default("")
		table.Text("permalink").Default("")
		table.Timestamp("replied_at").Index()
		table.Text("answer_text").Nullable()
		table.Timestamp("answered_at").Nullable()
		table.Timestamp("done_at").Nullable()
		table.Timestamps()
	})
}

func addPostSource(ctx context.Context) error {
	_, err := db.Exec(ctx, `alter table posts add column source varchar(20) not null default 'utas'`)
	return err
}

func addPerformanceIndexes(ctx context.Context) error {
	statements := []string{
		`create index if not exists post_items_post_id_position_index on post_items (post_id, position)`,
		`create index if not exists replies_user_id_done_replied_index on replies (user_id, done_at, replied_at desc)`,
		`create index if not exists replies_user_id_answered_replied_index on replies (user_id, answered_at, replied_at desc)`,
		`create index if not exists ideas_user_id_used_id_index on ideas (user_id, used_at, id desc)`,
		`create index if not exists media_user_id_kind_id_index on media (user_id, kind, id desc)`,
		`create index if not exists posts_user_id_status_published_index on posts (user_id, status, published_at desc)`,
		`create index if not exists posts_user_id_status_scheduled_index on posts (user_id, status, scheduled_at asc)`,
	}
	for _, q := range statements {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func createCampaignsTables(ctx context.Context) error {
	err := schema.Create(ctx, "campaigns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(120)
		table.String("client_name").Length(120).Default("")
		table.Text("description").Default("")
		table.String("share_token").Length(64).Nullable().Unique()
		table.Boolean("share_enabled").Default(false)
		table.Boolean("share_include_drafts").Default(false)
		table.Text("share_pin_hash").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create index if not exists campaigns_user_id_id_index on campaigns (user_id, id desc)`); err != nil {
		return err
	}
	err = schema.Create(ctx, "campaign_posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campaign_id").Constrained().CascadeOnDelete()
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("campaign_id", "post_id")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `create index if not exists campaign_posts_post_id_index on campaign_posts (post_id)`)
	return err
}

func addEnhancementsFields(ctx context.Context) error {
	statements := []string{
		`alter table posts add column reply_control varchar(30) not null default ''`,
		`alter table settings add column cta_snippet text not null default ''`,
		`alter table settings add column reply_templates text null`,
		`alter table campaigns add column target_views integer not null default 0`,
		`alter table campaigns add column target_posts integer not null default 0`,
	}
	for _, q := range statements {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
