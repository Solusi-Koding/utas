package posts

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/media"
	"app/models"
)

type Metrics struct {
	Views     int64      `json:"views"`
	Likes     int64      `json:"likes"`
	Replies   int64      `json:"replies"`
	Reposts   int64      `json:"reposts"`
	Quotes    int64      `json:"quotes"`
	Shares    int64      `json:"shares"`
	FetchedAt *time.Time `json:"fetched_at"`
}

func (m *Metrics) add(o Metrics) {
	m.Views += o.Views
	m.Likes += o.Likes
	m.Replies += o.Replies
	m.Reposts += o.Reposts
	m.Quotes += o.Quotes
	m.Shares += o.Shares
	if o.FetchedAt != nil && (m.FetchedAt == nil || o.FetchedAt.After(*m.FetchedAt)) {
		m.FetchedAt = o.FetchedAt
	}
}

type ItemView struct {
	ID             int64        `json:"id"`
	Position       int          `json:"position"`
	Text           string       `json:"text"`
	Media          []media.View `json:"media"`
	ThreadsMediaID *string      `json:"threads_media_id"`
	Permalink      *string      `json:"permalink"`
	Metrics        *Metrics     `json:"metrics"`
}

type CampaignRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type View struct {
	ID          int64         `json:"id"`
	Title       string        `json:"title"`
	Status      string        `json:"status"`
	Source       string        `json:"source"`
	TopicTag     *string       `json:"topic_tag"`
	ReplyControl string        `json:"reply_control"`
	ScheduledAt  *time.Time    `json:"scheduled_at"`
	PublishedAt *time.Time    `json:"published_at"`
	Error       *string       `json:"error"`
	Permalink   *string       `json:"permalink"`
	Items       []ItemView    `json:"items"`
	Metrics     *Metrics      `json:"metrics"`
	Campaigns   []CampaignRef `json:"campaigns"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// Query loads the owner's posts with their items in chain order.
func Query(ctx context.Context) *model.Builder[models.Post] {
	return model.Query[models.Post]().WhereEq("user_id", models.OwnerID(ctx)).WithWhere("items", func(q *model.Builder[models.PostItem]) *model.Builder[models.PostItem] {
		return q.OrderBy("position")
	})
}

func Find(ctx context.Context, id any) (models.Post, error) {
	return Query(ctx).Find(ctx, id)
}

// Present turns posts into API views, loading their media and metrics in two queries.
func Present(ctx context.Context, list []models.Post) ([]View, error) {
	return PresentForUser(ctx, models.OwnerID(ctx), list)
}

type postCampaignRow struct {
	PostID       int64  `db:"post_id"`
	CampaignID   int64  `db:"campaign_id"`
	CampaignName string `db:"campaign_name"`
}

// PresentForUser turns posts into API views for a specific workspace owner (also used by public share views).
func PresentForUser(ctx context.Context, userID int64, list []models.Post) ([]View, error) {
	if len(list) == 0 {
		return []View{}, nil
	}
	var postIDs, mediaIDs, itemIDs []int64
	for _, p := range list {
		postIDs = append(postIDs, p.ID)
		for _, it := range p.Items {
			mediaIDs = append(mediaIDs, it.MediaIDs.V...)
			itemIDs = append(itemIDs, it.ID)
		}
	}
	mediaByID := map[int64]models.Media{}
	if len(mediaIDs) > 0 {
		rows, err := model.Query[models.Media]().WhereEq("user_id", userID).WhereIn("id", mediaIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, m := range rows {
			mediaByID[m.ID] = m
		}
	}
	metricsByItem := map[int64]Metrics{}
	if len(itemIDs) > 0 {
		rows, err := model.Query[models.ItemMetric]().WhereIn("post_item_id", itemIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, m := range rows {
			fetched := m.FetchedAt
			metricsByItem[m.PostItemID] = Metrics{m.Views, m.Likes, m.Replies, m.Reposts, m.Quotes, m.Shares, &fetched}
		}
	}
	campaignsByPost := map[int64][]CampaignRef{}
	if len(postIDs) > 0 {
		placeholders := strings.Repeat("?,", len(postIDs))
		placeholders = placeholders[:len(placeholders)-1]
		args := make([]any, 0, len(postIDs)+1)
		args = append(args, userID)
		for _, id := range postIDs {
			args = append(args, id)
		}
		rows, err := db.Select[postCampaignRow](ctx,
			"select cp.post_id as post_id, c.id as campaign_id, c.name as campaign_name "+
				"from campaign_posts cp join campaigns c on c.id = cp.campaign_id "+
				"where c.user_id = ? and cp.post_id in ("+placeholders+") order by c.name",
			args...,
		)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			campaignsByPost[r.PostID] = append(campaignsByPost[r.PostID], CampaignRef{ID: r.CampaignID, Name: r.CampaignName})
		}
	}

	views := make([]View, 0, len(list))
	for _, p := range list {
		camps := campaignsByPost[p.ID]
		if camps == nil {
			camps = []CampaignRef{}
		}
		v := View{
			ID: p.ID, Title: p.Title, Status: p.Status, Source: p.Source, TopicTag: p.TopicTag, ReplyControl: p.ReplyControl, ScheduledAt: p.ScheduledAt,
			PublishedAt: p.PublishedAt, Error: p.Error, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
			Items: make([]ItemView, 0, len(p.Items)), Campaigns: camps,
		}
		var total Metrics
		hasMetrics := false
		for _, it := range p.Items {
			iv := ItemView{ID: it.ID, Position: it.Position, Text: it.Text, ThreadsMediaID: it.ThreadsMediaID, Permalink: it.Permalink, Media: []media.View{}}
			for _, id := range it.MediaIDs.V {
				if m, ok := mediaByID[id]; ok {
					iv.Media = append(iv.Media, media.Present(ctx, m))
				}
			}
			if m, ok := metricsByItem[it.ID]; ok {
				iv.Metrics = &m
				total.add(m)
				hasMetrics = true
			}
			if v.Permalink == nil && it.Permalink != nil {
				v.Permalink = it.Permalink
			}
			v.Items = append(v.Items, iv)
		}
		if hasMetrics {
			v.Metrics = &total
		}
		views = append(views, v)
	}
	return views, nil
}

func PresentOne(ctx context.Context, p models.Post) (View, error) {
	views, err := Present(ctx, []models.Post{p})
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}
