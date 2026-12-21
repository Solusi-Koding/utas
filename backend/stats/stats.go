package stats

import (
	"context"
	"math"
	"sort"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Totals struct {
	Views   int64 `json:"views"`
	Likes   int64 `json:"likes"`
	Replies int64 `json:"replies"`
	Reposts int64 `json:"reposts"`
	Quotes  int64 `json:"quotes"`
	Shares  int64 `json:"shares"`
}

type Day struct {
	Date      string `json:"date"`
	Views     int64  `json:"views"`
	Likes     int64  `json:"likes"`
	Replies   int64  `json:"replies"`
	Reposts   int64  `json:"reposts"`
	Quotes    int64  `json:"quotes"`
	Followers *int64 `json:"followers"`
}

type Hour struct {
	Hour     int   `json:"hour"`
	Posts    int   `json:"posts"`
	AvgViews int64 `json:"avg_views"`
}

type HeatmapCell struct {
	Day      int   `json:"day"` // 0=Sen..6=Min
	Hour     int   `json:"hour"`
	Posts    int   `json:"posts"`
	AvgViews int64 `json:"avg_views"`
}

type LengthStat struct {
	Bucket   string `json:"bucket"`
	Label    string `json:"label"`
	Posts    int    `json:"posts"`
	AvgViews int64  `json:"avg_views"`
}

type Followers struct {
	Current int64 `json:"current"`
	Change  int64 `json:"change"`
}

type TopicStat struct {
	Topic          string  `json:"topic"`
	Posts          int     `json:"posts"`
	Views          int64   `json:"views"`
	Likes          int64   `json:"likes"`
	Replies        int64   `json:"replies"`
	Reposts        int64   `json:"reposts"`
	EngagementRate float64 `json:"engagement_rate"`
}

type CampaignStat struct {
	ID             int64   `json:"id" db:"id"`
	Name           string  `json:"name" db:"name"`
	ClientName     string  `json:"client_name" db:"client_name"`
	Posts          int     `json:"posts" db:"posts"`
	Views          int64   `json:"views" db:"views"`
	Likes          int64   `json:"likes" db:"likes"`
	Replies        int64   `json:"replies" db:"replies"`
	Reposts        int64   `json:"reposts" db:"reposts"`
	Quotes         int64   `json:"quotes" db:"quotes"`
	Shares         int64   `json:"shares" db:"shares"`
	EngagementRate float64 `json:"engagement_rate"`
}

type Summary struct {
	Totals      Totals         `json:"totals"`
	Previous    Totals         `json:"previous"`
	Followers   Followers      `json:"followers"`
	Daily       []Day          `json:"daily"`
	BestHours   []Hour         `json:"best_hours"`
	Heatmap     []HeatmapCell  `json:"heatmap"`
	LengthStats []LengthStat   `json:"length_stats"`
	Topics      []TopicStat    `json:"topics"`
	Campaigns   []CampaignStat `json:"campaigns"`
	RefreshedAt *time.Time     `json:"refreshed_at"`
}

type itemRow struct {
	PostID      int64     `db:"post_id"`
	PublishedAt time.Time `db:"published_at"`
	Views       int64     `db:"views"`
	Likes       int64     `db:"likes"`
	Replies     int64     `db:"replies"`
	Reposts     int64     `db:"reposts"`
	Quotes      int64     `db:"quotes"`
	Shares      int64     `db:"shares"`
}

// items returns metrics of every item published in [from, to), the numbers credited to the day it went out.
func items(ctx context.Context, from, to time.Time) ([]itemRow, error) {
	return db.Select[itemRow](ctx, `
		select pi.post_id, pi.published_at, m.views, m.likes, m.replies, m.reposts, m.quotes, m.shares
		from post_items pi
		join item_metrics m on m.post_item_id = pi.id
		join posts p on p.id = pi.post_id
		where p.user_id = ? and pi.published_at >= ? and pi.published_at < ?`, models.OwnerID(ctx), from.UTC(), to.UTC())
}

func sum(rows []itemRow) Totals {
	var t Totals
	for _, r := range rows {
		t.Likes += r.Likes
		t.Replies += r.Replies
		t.Reposts += r.Reposts
		t.Quotes += r.Quotes
		t.Shares += r.Shares
	}
	return t
}

func accountDays(ctx context.Context, from, to string) (map[string]models.AccountDay, error) {
	rows, err := model.Query[models.AccountDay]().WhereEq("user_id", models.OwnerID(ctx)).Where("date", ">=", from).Where("date", "<=", to).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]models.AccountDay{}
	for _, r := range rows {
		out[r.Date] = r
	}
	return out, nil
}

