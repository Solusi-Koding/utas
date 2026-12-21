package inbox

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/posts"
	"app/threads"
)

type Filters struct {
	Status  string `json:"status"`
	PostID  int64  `json:"post_id"`
	Q       string `json:"q"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

type ReplyView struct {
	models.Reply
	PostTitle string `json:"post_title"`
	PostText  string `json:"post_text"`
}

type postRef struct {
	ID    int64  `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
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
	} else if perPage > 100 {
		perPage = 100
	}
	ownerID := models.OwnerID(r)
	q := model.Query[models.Reply]().WhereEq("user_id", ownerID)
	if f.PostID > 0 {
		q = q.WhereEq("post_id", f.PostID)
	}
	switch f.Status {
	case "answered":
		q = q.WhereNotNull("answered_at")
	case "all":
	default:
		q = q.WhereNull("done_at")
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		q = q.WhereRaw("(lower(username) like ? or lower(text) like ? or lower(coalesce(answer_text, '')) like ?)", like, like, like)
	}
	total, err := q.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := q.OrderByDesc("replied_at").OrderByDesc("id").Limit(perPage).Offset((f.Page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	itemIDs, postIDs := []int64{0}, []int64{0}
	for _, row := range rows {
		itemIDs = append(itemIDs, row.PostItemID)
		postIDs = append(postIDs, row.PostID)
	}
	items, err := model.Query[models.PostItem]().WhereIn("id", itemIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := model.Query[models.Post]().WhereIn("id", postIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	texts, titles := map[int64]string{}, map[int64]string{}
	for _, it := range items {
		texts[it.ID] = it.Text
	}
	for _, p := range list {
		titles[p.ID] = p.Title
	}
	out := make([]ReplyView, 0, len(rows))
	for _, row := range rows {
		out = append(out, ReplyView{Reply: row, PostTitle: titles[row.PostID], PostText: texts[row.PostItemID]})
	}
	open, err := db.Table("replies").WhereEq("user_id", ownerID).WhereNull("done_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	replyPosts, err := db.Select[postRef](r, `
		select p.id, p.title
		from posts p
		where p.user_id = ? and exists (select 1 from replies rp where rp.post_id = p.id and rp.user_id = ?)
		order by coalesce(p.published_at, p.updated_at) desc
		limit 50`, ownerID, ownerID)
	if err != nil || replyPosts == nil {
		replyPosts = []postRef{}
	}
	last := (total + perPage - 1) / perPage
	return web.JSON(map[string]any{
		"data":  out,
		"open":  open,
		"meta":  map[string]any{"page": f.Page, "per_page": perPage, "total": total, "last_page": max(last, 1)},
		"posts": replyPosts,
	})
}

func Refresh(r *web.Request) *web.Response {
	added, err := posts.SyncReplies(r, 14)
	if errors.Is(err, threads.ErrNotConnected) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
	}
	if err != nil && added == 0 {
		return web.JSON(map[string]string{"message": "Balasan gagal diambil: " + err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(map[string]any{"added": added})
}

type AnswerForm struct {
	Text string `json:"text"`
}

func Answer(r *web.Request) *web.Response {
	reply, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[AnswerForm]()
	if err != nil {
		return web.Fail(err)
	}
	text := strings.TrimSpace(form.Text)
	if text == "" {
		return web.Invalid("text", "Tulis balasannya dulu.")
	}
	if utf8.RuneCountInString(text) > models.MaxItemText {
		return web.Invalid("text", "Maksimal 500 karakter.")
	}
	if reply.AnsweredAt != nil {
		return web.JSON(map[string]string{"message": "Balasan ini sudah dijawab."}).WithStatus(http.StatusConflict)
	}
	if err := posts.Answer(r, &reply, text); err != nil {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(map[string]any{"reply": reply})
}

type DoneForm struct {
	Done bool `json:"done"`
}

func Done(r *web.Request) *web.Response {
	reply, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[DoneForm]()
	if err != nil {
		return web.Fail(err)
	}
	var at any
	if form.Done {
		at = time.Now().UTC()
	}
	if err := model.Update(r, &reply, db.Values{"done_at": at}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"reply": reply})
}

type BulkDoneForm struct {
	IDs    []int64 `json:"ids"`
	PostID int64   `json:"post_id"`
}

func BulkDone(r *web.Request) *web.Response {
	form, err := r.Bind[BulkDoneForm]()
	if err != nil {
		return web.Fail(err)
	}
	q := db.Table("replies").WhereEq("user_id", models.OwnerID(r)).WhereNull("done_at")
	if len(form.IDs) > 0 {
		q = q.WhereIn("id", form.IDs)
	} else if form.PostID > 0 {
		q = q.WhereEq("post_id", form.PostID)
	}
	n, err := q.Update(r, db.Values{"done_at": time.Now().UTC()})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"marked": n})
}

func find(r *web.Request) (models.Reply, error) {
	return model.Query[models.Reply]().WhereEq("user_id", models.OwnerID(r)).Find(r, r.PathValue("reply"))
}
