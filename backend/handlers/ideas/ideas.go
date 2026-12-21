package ideas

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Q       string `json:"q"`
	Status  string `json:"status"`
	Angle   string `json:"angle"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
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
		perPage = 30
	} else if perPage > 100 {
		perPage = 100
	}
	ownerID := models.OwnerID(r)
	q := model.Query[models.Idea]().WhereEq("user_id", ownerID)
	switch f.Status {
	case "open":
		q = q.WhereNull("used_at")
	case "used":
		q = q.WhereNotNull("used_at")
	}
	if angle := strings.TrimSpace(f.Angle); angle != "" {
		q = q.WhereEq("angle", angle)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		q = q.WhereRaw("(lower(text) like ? or lower(angle) like ?)", like, like)
	}
	total, err := q.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := q.OrderByRaw("used_at is not null").OrderByDesc("id").Limit(perPage).Offset((f.Page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []models.Idea{}
	}
	openCount, err := db.Table("ideas").WhereEq("user_id", ownerID).WhereNull("used_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	usedCount, err := db.Table("ideas").WhereEq("user_id", ownerID).WhereNotNull("used_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	angles, err := db.Select[string](r, "select distinct angle from ideas where user_id = ? and angle != '' order by angle asc", ownerID)
	if err != nil {
		angles = []string{}
	}
	if angles == nil {
		angles = []string{}
	}
	last := (total + perPage - 1) / perPage
	return web.JSON(map[string]any{
		"data":   rows,
		"meta":   map[string]any{"page": f.Page, "per_page": perPage, "total": total, "last_page": max(last, 1)},
		"counts": map[string]int{"open": openCount, "used": usedCount},
		"angles": angles,
	})
}

type Form struct {
	Items []struct {
		Text  string `json:"text"`
		Angle string `json:"angle"`
	} `json:"items"`
}

// Store saves one or more ideas at once, so a whole AI brainstorm can be kept in one tap.
func Store(r *web.Request) *web.Response {
	form, err := r.Bind[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 || len(form.Items) > 30 {
		return web.Invalid("items", "Pilih 1 sampai 30 ide.")
	}
	saved := make([]models.Idea, 0, len(form.Items))
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, it := range form.Items {
			text := strings.TrimSpace(it.Text)
			if text == "" || utf8.RuneCountInString(text) > 1000 {
				continue
			}
			idea := models.Idea{UserID: models.OwnerID(r), Text: text, Angle: strings.TrimSpace(it.Angle)}
			if err := model.Create(ctx, &idea); err != nil {
				return err
			}
			saved = append(saved, idea)
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if len(saved) == 0 {
		return web.Invalid("items", "Idenya masih kosong.")
	}
	return web.Created(map[string]any{"data": saved})
}

type UpdateForm struct {
	Text  *string `json:"text"`
	Angle *string `json:"angle"`
	Used  *bool   `json:"used"`
}

func Update(r *web.Request) *web.Response {
	idea, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{}
	if form.Text != nil && strings.TrimSpace(*form.Text) != "" {
		values["text"] = strings.TrimSpace(*form.Text)
	}
	if form.Angle != nil {
		values["angle"] = strings.TrimSpace(*form.Angle)
	}
	if form.Used != nil {
		if *form.Used {
			values["used_at"] = time.Now().UTC()
		} else {
			values["used_at"] = nil
		}
	}
	if len(values) > 0 {
		if err := model.Update(r, &idea, values); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"idea": idea})
}

type BulkForm struct {
	IDs    []int64 `json:"ids"`
	Action string  `json:"action"`
}

func Bulk(r *web.Request) *web.Response {
	in, err := r.Bind[BulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(in.IDs) == 0 || len(in.IDs) > 100 {
		return web.Invalid("ids", "Pilih 1 sampai 100 ide.")
	}
	ownerID := models.OwnerID(r)
	q := model.Query[models.Idea]().WhereEq("user_id", ownerID).WhereIn("id", in.IDs)
	var affected int64
	switch in.Action {
	case "delete":
		affected, err = q.Delete(r)
	case "mark_used":
		affected, err = q.Update(r, db.Values{"used_at": time.Now().UTC()})
	case "mark_open":
		affected, err = q.Update(r, db.Values{"used_at": nil})
	default:
		return web.Invalid("action", "Aksi tidak dikenal.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"affected": affected})
}

func Destroy(r *web.Request) *web.Response {
	idea, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &idea); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func find(r *web.Request) (models.Idea, error) {
	return model.Query[models.Idea]().WhereEq("user_id", models.OwnerID(r)).Find(r, r.PathValue("idea"))
}
