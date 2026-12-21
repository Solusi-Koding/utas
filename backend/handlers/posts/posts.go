package posts

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
)

type ItemInput struct {
	Text     string  `json:"text"`
	MediaIDs []int64 `json:"media_ids"`
}

type Input struct {
	Title        string      `json:"title"`
	TopicTag     *string     `json:"topic_tag"`
	ReplyControl string      `json:"reply_control"`
	Items        []ItemInput `json:"items"`
	CampaignIDs  *[]int64    `json:"campaign_ids"`
}

func (in *Input) check(ctx context.Context) validation.Errors {
	var errs validation.Errors
	if len(in.Items) == 0 {
		errs.Add("items", "Utas minimal punya 1 post.")
	}
	if len(in.Items) > models.MaxItems {
		errs.Add("items", fmt.Sprintf("Utas maksimal %d post.", models.MaxItems))
	}
	if utf8.RuneCountInString(in.Title) > 200 {
		errs.Add("title", "Judul maksimal 200 karakter.")
	}
	if in.TopicTag != nil && utf8.RuneCountInString(*in.TopicTag) > 50 {
		errs.Add("topic_tag", "Topik maksimal 50 karakter.")
	}
	in.ReplyControl = strings.TrimSpace(in.ReplyControl)
	if in.ReplyControl != "" && in.ReplyControl != "everyone" && in.ReplyControl != "accounts_you_follow" && in.ReplyControl != "mentioned_only" {
		errs.Add("reply_control", "Kontrol balasan tidak valid.")
	}
	var ids []int64
	for i, it := range in.Items {
		in.Items[i].Text = strings.TrimSpace(it.Text)
		field := fmt.Sprintf("items.%d", i)
		if in.Items[i].Text == "" && len(it.MediaIDs) == 0 {
			errs.Add(field+".text", "Isi teks atau tambahkan gambar.")
		}
		if n := utf8.RuneCountInString(in.Items[i].Text); n > models.MaxItemText {
			errs.Add(field+".text", fmt.Sprintf("Maksimal %d karakter (sekarang %d).", models.MaxItemText, n))
		}
		if len(it.MediaIDs) > models.MaxItemMedia {
			errs.Add(field+".media_ids", fmt.Sprintf("Maksimal %d gambar per post.", models.MaxItemMedia))
		}
		ids = append(ids, it.MediaIDs...)
	}
	if len(ids) > 0 {
		found, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(ctx)).WhereIn("id", ids).Pluck[int64](ctx, "id")
		if err == nil && len(uniq(found)) < len(uniq(ids)) {
			errs.Add("items", "Ada gambar yang sudah dihapus.")
		}
	}
	return errs
}

func uniq(ids []int64) map[int64]bool {
	m := map[int64]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func respond(r *web.Request, p models.Post, status int) *web.Response {
	fresh, err := posts.Find(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, fresh)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"post": v}).WithStatus(status)
}

type Filters struct {
	Status     string `json:"status"`
	Source     string `json:"source"`
	Q          string `json:"q"`
	Sort       string `json:"sort"`
	CampaignID int64  `json:"campaign_id"`
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
}

