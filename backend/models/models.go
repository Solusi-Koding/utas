package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	StatusDraft      = "draft"
	StatusScheduled  = "scheduled"
	StatusPublishing = "publishing"
	StatusPublished  = "published"
	StatusFailed     = "failed"

	MaxItemText  = 500
	MaxItems     = 20
	MaxItemMedia = 20
)

type ReplyTemplate struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
}

// Setting is one row per user: their Threads connection, OpenAI key and preferences.
type Setting struct {
	model.Model

	ID                    int64                    `json:"-"`
	UserID                int64                    `json:"-"`
	ThreadsToken          *crypt.Encrypted[string] `json:"-" db:"threads_token_encrypted"`
	ThreadsUserID         string                   `json:"threads_user_id"`
	ThreadsUsername       string                   `json:"threads_username"`
	ThreadsPicture        string                   `json:"threads_picture"`
	ThreadsTokenExpiresAt *time.Time               `json:"threads_token_expires_at"`
	OpenAIKey             *crypt.Encrypted[string] `json:"-" db:"openai_key_encrypted"`
	OpenAIModel           string                   `json:"openai_model" db:"openai_model"`
	WritingStyle          string                   `json:"writing_style"`
	DefaultTopicTag       string                   `json:"default_topic_tag"`
	CTASnippet            string                   `json:"cta_snippet"`
	ReplyTemplates        *db.JSON[[]ReplyTemplate] `json:"reply_templates"`
	Timezone              string                   `json:"timezone"`
	FollowersCount        int64                    `json:"followers_count"`
	QueueSlots            *db.JSON[[]string]       `json:"queue_slots"`
	InsightsRefreshedAt   *time.Time               `json:"insights_refreshed_at"`
	CreatedAt             time.Time                `json:"-"`
	UpdatedAt             time.Time                `json:"-"`
}

func (s Setting) ThreadsTokenValue() string {
	if s.ThreadsToken == nil {
		return ""
	}
	return s.ThreadsToken.Value
}

func (s Setting) OpenAIKeyValue() string {
	if s.OpenAIKey == nil {
		return ""
	}
	return s.OpenAIKey.Value
}

func (s Setting) Location() *time.Location {
	if loc, err := time.LoadLocation(s.Timezone); err == nil && s.Timezone != "" {
		return loc
	}
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

type Post struct {
	model.Model

	ID          int64      `json:"id"`
	UserID      int64      `json:"-"`
	Title        string     `json:"title"`
	Status       string     `json:"status"`
	Source       string     `json:"source"`
	TopicTag     *string    `json:"topic_tag"`
	ReplyControl string     `json:"reply_control"`
	ScheduledAt  *time.Time `json:"scheduled_at"`
	PublishedAt *time.Time `json:"published_at"`
	Error       *string    `json:"error"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Items []PostItem `json:"items" model:"has_many"`
}

func (p Post) Editable() bool {
	return p.Status == StatusDraft || p.Status == StatusScheduled || p.Status == StatusFailed
}

type PostItem struct {
	model.Model

	ID             int64            `json:"id"`
	PostID         int64            `json:"-"`
	Position       int              `json:"position"`
	Text           string           `json:"text"`
	MediaIDs       db.JSON[[]int64] `json:"-"`
	ThreadsMediaID *string          `json:"threads_media_id"`
	Permalink      *string          `json:"permalink"`
	PublishedAt    *time.Time       `json:"published_at"`
	CreatedAt      time.Time        `json:"-"`
	UpdatedAt      time.Time        `json:"-"`
}

type Media struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Name      string    `json:"-"`
	Path      string    `json:"-"`
	Kind      string    `json:"kind"`
	Mime      string    `json:"-"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Size      int64     `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}

func (Media) TableName() string { return "media" }

type ItemMetric struct {
	model.Model

	ID         int64     `json:"-"`
	PostItemID int64     `json:"-"`
	Views      int64     `json:"views"`
	Likes      int64     `json:"likes"`
	Replies    int64     `json:"replies"`
	Reposts    int64     `json:"reposts"`
	Quotes     int64     `json:"quotes"`
	Shares     int64     `json:"shares"`
	FetchedAt  time.Time `json:"fetched_at"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`
}

// AccountDay is one local calendar day of account-level numbers from Threads.
type AccountDay struct {
	model.Model

	ID        int64     `json:"-"`
	UserID    int64     `json:"-"`
	Date      string    `json:"date"`
	Views     int64     `json:"views"`
	Followers *int64    `json:"followers"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// DefaultQueueSlots are the daily posting times a new workspace starts with.
var DefaultQueueSlots = []string{"07:00", "12:00", "19:30"}

func (s Setting) Slots() []string {
	if s.QueueSlots == nil || len(s.QueueSlots.V) == 0 {
		return DefaultQueueSlots
	}
	return s.QueueSlots.V
}

// Idea is a saved opening line the owner may turn into a thread later.
type Idea struct {
	model.Model

	ID        int64      `json:"id"`
	UserID    int64      `json:"-"`
	Text      string     `json:"text"`
	Angle     string     `json:"angle"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"-"`
}

// Reply is a reader's reply to one of the owner's published posts, synced from Threads.
type Reply struct {
	model.Model

	ID         int64      `json:"id"`
	UserID     int64      `json:"-"`
	PostID     int64      `json:"post_id"`
	PostItemID int64      `json:"post_item_id"`
	ThreadsID  string     `json:"-"`
	Username   string     `json:"username"`
	Text       string     `json:"text"`
	Permalink  string     `json:"permalink"`
	RepliedAt  time.Time  `json:"replied_at"`
	AnswerText *string    `json:"answer_text"`
	AnsweredAt *time.Time `json:"answered_at"`
	DoneAt     *time.Time `json:"done_at"`
	CreatedAt  time.Time  `json:"-"`
	UpdatedAt  time.Time  `json:"-"`
}

// Campaign groups existing or upcoming threads (e.g. for an endorsement) and can be shared with an agency.
type Campaign struct {
	model.Model

	ID                 int64     `json:"id"`
	UserID             int64     `json:"-"`
	Name               string    `json:"name"`
	ClientName         string    `json:"client_name"`
	Description        string    `json:"description"`
	ShareToken         *string   `json:"share_token"`
	ShareEnabled       bool      `json:"share_enabled"`
	ShareIncludeDrafts bool      `json:"share_include_drafts"`
	SharePinHash       *string   `json:"-"`
	TargetViews        int64     `json:"target_views"`
	TargetPosts        int       `json:"target_posts"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CampaignPost struct {
	model.Model

	ID         int64     `json:"id"`
	CampaignID int64     `json:"campaign_id"`
	PostID     int64     `json:"post_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
