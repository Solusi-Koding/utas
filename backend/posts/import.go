package posts

import (
	"context"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/threads"
)

const SourceThreads = "threads"

// ImportThreads copies posts made straight in the Threads app, so their numbers and replies are tracked too.
func ImportThreads(ctx context.Context, client threads.Client, days int) (int, error) {
	owner := models.OwnerID(ctx)
	list, err := client.Threads(ctx, time.Now().AddDate(0, 0, -days), 300)
	if err != nil {
		return 0, err
	}
	postIDs, err := db.Table("posts").WhereEq("user_id", owner).Pluck[int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	known := map[string]bool{}
	if len(postIDs) > 0 {
		ids, err := db.Table("post_items").WhereIn("post_id", postIDs).WhereNotNull("threads_media_id").Pluck[string](ctx, "threads_media_id")
		if err != nil {
			return 0, err
		}
		for _, id := range ids {
			known[id] = true
		}
	}

	clientUser := ""
	if me, err := client.Me(ctx); err == nil {
		clientUser = me.Username
	}

	added := 0
	for _, t := range list {
		if known[t.ID] || t.MediaType == "REPOST_FACADE" {
			continue
		}
		at, err := time.Parse("2006-01-02T15:04:05-0700", t.Timestamp)
		if err != nil {
			continue
		}
		at = at.UTC()
		id, permalink := t.ID, t.Permalink
		var createdPost models.Post
		err = db.Transaction(ctx, func(ctx context.Context) error {
			p := models.Post{UserID: owner, Title: importTitle(t.Text), Status: models.StatusPublished, Source: SourceThreads, PublishedAt: &at}
			if err := model.Create(ctx, &p); err != nil {
				return err
			}
			item := models.PostItem{PostID: p.ID, Position: 0, Text: t.Text, MediaIDs: db.NewJSON([]int64{}), ThreadsMediaID: &id, Permalink: &permalink, PublishedAt: &at}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
			createdPost = p
			createdPost.Items = []models.PostItem{item}
			return nil
		})
		if err != nil {
			return added, err
		}
		if clientUser != "" {
			_, _ = syncThreadChain(ctx, client, clientUser, &createdPost)
			for _, it := range createdPost.Items {
				if it.ThreadsMediaID != nil {
					known[*it.ThreadsMediaID] = true
				}
			}
		}
		known[t.ID] = true
		added++
	}
	return added, nil
}

// syncThreadChain discovers and appends self-reply sub-utas from Threads Conversation onto a post.
func syncThreadChain(ctx context.Context, client threads.Client, username string, post *models.Post) (int, error) {
	if len(post.Items) == 0 || post.Items[0].ThreadsMediaID == nil || strings.TrimSpace(username) == "" {
		return 0, nil
	}
	rootID := *post.Items[0].ThreadsMediaID
	conv, err := client.Conversation(ctx, rootID)
	if err != nil || len(conv) == 0 {
		return 0, err
	}

	// Collect author's own replies sorted chronologically.
	var own []threads.Reply
	for _, r := range conv {
		if r.ID != "" && r.RepliedTo.ID != "" && strings.EqualFold(r.Username, username) {
			own = append(own, r)
		}
	}
	if len(own) == 0 {
		return 0, nil
	}
	sort.Slice(own, func(i, j int) bool {
		return parseTime(own[i].Timestamp).Before(parseTime(own[j].Timestamp))
	})

	existing := map[string]bool{}
	lastID := rootID
	nextPos := 0
	for _, it := range post.Items {
		if it.Position >= nextPos {
			nextPos = it.Position + 1
		}
		if it.ThreadsMediaID != nil && *it.ThreadsMediaID != "" {
			existing[*it.ThreadsMediaID] = true
			lastID = *it.ThreadsMediaID
		}
	}

	// Walk the author's self-reply chain starting from the root (and appending after lastID).
	added := 0
	curID := rootID
	reachedTail := curID == lastID
	for len(post.Items) < models.MaxItems {
		var next *threads.Reply
		for i := range own {
			if own[i].RepliedTo.ID == curID {
				next = &own[i]
				break
			}
		}
		if next == nil {
			break
		}
		curID = next.ID
		if existing[next.ID] {
			if curID == lastID {
				reachedTail = true
			}
			continue
		}
		if !reachedTail && lastID != rootID {
			// If existing items didn't match this branch, still append at nextPos.
			reachedTail = true
		}
		id, permalink := next.ID, next.Permalink
		at := parseTime(next.Timestamp)
		item := models.PostItem{
			PostID:         post.ID,
			Position:       nextPos,
			Text:           next.Text,
			MediaIDs:       db.NewJSON([]int64{}),
			ThreadsMediaID: &id,
			Permalink:      &permalink,
			PublishedAt:    &at,
		}
		if err := model.Create(ctx, &item); err != nil {
			return added, err
		}
		post.Items = append(post.Items, item)
		existing[id] = true
		nextPos++
		added++
	}
	return added, nil
}

func importTitle(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	line = strings.TrimSpace(line)
	if line == "" {
		return "Utas dari Threads"
	}
	if utf8.RuneCountInString(line) > 60 {
		r := []rune(line)
		line = strings.TrimSpace(string(r[:60])) + "…"
	}
	return line
}
