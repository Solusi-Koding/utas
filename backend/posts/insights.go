package posts

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/threads"
)

// SyncInsights pulls numbers for posts published in the last 90 days, account views per day and the follower count.
func SyncInsights(ctx context.Context) error {
	client, setting, err := threads.FromSettings(ctx)
	if errors.Is(err, threads.ErrNotConnected) {
		return nil
	}
	if err != nil {
		return err
	}
	loc := setting.Location()
	now := time.Now().UTC()
	var errs []error
	if _, err := ImportThreads(ctx, client, 90); err != nil {
		errs = append(errs, err)
	}

	postIDs, err := db.Table("posts").WhereEq("user_id", models.OwnerID(ctx)).Pluck[int64](ctx, "id")
	if err != nil || len(postIDs) == 0 {
		postIDs = []int64{0}
	}
	items, err := model.Query[models.PostItem]().
		WhereIn("post_id", postIDs).
		WhereNotNull("threads_media_id").
		Where("published_at", ">=", now.AddDate(0, 0, -90)).
		Get(ctx)
	if err != nil {
		return err
	}
	type metricResult struct {
		itemID  int64
		metrics threads.Metrics
		err     error
	}
	results := make([]metricResult, len(items))
	if len(items) > 0 {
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
					m, err := client.MediaMetrics(ctx, *items[i].ThreadsMediaID)
					results[i] = metricResult{itemID: items[i].ID, metrics: m, err: err}
				}
			}()
		}
		wg.Wait()
	}
	for _, res := range results {
		if res.err != nil {
			errs = append(errs, res.err)
			continue
		}
		m := res.metrics
		_, _, err = model.UpdateOrCreate[models.ItemMetric](ctx,
			db.Values{"post_item_id": res.itemID},
			db.Values{"views": m.Views, "likes": m.Likes, "replies": m.Replies, "reposts": m.Reposts, "quotes": m.Quotes, "shares": m.Shares, "fetched_at": now},
		)
		if err != nil {
			errs = append(errs, err)
		}
	}

	// Threads keeps account insights for a limited window; 89 days stays inside it.
	days, err := client.DailyViews(ctx, now.AddDate(0, 0, -89), now)
	if err != nil {
		errs = append(errs, err)
	}
	for date, views := range days {
		if _, _, err := model.UpdateOrCreate[models.AccountDay](ctx, db.Values{"user_id": setting.UserID, "date": date}, db.Values{"views": views}); err != nil {
			errs = append(errs, err)
		}
	}

	followers, err := client.Followers(ctx)
	if err != nil {
		errs = append(errs, err)
	} else {
		today := now.In(loc).Format("2006-01-02")
		if _, _, err := model.UpdateOrCreate[models.AccountDay](ctx, db.Values{"user_id": setting.UserID, "date": today}, db.Values{"followers": followers}); err != nil {
			errs = append(errs, err)
		}
		if err := model.Update(ctx, &setting, db.Values{"followers_count": followers, "insights_refreshed_at": now}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// RefreshToken renews the long-lived token when it has less than 10 days left. Threads only refreshes tokens older than a day.
func RefreshToken(ctx context.Context) error {
	client, setting, err := threads.FromSettings(ctx)
	if errors.Is(err, threads.ErrNotConnected) || setting.ThreadsToken == nil {
		return nil
	}
	if err != nil {
		return err
	}
	if setting.ThreadsTokenExpiresAt != nil && time.Until(*setting.ThreadsTokenExpiresAt) > 10*24*time.Hour {
		return nil
	}
	return Renew(ctx, client, setting)
}

func Renew(ctx context.Context, client threads.Client, setting models.Setting) error {
	token, expires, err := client.Refresh(ctx)
	if err != nil {
		return err
	}
	return model.Update(ctx, &setting, db.Values{"threads_token_encrypted": token, "threads_token_expires_at": expires})
}

// EachAccount turns a per-workspace job into a tick that runs it for every user with a Threads token.
func EachAccount(job func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		owners, err := db.Table("settings").WhereNotNull("threads_token_encrypted").WhereNotNull("user_id").Pluck[int64](ctx, "user_id")
		if err != nil {
			return err
		}
		var errs []error
		for _, id := range owners {
			if err := job(models.WithOwner(ctx, id)); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
}
