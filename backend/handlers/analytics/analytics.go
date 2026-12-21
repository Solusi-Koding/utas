package analytics

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/models"
	"app/posts"
	"app/stats"
)

type Range struct {
	Days    int    `json:"days"`
	Sort    string `json:"sort"`
	Q       string `json:"q"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

func days(n int) int {
	switch n {
	case 7, 30, 90:
		return n
	}
	return 30
}

func Summary(r *web.Request) *web.Response {
	q, err := r.Query[Range]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := stats.Build(r, days(q.Days))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(s)
}

type row struct {
	Post           posts.View    `json:"post"`
	Metrics        posts.Metrics `json:"metrics"`
	EngagementRate float64       `json:"engagement_rate"`
}

func loadSortedRows(r *web.Request, q Range) ([]row, error) {
	since := time.Now().UTC().AddDate(0, 0, -days(q.Days))
	list, err := posts.Query(r).WhereEq("status", models.StatusPublished).Where("published_at", ">=", since).Get(r)
	if err != nil {
		return nil, err
	}
	views, err := posts.Present(r, list)
	if err != nil {
		return nil, err
	}
	term := strings.ToLower(strings.TrimSpace(q.Q))
	rows := make([]row, 0, len(views))
	for _, v := range views {
		if term != "" {
			match := strings.Contains(strings.ToLower(v.Title), term) ||
				(v.TopicTag != nil && strings.Contains(strings.ToLower(*v.TopicTag), term)) ||
				(len(v.Items) > 0 && strings.Contains(strings.ToLower(v.Items[0].Text), term))
			if !match {
				continue
			}
		}
		m := posts.Metrics{}
		if v.Metrics != nil {
			m = *v.Metrics
		}
		var er float64
		if m.Views > 0 {
			eng := m.Likes + m.Replies + m.Reposts + m.Quotes
			er = math.Round((float64(eng)/float64(m.Views))*10000) / 100
		}
		rows = append(rows, row{Post: v, Metrics: m, EngagementRate: er})
	}
	key := func(x row) float64 {
		switch q.Sort {
		case "likes":
			return float64(x.Metrics.Likes)
		case "replies":
			return float64(x.Metrics.Replies)
		case "reposts":
			return float64(x.Metrics.Reposts)
		case "engagement":
			return x.EngagementRate
		case "published_at":
			if x.Post.PublishedAt != nil {
				return float64(x.Post.PublishedAt.Unix())
			}
			return 0
		}
		return float64(x.Metrics.Views)
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		ka, kb := key(a), key(b)
		switch {
		case ka > kb:
			return -1
		case ka < kb:
			return 1
		}
		return 0
	})
	return rows, nil
}

func Posts(r *web.Request) *web.Response {
	q, err := r.Query[Range]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := loadSortedRows(r, q)
	if err != nil {
		return web.Fail(err)
	}
	if q.Page < 1 {
		q.Page = 1
	}
	perPage := q.PerPage
	if perPage < 10 {
		perPage = 20
	} else if perPage > 100 {
		perPage = 100
	}
	total := int64(len(rows))
	start := (q.Page - 1) * perPage
	if start > len(rows) {
		start = len(rows)
	}
	end := min(start+perPage, len(rows))
	last := int((total + int64(perPage) - 1) / int64(perPage))
	return web.JSON(map[string]any{
		"data": rows[start:end],
		"meta": map[string]any{"page": q.Page, "per_page": perPage, "total": total, "last_page": max(last, 1)},
	})
}

func Export(r *web.Request) *web.Response {
	q, err := r.Query[Range]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := loadSortedRows(r, q)
	if err != nil {
		return web.Fail(err)
	}
	setting, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := setting.Location()

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Judul", "Topik", "Tanggal Terbit", "Tayangan", "Suka", "Balasan", "Repost", "Kutipan", "Engagement Rate (%)", "Permalink"})
	for _, item := range rows {
		topic := ""
		if item.Post.TopicTag != nil {
			topic = *item.Post.TopicTag
		}
		pub := ""
		if item.Post.PublishedAt != nil {
			pub = item.Post.PublishedAt.In(loc).Format("2006-01-02 15:04")
		}
		link := ""
		if item.Post.Permalink != nil {
			link = *item.Post.Permalink
		}
		_ = w.Write([]string{
			item.Post.Title,
			topic,
			pub,
			strconv.FormatInt(item.Metrics.Views, 10),
			strconv.FormatInt(item.Metrics.Likes, 10),
			strconv.FormatInt(item.Metrics.Replies, 10),
			strconv.FormatInt(item.Metrics.Reposts, 10),
			strconv.FormatInt(item.Metrics.Quotes, 10),
			fmt.Sprintf("%.2f", item.EngagementRate),
			link,
		})
	}
	w.Flush()
	filename := fmt.Sprintf("utas-analytics-%dd.csv", days(q.Days))
	return web.Text(buf.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
}

func Refresh(r *web.Request) *web.Response {
	ctx, cancel := context.WithTimeout(r, 3*time.Minute)
	defer cancel()
	if err := posts.SyncInsights(ctx); err != nil {
		return web.JSON(map[string]string{"message": "Sebagian data gagal diambil: " + err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(map[string]any{"ok": true})
}
