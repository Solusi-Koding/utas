package posts

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/threads"
)

type syncState struct {
	mu           sync.Mutex
	inFlight     map[string]bool
	lastRun      map[string]time.Time
	backoffUntil map[string]time.Time
}

var guard = &syncState{
	inFlight:     map[string]bool{},
	lastRun:      map[string]time.Time{},
	backoffUntil: map[string]time.Time{},
}

func (g *syncState) tryAcquire(key string, cooldown time.Duration) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.inFlight[key] {
		return false
	}
	now := time.Now()
	if until, ok := g.backoffUntil[key]; ok && now.Before(until) {
		return false
	}
	if last, ok := g.lastRun[key]; ok && now.Sub(last) < cooldown {
		return false
	}
	g.inFlight[key] = true
	return true
}

func (g *syncState) release(key string, hadErr bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.inFlight, key)
	now := time.Now()
	g.lastRun[key] = now
	if hadErr {
		g.backoffUntil[key] = now.Add(10 * time.Minute)
	} else {
		delete(g.backoffUntil, key)
	}
}

func refreshItemsMetrics(ctx context.Context, client threads.Client, items []models.PostItem, now time.Time) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}
	type metricResult struct {
		itemID  int64
		metrics threads.Metrics
		err     error
	}
	results := make([]metricResult, len(items))
	jobs := make(chan int, len(items))
	for i := range items {
		jobs <- i
	}
	close(jobs)
	workers := min(4, len(items))
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				if items[i].ThreadsMediaID == nil {
					continue
				}
				m, err := client.MediaMetrics(ctx, *items[i].ThreadsMediaID)
				results[i] = metricResult{itemID: items[i].ID, metrics: m, err: err}
			}
		}()
	}
	wg.Wait()

	var errs []error
	updated := 0
	for _, res := range results {
		if res.itemID == 0 {
			continue
		}
		if res.err != nil {
			errs = append(errs, res.err)
			continue
		}
		m := res.metrics
		if _, _, err := model.UpdateOrCreate[models.ItemMetric](ctx,
			db.Values{"post_item_id": res.itemID},
			db.Values{"views": m.Views, "likes": m.Likes, "replies": m.Replies, "reposts": m.Reposts, "quotes": m.Quotes, "shares": m.Shares, "fetched_at": now},
		); err != nil {
			errs = append(errs, err)
			continue
		}
		updated++
	}
	return updated, errors.Join(errs...)
}

// SyncHot refreshes only recent Threads activity: last 2 days of new posts, items <= 48h old, and follower count.
func SyncHot(ctx context.Context, cooldown time.Duration) (bool, error) {
	ownerID := models.OwnerID(ctx)
	key := fmt.Sprintf("hot:%d", ownerID)
	if !guard.tryAcquire(key, cooldown) {
		return false, nil
	}
	var hadErr bool
	defer func() { guard.release(key, hadErr) }()

	client, setting, err := threads.FromSettings(ctx)
	if errors.Is(err, threads.ErrNotConnected) {
		return false, nil
	}
	if err != nil {
		hadErr = true
		return false, err
	}

	now := time.Now().UTC()
	loc := setting.Location()
	var errs []error
	changed := false

	if imported, err := ImportThreads(ctx, client, 2); err != nil {
		errs = append(errs, err)
	} else if imported > 0 {
		changed = true
	}

	postIDs, err := db.Table("posts").WhereEq("user_id", ownerID).Pluck[int64](ctx, "id")
	if err == nil && len(postIDs) > 0 {
		items, err := model.Query[models.PostItem]().
			WhereIn("post_id", postIDs).
			WhereNotNull("threads_media_id").
			Where("published_at", ">=", now.Add(-48*time.Hour)).
			OrderByRaw("published_at desc").
			Limit(15).
			Get(ctx)
		if err != nil {
			errs = append(errs, err)
		} else if n, err := refreshItemsMetrics(ctx, client, items, now); err != nil {
			errs = append(errs, err)
		} else if n > 0 {
			changed = true
		}
	}

	if followers, err := client.Followers(ctx); err != nil {
		errs = append(errs, err)
	} else {
		today := now.In(loc).Format("2006-01-02")
		_, _, _ = model.UpdateOrCreate[models.AccountDay](ctx, db.Values{"user_id": setting.UserID, "date": today}, db.Values{"followers": followers})
		if err := model.Update(ctx, &setting, db.Values{"followers_count": followers, "insights_refreshed_at": now}); err != nil {
			errs = append(errs, err)
		} else {
			changed = true
		}
	}

	if days, err := client.DailyViews(ctx, now.AddDate(0, 0, -2), now); err == nil {
		for date, views := range days {
			_, _, _ = model.UpdateOrCreate[models.AccountDay](ctx, db.Values{"user_id": setting.UserID, "date": date}, db.Values{"views": views})
		}
	}

	if len(errs) > 0 {
		hadErr = true
	}
	return changed, errors.Join(errs...)
}

// SyncHotTick is the 10-minute background tick for hot posts.
func SyncHotTick(ctx context.Context) error {
	_, err := SyncHot(ctx, 8*time.Minute)
	return err
}