// Build summarises the last n local days ending today, plus the n days before for comparison.
func Build(ctx context.Context, n int) (Summary, error) {
	s, err := models.LoadSetting(ctx)
	if err != nil {
		return Summary{}, err
	}
	loc := s.Location()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	start := today.AddDate(0, 0, -(n - 1))
	end := today.AddDate(0, 0, 1)
	prevStart := start.AddDate(0, 0, -n)

	rows, err := items(ctx, prevStart, end)
	if err != nil {
		return Summary{}, err
	}
	days, err := accountDays(ctx, prevStart.Format("2006-01-02"), today.Format("2006-01-02"))
	if err != nil {
		return Summary{}, err
	}

	var cur, prev []itemRow
	for _, r := range rows {
		if r.PublishedAt.Before(start) {
			prev = append(prev, r)
		} else {
			cur = append(cur, r)
		}
	}
	out := Summary{Totals: sum(cur), Previous: sum(prev), RefreshedAt: s.InsightsRefreshedAt, Daily: make([]Day, 0, n)}

	byDate := map[string]*Day{}
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		day := Day{Date: key}
		if a, ok := days[key]; ok {
			day.Views = a.Views
			day.Followers = a.Followers
		}
		out.Totals.Views += day.Views
		out.Daily = append(out.Daily, day)
	}
	for i := range out.Daily {
		byDate[out.Daily[i].Date] = &out.Daily[i]
	}
	for d := prevStart; d.Before(start); d = d.AddDate(0, 0, 1) {
		out.Previous.Views += days[d.Format("2006-01-02")].Views
	}
	for _, r := range cur {
		if day := byDate[r.PublishedAt.In(loc).Format("2006-01-02")]; day != nil {
			day.Likes += r.Likes
			day.Replies += r.Replies
			day.Reposts += r.Reposts
			day.Quotes += r.Quotes
		}
	}

	out.Followers.Current = s.FollowersCount
	for _, day := range out.Daily {
		if day.Followers != nil {
			out.Followers.Change = s.FollowersCount - *day.Followers
			break
		}
	}

	out.BestHours, out.Heatmap, out.LengthStats, err = bestHoursAndInsights(ctx, loc)
	if err != nil {
		return out, err
	}
	out.Topics, err = topicStats(ctx, start, end)
	if err != nil {
		return out, err
	}
	out.Campaigns, err = byCampaign(ctx, s.UserID, start, end)
	return out, err
}

func byCampaign(ctx context.Context, userID int64, from, to time.Time) ([]CampaignStat, error) {
	rows, err := db.Select[CampaignStat](ctx, `
		select
			c.id,
			c.name,
			c.client_name,
			count(distinct p.id) as posts,
			coalesce(sum(im.views), 0) as views,
			coalesce(sum(im.likes), 0) as likes,
			coalesce(sum(im.replies), 0) as replies,
			coalesce(sum(im.reposts), 0) as reposts,
			coalesce(sum(im.quotes), 0) as quotes,
			coalesce(sum(im.shares), 0) as shares
		from campaigns c
		join campaign_posts cp on cp.campaign_id = c.id
		join posts p on p.id = cp.post_id and p.status = 'published' and p.published_at >= ? and p.published_at < ?
		left join post_items pi on pi.post_id = p.id
		left join item_metrics im on im.post_item_id = pi.id
		where c.user_id = ?
		group by c.id
		order by views desc, c.id desc
	`, from, to, userID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []CampaignStat{}, nil
	}
	for i := range rows {
		if rows[i].Views > 0 {
			inter := rows[i].Likes + rows[i].Replies + rows[i].Reposts + rows[i].Quotes + rows[i].Shares
			rows[i].EngagementRate = math.Round(float64(inter)/float64(rows[i].Views)*1000) / 10
		}
	}
	return rows, nil
}

type topicRow struct {
	Topic   string `db:"topic"`
	PostID  int64  `db:"post_id"`
	Views   int64  `db:"views"`
	Likes   int64  `db:"likes"`
	Replies int64  `db:"replies"`
	Reposts int64  `db:"reposts"`
	Quotes  int64  `db:"quotes"`
}