type countRow struct {
	Status string `db:"status"`
	Total  int64  `db:"total"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Page < 1 {
		f.Page = 1
	}
	perPage := f.PerPage
	if perPage < 10 {
		perPage = 20
	} else if perPage > 50 {
		perPage = 50
	}
	ownerID := models.OwnerID(r)
	q := posts.Query(r)
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if f.Source == "utas" || f.Source == "threads" {
		q = q.WhereEq("source", f.Source)
	}
	if f.CampaignID > 0 {
		q = q.WhereRaw("exists (select 1 from campaign_posts cp join campaigns c on c.id = cp.campaign_id where cp.post_id = posts.id and cp.campaign_id = ? and c.user_id = ?)", f.CampaignID, ownerID)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		q = q.WhereGroup(func(w *model.Builder[models.Post]) *model.Builder[models.Post] {
			return w.WhereContains("title", term).OrHasWhere[models.PostItem]("items", func(i *model.Builder[models.PostItem]) *model.Builder[models.PostItem] {
				return i.WhereContains("text", term)
			})
		})
	}
	total, err := q.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	orderClause := "coalesce(scheduled_at, published_at, updated_at) desc, id desc"
	switch f.Sort {
	case "oldest":
		orderClause = "coalesce(scheduled_at, published_at, updated_at) asc, id asc"
	case "scheduled":
		orderClause = "case when scheduled_at is null then 1 else 0 end asc, scheduled_at asc, updated_at desc"
	case "views":
		orderClause = "(select coalesce(sum(im.views), 0) from post_items pi join item_metrics im on im.post_item_id = pi.id where pi.post_id = posts.id) desc, coalesce(published_at, updated_at) desc"
	default:
		if f.Status == models.StatusScheduled {
			orderClause = "scheduled_at asc, id asc"
		} else if f.Status == models.StatusPublished {
			orderClause = "published_at desc, id desc"
		}
	}
	list, err := q.OrderByRaw(orderClause).Limit(perPage).Offset((f.Page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := posts.Present(r, list)
	if err != nil {
		return web.Fail(err)
	}
	countRows, err := db.Select[countRow](r, "select status, count(*) as total from posts where user_id = ? group by status", ownerID)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int64{
		"all":                  0,
		models.StatusDraft:     0,
		models.StatusScheduled: 0,
		models.StatusPublished: 0,
		models.StatusFailed:    0,
	}
	for _, c := range countRows {
		counts[c.Status] = c.Total
		counts["all"] += c.Total
	}
	last := (total + perPage - 1) / perPage
	return web.JSON(map[string]any{
		"data":   views,
		"meta":   map[string]any{"page": f.Page, "per_page": perPage, "total": total, "last_page": max(last, 1)},
		"counts": counts,
	})
}

func Show(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, p)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"post": v})
}

func Store(r *web.Request) *web.Response {
	in, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if errs := in.check(r); len(errs) > 0 {
		return web.InvalidErrors(errs)
	}
	p, err := db.TransactionValue(r, func(ctx context.Context) (models.Post, error) {
		p := models.Post{UserID: models.OwnerID(r), Title: strings.TrimSpace(in.Title), Status: models.StatusDraft, Source: "utas", TopicTag: clean(in.TopicTag), ReplyControl: in.ReplyControl}
		if err := model.Create(ctx, &p); err != nil {
			return p, err
		}
		if err := writeItems(ctx, p.ID, in.Items); err != nil {
			return p, err
		}
		return p, syncPostCampaigns(ctx, p.UserID, p.ID, in.CampaignIDs)
	})
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, p, 201)
}

func Update(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	if !p.Editable() {
		return web.JSON(map[string]string{"message": "Utas yang sudah terbit tidak bisa diubah."}).WithStatus(409)
	}
	in, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if errs := in.check(r); len(errs) > 0 {
		return web.InvalidErrors(errs)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &p, db.Values{"title": strings.TrimSpace(in.Title), "topic_tag": clean(in.TopicTag), "reply_control": in.ReplyControl}); err != nil {
			return err
		}
		// A failed post may already have part of its chain on Threads, and those items must stay.
		published := 0
		for _, it := range p.Items {
			if it.ThreadsMediaID != nil {
				published++
			}
		}
		if _, err := model.Query[models.PostItem]().WhereEq("post_id", p.ID).WhereNull("threads_media_id").Delete(ctx); err != nil {
			return err
		}
		if published > len(in.Items) {
			published = len(in.Items)
		}
		if err := writeItemsFrom(ctx, p.ID, in.Items[published:], published); err != nil {
			return err
		}
		return syncPostCampaigns(ctx, p.UserID, p.ID, in.CampaignIDs)
	})
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, p, 200)
}

func Destroy(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	if p.Status == models.StatusPublishing {
		return web.JSON(map[string]string{"message": "Tunggu sampai utas selesai terbit."}).WithStatus(409)
	}
	if err := model.Delete(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func clean(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func writeItems(ctx context.Context, postID int64, items []ItemInput) error {
	return writeItemsFrom(ctx, postID, items, 0)
}

func writeItemsFrom(ctx context.Context, postID int64, items []ItemInput, start int) error {
	for i, it := range items {
		ids := it.MediaIDs
		if ids == nil {
			ids = []int64{}
		}
		item := models.PostItem{PostID: postID, Position: start + i, Text: it.Text, MediaIDs: db.NewJSON(ids)}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}
	return nil
}

func syncPostCampaigns(ctx context.Context, userID int64, postID int64, campaignIDs *[]int64) error {
	if campaignIDs == nil {
		return nil
	}
	if _, err := model.Query[models.CampaignPost]().WhereEq("post_id", postID).Delete(ctx); err != nil {
		return err
	}
	if len(*campaignIDs) == 0 {
		return nil
	}
	validIDs, err := model.Query[models.Campaign]().WhereEq("user_id", userID).WhereIn("id", *campaignIDs).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, cid := range validIDs {
		if seen[cid] {
			continue
		}
		seen[cid] = true
		cp := models.CampaignPost{CampaignID: cid, PostID: postID}
		if err := model.Create(ctx, &cp); err != nil {
			return err
		}
	}
	return nil
}

type SetCampaignsInput struct {
	CampaignIDs []int64 `json:"campaign_ids"`
}

func SetCampaigns(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	in, err := r.Bind[SetCampaignsInput]()
	if err != nil {
		return web.Fail(err)
	}
	ids := in.CampaignIDs
	if ids == nil {
		ids = []int64{}
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		return syncPostCampaigns(ctx, p.UserID, p.ID, &ids)
	}); err != nil {
		return web.Fail(err)
	}
	return respond(r, p, 200)
}

type BulkInput struct {
	IDs        []int64 `json:"ids"`
	Action     string  `json:"action"`
	CampaignID int64   `json:"campaign_id"`
}

func Bulk(r *web.Request) *web.Response {
	in, err := r.Bind[BulkInput]()
	if err != nil {
		return web.Fail(err)
	}
	if len(in.IDs) == 0 || len(in.IDs) > 50 {
		return web.Invalid("ids", "Pilih 1 sampai 50 utas.")
	}
	switch in.Action {
	case "delete", "queue", "unschedule", "add_to_campaign", "remove_from_campaign":
	default:
		return web.Invalid("action", "Aksi tidak dikenal.")
	}
	if in.Action == "add_to_campaign" || in.Action == "remove_from_campaign" {
		if in.CampaignID <= 0 {
			return web.Invalid("campaign_id", "Pilih campaign terlebih dahulu.")
		}
		if _, err := model.Query[models.Campaign]().WhereEq("user_id", models.OwnerID(r)).Find(r, in.CampaignID); err != nil {
			return web.Fail(err)
		}
	}

	list, err := posts.Query(r).WhereIn("id", in.IDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var setting models.Setting
	if in.Action == "queue" {
		setting, err = models.LoadSetting(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	affected, skipped := 0, 0
	for _, p := range list {
		switch in.Action {
		case "delete":
			if p.Status == models.StatusPublishing {
				skipped++
				continue
			}
			if err := model.Delete(r, &p); err != nil {
				return web.Fail(err)
			}
			affected++
		case "unschedule":
			if p.Status != models.StatusScheduled {
				skipped++
				continue
			}
			if err := model.Update(r, &p, db.Values{"status": models.StatusDraft, "scheduled_at": nil}); err != nil {
				return web.Fail(err)
			}
			affected++
		case "queue":
			if p.Status == models.StatusPublished || p.Status == models.StatusPublishing || len(p.Items) == 0 {
				skipped++
				continue
			}
			at, err := posts.NextSlot(r, setting, time.Now())
			if err != nil {
				if affected > 0 {
					return web.JSON(map[string]any{"affected": affected, "skipped": skipped + 1, "message": err.Error()})
				}
				return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
			}
			if err := model.Update(r, &p, db.Values{"status": models.StatusScheduled, "scheduled_at": at, "error": nil}); err != nil {
				return web.Fail(err)
			}
			affected++
		case "add_to_campaign":
			exists, err := model.Query[models.CampaignPost]().WhereEq("campaign_id", in.CampaignID).WhereEq("post_id", p.ID).Count(r)
			if err != nil {
				return web.Fail(err)
			}
			if exists > 0 {
				skipped++
				continue
			}
			cp := models.CampaignPost{CampaignID: in.CampaignID, PostID: p.ID}
			if err := model.Create(r, &cp); err != nil {
				return web.Fail(err)
			}
			affected++
		case "remove_from_campaign":
			n, err := model.Query[models.CampaignPost]().WhereEq("campaign_id", in.CampaignID).WhereEq("post_id", p.ID).Delete(r)
			if err != nil {
				return web.Fail(err)
			}
			if n == 0 {
				skipped++
				continue
			}
			affected++
		}
	}
	return web.JSON(map[string]any{"affected": affected, "skipped": skipped})
}