// SyncWarm refreshes posts aged 2..14 days and the last 7 days of daily account views.
func SyncWarm(ctx context.Context) error {
	ownerID := models.OwnerID(ctx)
	key := fmt.Sprintf("warm:%d", ownerID)
	if !guard.tryAcquire(key, 45*time.Minute) {
		return nil
	}
	var hadErr bool
	defer func() { guard.release(key, hadErr) }()

	client, setting, err := threads.FromSettings(ctx)
	if errors.Is(err, threads.ErrNotConnected) {
		return nil
	}
	if err != nil {
		hadErr = true
		return err
	}

	now := time.Now().UTC()
	var errs []error
	postIDs, err := db.Table("posts").WhereEq("user_id", ownerID).Pluck[int64](ctx, "id")
	if err == nil && len(postIDs) > 0 {
		items, err := model.Query[models.PostItem]().
			WhereIn("post_id", postIDs).
			WhereNotNull("threads_media_id").
			Where("published_at", "<", now.Add(-48*time.Hour)).
			Where("published_at", ">=", now.AddDate(0, 0, -14)).
			OrderByRaw("published_at desc").
			Limit(40).
			Get(ctx)
		if err != nil {
			errs = append(errs, err)
		} else if _, err := refreshItemsMetrics(ctx, client, items, now); err != nil {
			errs = append(errs, err)
		}
	}

	if days, err := client.DailyViews(ctx, now.AddDate(0, 0, -7), now); err != nil {
		errs = append(errs, err)
	} else {
		for date, views := range days {
			if _, _, err := model.UpdateOrCreate[models.AccountDay](ctx, db.Values{"user_id": setting.UserID, "date": date}, db.Values{"views": views}); err != nil {
				errs = append(errs, err)
			}
		}
	}

	if len(errs) > 0 {
		hadErr = true
	}
	return errors.Join(errs...)
}

// SyncPostIfStale refreshes a single published post if its metrics are older than its age-based threshold.
func SyncPostIfStale(ctx context.Context, post models.Post) (bool, error) {
	if post.Status != models.StatusPublished {
		return false, nil
	}
	cooldown := 5 * time.Minute
	if post.PublishedAt != nil && time.Since(*post.PublishedAt) > 7*24*time.Hour {
		cooldown = 60 * time.Minute
	}
	key := fmt.Sprintf("post:%d", post.ID)
	if !guard.tryAcquire(key, cooldown) {
		return false, nil
	}
	var hadErr bool
	defer func() { guard.release(key, hadErr) }()

	// Also check DB fetched_at so server restarts don't immediately re-fetch fresh posts.
	var itemIDs []int64
	for _, it := range post.Items {
		itemIDs = append(itemIDs, it.ID)
	}
	if len(itemIDs) > 0 {
		if latest, err := model.Query[models.ItemMetric]().WhereIn("post_item_id", itemIDs).OrderByRaw("fetched_at desc").First(ctx); err == nil {
			if time.Since(latest.FetchedAt) < cooldown {
				return false, nil
			}
		}
	}

	_, err := RefreshPost(ctx, post)
	if err != nil {
		hadErr = true
		return false, err
	}
	return true, nil
}

// SyncCampaignIfStale refreshes published posts in a campaign in the background (with 30m cooldown).
func SyncCampaignIfStale(ctx context.Context, userID, campaignID int64) bool {
	ctx = models.WithOwner(ctx, userID)
	key := fmt.Sprintf("campaign:%d", campaignID)
	if !guard.tryAcquire(key, 30*time.Minute) {
		return false
	}
	var hadErr bool
	defer func() { guard.release(key, hadErr) }()

	client, _, err := threads.FromSettings(ctx)
	if err != nil {
		return false
	}
	postIDs, err := db.Table("campaign_posts").WhereEq("campaign_id", campaignID).Pluck[int64](ctx, "post_id")
	if err != nil || len(postIDs) == 0 {
		return false
	}
	items, err := model.Query[models.PostItem]().
		WhereIn("post_id", postIDs).
		WhereNotNull("threads_media_id").
		Limit(30).
		Get(ctx)
	if err != nil || len(items) == 0 {
		return false
	}
	n, err := refreshItemsMetrics(ctx, client, items, time.Now().UTC())
	if err != nil {
		hadErr = true
	}
	return n > 0
}

// SyncRepliesIfStale pulls recent replies (last 3 days) when the per-user replies cooldown has elapsed.
func SyncRepliesIfStale(ctx context.Context, cooldown time.Duration) (bool, error) {
	ownerID := models.OwnerID(ctx)
	key := fmt.Sprintf("replies:%d", ownerID)
	if !guard.tryAcquire(key, cooldown) {
		return false, nil
	}
	var hadErr bool
	defer func() { guard.release(key, hadErr) }()

	added, err := SyncReplies(ctx, 3)
	if errors.Is(err, threads.ErrNotConnected) {
		return false, nil
	}
	if err != nil {
		hadErr = true
		return added > 0, err
	}
	return added > 0, nil
}
