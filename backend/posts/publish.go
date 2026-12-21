package posts

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/media"
	"app/models"
	"app/threads"
)

var ErrBusy = errors.New("Utas ini sedang diterbitkan atau sudah terbit.")

// claim moves a post to publishing in one conditional update, so the scheduler and a manual
// publish never post the same thread twice.
func claim(ctx context.Context, id int64) (bool, error) {
	n, err := db.Table("posts").
		WhereEq("id", id).
		WhereEq("user_id", models.OwnerID(ctx)).
		WhereIn("status", []string{models.StatusDraft, models.StatusScheduled, models.StatusFailed}).
		Update(ctx, db.Values{"status": models.StatusPublishing, "error": nil, "updated_at": time.Now().UTC()})
	return n == 1, err
}

// Publish posts every item as a reply to the one before it. Items already on Threads are skipped,
// so a retry after a failure continues the chain instead of posting it again.
func Publish(ctx context.Context, id int64) error {
	ok, err := claim(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrBusy
	}
	err = publishChain(ctx, id)
	values := db.Values{"updated_at": time.Now().UTC()}
	if err != nil {
		values["status"] = models.StatusFailed
		values["error"] = err.Error()
	} else {
		values["status"] = models.StatusPublished
		values["published_at"] = time.Now().UTC()
		values["error"] = nil
	}
	if _, uerr := db.Table("posts").WhereEq("id", id).Update(context.WithoutCancel(ctx), values); uerr != nil {
		return errors.Join(err, uerr)
	}
	return err
}

func publishChain(ctx context.Context, id int64) error {
	client, _, err := threads.FromSettings(ctx)
	if err != nil {
		return err
	}
	post, err := Find(ctx, id)
	if err != nil {
		return err
	}
	if len(post.Items) == 0 {
		return errors.New("Utas belum punya isi.")
	}

	replyTo := ""
	for i, item := range post.Items {
		if item.ThreadsMediaID != nil && *item.ThreadsMediaID != "" {
			replyTo = *item.ThreadsMediaID
			continue
		}
		var urls []string
		if len(item.MediaIDs.V) > 0 {
			rows, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(ctx)).WhereIn("id", item.MediaIDs.V).Get(ctx)
			if err != nil {
				return err
			}
			byID := map[int64]models.Media{}
			for _, m := range rows {
				byID[m.ID] = m
			}
			for _, mid := range item.MediaIDs.V {
				if m, ok := byID[mid]; ok {
					urls = append(urls, media.URL(ctx, m))
				}
			}
		}
		req := threads.Post{Text: strings.TrimSpace(item.Text), ImageURLs: urls, ReplyTo: replyTo}
		if i == 0 && post.TopicTag != nil {
			req.TopicTag = strings.TrimSpace(*post.TopicTag)
		}
		if i == 0 && post.ReplyControl != "" {
			req.ReplyControl = post.ReplyControl
		}
		mediaID, err := client.Create(ctx, req)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		values := db.Values{"threads_media_id": mediaID, "published_at": now}
		if link, err := client.Permalink(ctx, mediaID); err == nil && link != "" {
			values["permalink"] = link
		}
		if err := model.Update(ctx, &item, values); err != nil {
			return err
		}
		replyTo = mediaID
	}
	return nil
}

type duePost struct {
	ID     int64 `db:"id"`
	UserID int64 `db:"user_id"`
}

// PublishDue runs every minute and posts the threads whose time has come, each as its owner.
func PublishDue(ctx context.Context) error {
	due, err := db.Select[duePost](ctx,
		`select id, user_id from posts where status = ? and scheduled_at <= ? order by scheduled_at`,
		models.StatusScheduled, time.Now().UTC())
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range due {
		if err := Publish(models.WithOwner(ctx, p.UserID), p.ID); err != nil && !errors.Is(err, ErrBusy) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// RecoverStuck returns posts left in publishing by a crash to failed, so they can be retried.
func RecoverStuck(ctx context.Context) error {
	_, err := db.Table("posts").
		WhereEq("status", models.StatusPublishing).
		Where("updated_at", "<", time.Now().UTC().Add(-15*time.Minute)).
		Update(ctx, db.Values{"status": models.StatusFailed, "error": "Terhenti saat terbit. Coba lagi untuk melanjutkan.", "updated_at": time.Now().UTC()})
	return err
}