func topicStats(ctx context.Context, from, to time.Time) ([]TopicStat, error) {
	rows, err := db.Select[topicRow](ctx, `
		select p.topic_tag as topic, p.id as post_id,
			coalesce(sum(m.views), 0) as views,
			coalesce(sum(m.likes), 0) as likes,
			coalesce(sum(m.replies), 0) as replies,
			coalesce(sum(m.reposts), 0) as reposts,
			coalesce(sum(m.quotes), 0) as quotes
		from posts p
		join post_items pi on pi.post_id = p.id
		join item_metrics m on m.post_item_id = pi.id
		where p.user_id = ? and p.status = ? and p.topic_tag is not null and p.topic_tag != ''
			and p.published_at >= ? and p.published_at < ?
		group by p.topic_tag, p.id`, models.OwnerID(ctx), models.StatusPublished, from.UTC(), to.UTC())
	if err != nil {
		return nil, err
	}
	byTopic := map[string]*TopicStat{}
	engagements := map[string]int64{}
	for _, r := range rows {
		t := byTopic[r.Topic]
		if t == nil {
			t = &TopicStat{Topic: r.Topic}
			byTopic[r.Topic] = t
		}
		t.Posts++
		t.Views += r.Views
		t.Likes += r.Likes
		t.Replies += r.Replies
		t.Reposts += r.Reposts
		engagements[r.Topic] += r.Likes + r.Replies + r.Reposts + r.Quotes
	}
	out := make([]TopicStat, 0, len(byTopic))
	for _, t := range byTopic {
		if t.Views > 0 {
			t.EngagementRate = math.Round((float64(engagements[t.Topic])/float64(t.Views))*10000) / 100
		}
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Views != out[j].Views {
			return out[i].Views > out[j].Views
		}
		return out[i].Posts > out[j].Posts
	})
	return out, nil
}

// bestHoursAndInsights groups the last 90 days of threads by local hour, day×hour heatmap, and thread length.
func bestHoursAndInsights(ctx context.Context, loc *time.Location) ([]Hour, []HeatmapCell, []LengthStat, error) {
	since := time.Now().AddDate(0, 0, -90)
	rows, err := items(ctx, since, time.Now().Add(time.Hour))
	if err != nil {
		return nil, nil, nil, err
	}
	type acc struct {
		day   int
		hour  int
		items int
		views int64
	}
	byPost := map[int64]*acc{}
	for _, r := range rows {
		a := byPost[r.PostID]
		if a == nil {
			local := r.PublishedAt.In(loc)
			dow := (int(local.Weekday()) + 6) % 7 // 0=Mon..6=Sun
			a = &acc{day: dow, hour: local.Hour()}
			byPost[r.PostID] = a
		}
		a.items++
		a.views += r.Views
	}
	hours := map[int]*Hour{}
	totals := map[int]int64{}
	type dhKey struct{ day, hour int }
	hmCounts := map[dhKey]int{}
	hmViews := map[dhKey]int64{}

	bucketDefs := []struct {
		bucket string
		label  string
	}{
		{"1", "1 post (tunggal)"},
		{"2-5", "2–5 post"},
		{"6+", "6+ post (panjang)"},
	}
	lenCounts := map[string]int{}
	lenViews := map[string]int64{}

	for _, a := range byPost {
		h := hours[a.hour]
		if h == nil {
			h = &Hour{Hour: a.hour}
			hours[a.hour] = h
		}
		h.Posts++
		totals[a.hour] += a.views

		k := dhKey{a.day, a.hour}
		hmCounts[k]++
		hmViews[k] += a.views

		b := "6+"
		if a.items <= 1 {
			b = "1"
		} else if a.items <= 5 {
			b = "2-5"
		}
		lenCounts[b]++
		lenViews[b] += a.views
	}
	out := []Hour{}
	for hour := 0; hour < 24; hour++ {
		if h := hours[hour]; h != nil {
			h.AvgViews = totals[hour] / int64(h.Posts)
			out = append(out, *h)
		}
	}
	heatmap := []HeatmapCell{}
	for d := 0; d < 7; d++ {
		for h := 0; h < 24; h++ {
			k := dhKey{d, h}
			if c := hmCounts[k]; c > 0 {
				heatmap = append(heatmap, HeatmapCell{
					Day:      d,
					Hour:     h,
					Posts:    c,
					AvgViews: hmViews[k] / int64(c),
				})
			}
		}
	}
	lengthStats := make([]LengthStat, 0, len(bucketDefs))
	for _, def := range bucketDefs {
		c := lenCounts[def.bucket]
		var avg int64
		if c > 0 {
			avg = lenViews[def.bucket] / int64(c)
		}
		lengthStats = append(lengthStats, LengthStat{
			Bucket:   def.bucket,
			Label:    def.label,
			Posts:    c,
			AvgViews: avg,
		})
	}
	return out, heatmap, lengthStats, nil
}
