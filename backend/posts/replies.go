package posts

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/threads"
)

type publishedItem struct {
	ID             int64  `db:"id"`
	PostID         int64  `db:"post_id"`
	ThreadsMediaID string `db:"threads_media_id"`
}

// SyncReplies stores new replies to the owner's posts published in the last `days` days and returns how many were new.
func SyncReplies(ctx context.Context, days int) (int, error) {
	client, setting, err := threads.FromSettings(ctx)
	if err != nil {
		return 0, err
	}
	items, err := db.Select[publishedItem](ctx, `
		select pi.id, pi.post_id, pi.threads_media_id
		from post_items pi join posts p on p.id = pi.post_id
		where p.user_id = ? and pi.threads_media_id is not null and pi.published_at >= ?
		order by pi.published_at desc limit 60`, setting.UserID, time.Now().UTC().AddDate(0, 0, -days))
	if err != nil {
		return 0, err
	}
	added := 0
	var errs []error
	for _, item := range items {
		n, err := syncItemReplies(ctx, client, setting, item)
		added += n
		if err != nil {
			errs = append(errs, err)
			if len(errs) >= 3 {
				break
			}
		}
	}
	return added, errors.Join(errs...)
}

func parseTime(s string) time.Time {
	at, err := time.Parse("2006-01-02T15:04:05-0700", s)
	if err != nil {
		return time.Now().UTC()
	}
	return at.UTC()
}

// Answer posts the owner's answer under a reader's reply on Threads.
func Answer(ctx context.Context, reply *models.Reply, text string) error {
	client, _, err := threads.FromSettings(ctx)
	if err != nil {
		return err
	}
	if _, err := client.Create(ctx, threads.Post{Text: text, ReplyTo: reply.ThreadsID}); err != nil {
		return err
	}
	now := time.Now().UTC()
	return model.Update(ctx, reply, db.Values{"answer_text": text, "answered_at": now, "done_at": now})
}

// SyncRecentReplies is the scheduled sync: only the last 3 days, where fast answers matter most.
func SyncRecentReplies(ctx context.Context) error {
	_, err := SyncReplies(ctx, 3)
	if errors.Is(err, threads.ErrNotConnected) {
		return nil
	}
	return err
}

func syncItemReplies(ctx context.Context, client threads.Client, setting models.Setting, item publishedItem) (int, error) {
	list, err := client.Conversation(ctx, item.ThreadsMediaID)
	if err != nil {
		return 0, err
	}
	mine := map[string]bool{item.ThreadsMediaID: true}
	for _, r := range list {
		if strings.EqualFold(r.Username, setting.ThreadsUsername) {
			mine[r.ID] = true
		}
	}
	added := 0
	for _, r := range list {
		// Readers talking among themselves are skipped; only replies to the owner's post or answers land in the inbox.
		if r.ID == "" || mine[r.ID] || !mine[r.RepliedTo.ID] {
			continue
		}
		exists, err := db.Table("replies").WhereEq("threads_id", r.ID).Exists(ctx)
		if err != nil {
			return added, err
		}
		if exists {
			continue
		}
		row := models.Reply{
			UserID: setting.UserID, PostID: item.PostID, PostItemID: item.ID, ThreadsID: r.ID,
			Username: r.Username, Text: r.Text, Permalink: r.Permalink, RepliedAt: parseTime(r.Timestamp),
		}
		if err := model.Create(ctx, &row); err != nil {
			return added, err
		}
		added++
	}
	for _, r := range list {
		if !mine[r.ID] || r.ID == item.ThreadsMediaID || r.RepliedTo.ID == "" {
			continue
		}
		at := parseTime(r.Timestamp)
		if _, err := db.Exec(ctx, `update replies set answer_text = ?, answered_at = ?, done_at = coalesce(done_at, ?)
			where user_id = ? and threads_id = ? and answered_at is null`,
			r.Text, at, at, setting.UserID, r.RepliedTo.ID); err != nil {
			return added, err
		}
	}
	return added, nil
}

// RefreshPost pulls fresh numbers, sub-utas chain items, and replies for one published post.
func RefreshPost(ctx context.Context, post models.Post) (int, error) {
	client, setting, err := threads.FromSettings(ctx)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	added := 0
	var errs []error
	if post.Source == SourceThreads {
		if _, err := syncThreadChain(ctx, client, setting.ThreadsUsername, &post); err != nil {
			errs = append(errs, err)
		}
	}
	for _, it := range post.Items {
		if it.ThreadsMediaID == nil {
			continue
		}
		if m, err := client.MediaMetrics(ctx, *it.ThreadsMediaID); err != nil {
			errs = append(errs, err)
		} else if _, _, err := model.UpdateOrCreate[models.ItemMetric](ctx,
			db.Values{"post_item_id": it.ID},
			db.Values{"views": m.Views, "likes": m.Likes, "replies": m.Replies, "reposts": m.Reposts, "quotes": m.Quotes, "shares": m.Shares, "fetched_at": now},
		); err != nil {
			errs = append(errs, err)
		}
		n, err := syncItemReplies(ctx, client, setting, publishedItem{ID: it.ID, PostID: post.ID, ThreadsMediaID: *it.ThreadsMediaID})
		added += n
		if err != nil {
			errs = append(errs, err)
		}
	}
	return added, errors.Join(errs...)
}
