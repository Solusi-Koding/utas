package writer

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/ai"
	"app/media"
	"app/models"
	"app/posts"
)

func client(r *web.Request) (ai.Client, *web.Response) {
	c, err := ai.FromSettings(r)
	if errors.Is(err, ai.ErrNotConfigured) {
		return c, web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusServiceUnavailable)
	}
	if err != nil {
		return c, web.Fail(err)
	}
	return c, nil
}

func upstream(err error) *web.Response {
	return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusBadGateway)
}

func images(ctx context.Context, ids []int64) ([]ai.Image, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > 6 {
		ids = ids[:6]
	}
	rows, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(ctx)).WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ai.Image, 0, len(rows))
	for _, m := range rows {
		data, err := media.Read(ctx, m)
		if err != nil {
			return nil, err
		}
		out = append(out, ai.Image{Mime: m.Mime, Data: data})
	}
	return out, nil
}

type ThreadForm struct {
	Brief       string  `json:"brief"`
	Facts       string  `json:"facts"`
	Count       int     `json:"count"`
	MediaIDs    []int64 `json:"media_ids"`
	UseTopHooks bool    `json:"use_top_hooks"`
}

func topHooksContext(ctx context.Context) string {
	rows, err := db.Select[string](ctx, `
		select pi.text
		from posts p
		join post_items pi on pi.post_id = p.id and pi.position = 0
		left join item_metrics im on im.post_item_id = pi.id
		where p.user_id = ? and p.status = ? and trim(pi.text) != ''
		order by coalesce(im.views, 0) desc, p.published_at desc
		limit 5`, models.OwnerID(ctx), models.StatusPublished)
	if err != nil || len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nReferensi gaya hook utas terbaik pemilik akun (tirulah ritme dan gaya bahasanya, jangan salin topiknya):")
	for i, t := range rows {
		t = strings.TrimSpace(t)
		if len(t) > 220 {
			t = t[:220] + "..."
		}
		b.WriteString("\n" + string(rune('1'+i)) + ". " + strings.ReplaceAll(t, "\n", " "))
	}
	return b.String()
}

func Thread(r *web.Request) *web.Response {
	form, err := r.Bind[ThreadForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(form.Brief) == "" {
		return web.Invalid("brief", "Ceritakan dulu utasnya tentang apa.")
	}
	if form.Count == 0 {
		form.Count = 6
	}
	form.Count = min(max(form.Count, 2), 10)
	c, res := client(r)
	if res != nil {
		return res
	}
	imgs, err := images(r, form.MediaIDs)
	if err != nil {
		return web.Fail(err)
	}
	brief := form.Brief
	if form.UseTopHooks {
		brief += topHooksContext(r)
	}
	out, err := c.Thread(r, brief, form.Facts, form.Count, imgs)
	if err != nil {
		return upstream(err)
	}
	if out.Items == nil {
		out.Items = []ai.ThreadItem{}
	}
	if out.Hooks == nil {
		out.Hooks = []string{}
	}
	return web.JSON(out)
}

type RewriteForm struct {
	Text        string `json:"text"`
	Instruction string `json:"instruction"`
}

func Rewrite(r *web.Request) *web.Response {
	form, err := r.Bind[RewriteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(form.Text) == "" {
		return web.Invalid("text", "Teksnya masih kosong.")
	}
	c, res := client(r)
	if res != nil {
		return res
	}
	text, err := c.Rewrite(r, form.Text, form.Instruction)
	if err != nil {
		return upstream(err)
	}
	return web.JSON(map[string]string{"text": text})
}

type OverlayForm struct {
	Brief   string `json:"brief"`
	MediaID int64  `json:"media_id"`
	Focus   string `json:"focus"`
}

func Overlay(r *web.Request) *web.Response {
	form, err := r.Bind[OverlayForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, res := client(r)
	if res != nil {
		return res
	}
	var ids []int64
	if form.MediaID > 0 {
		ids = []int64{form.MediaID}
	}
	imgs, err := images(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	out, err := c.Overlay(r, form.Brief, form.Focus, imgs)
	if err != nil {
		return upstream(err)
	}
	return web.JSON(out)
}

type IdeasForm struct {
	Topic       string `json:"topic"`
	Facts       string `json:"facts"`
	Count       int    `json:"count"`
	UseTopHooks bool   `json:"use_top_hooks"`
}

func Ideas(r *web.Request) *web.Response {
	form, err := r.Bind[IdeasForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(form.Topic) == "" {
		return web.Invalid("topic", "Tulis dulu topiknya.")
	}
	if form.Count == 0 {
		form.Count = 8
	}
	form.Count = min(max(form.Count, 3), 12)
	c, res := client(r)
	if res != nil {
		return res
	}
	topic := form.Topic
	if form.UseTopHooks {
		topic += topHooksContext(r)
	}
	out, err := c.Ideas(r, topic, form.Facts, form.Count)
	if err != nil {
		return upstream(err)
	}
	if out == nil {
		out = []ai.Idea{}
	}
	return web.JSON(map[string]any{"ideas": out})
}

func SuggestReply(r *web.Request) *web.Response {
	reply, err := model.Query[models.Reply]().WhereEq("user_id", models.OwnerID(r)).Find(r, r.PathValue("reply"))
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Find[models.PostItem](r, reply.PostItemID)
	if err != nil {
		return web.Fail(err)
	}
	c, res := client(r)
	if res != nil {
		return res
	}
	answers, err := c.SuggestReply(r, item.Text, reply.Text, reply.Username)
	if err != nil {
		return upstream(err)
	}
	if answers == nil {
		answers = []string{}
	}
	return web.JSON(map[string]any{"answers": answers})
}

type RemixForm struct {
	PostID int64  `json:"post_id"`
	Angle  string `json:"angle"`
	Count  int    `json:"count"`
}

func Remix(r *web.Request) *web.Response {
	form, err := r.Bind[RemixForm]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := posts.Find(r, form.PostID)
	if err != nil {
		return web.Fail(err)
	}
	c, res := client(r)
	if res != nil {
		return res
	}
	parts := make([]string, 0, len(p.Items))
	for _, it := range p.Items {
		if t := strings.TrimSpace(it.Text); t != "" {
			parts = append(parts, t)
		}
	}
	if len(parts) == 0 {
		return web.Invalid("post_id", "Utas ini tidak punya teks untuk di-remix.")
	}
	count := form.Count
	if count == 0 {
		count = len(parts)
	}
	count = min(max(count, 2), 10)
	out, err := c.Remix(r, strings.Join(parts, "\n---\n"), count, form.Angle)
	if err != nil {
		return upstream(err)
	}
	if len(out.Items) == 0 {
		return upstream(errors.New("AI tidak menghasilkan isi utas."))
	}
	var tag *string
	if t := strings.TrimSpace(out.TopicTag); t != "" {
		tag = &t
	} else if p.TopicTag != nil {
		tag = p.TopicTag
	}
	title := strings.TrimSpace(out.Title)
	if title == "" {
		title = p.Title + " (Remix)"
	}
	draft, err := db.TransactionValue(r, func(ctx context.Context) (models.Post, error) {
		np := models.Post{UserID: models.OwnerID(r), Title: title, Status: models.StatusDraft, Source: "utas", TopicTag: tag}
		if err := model.Create(ctx, &np); err != nil {
			return np, err
		}
		for i, it := range out.Items {
			item := models.PostItem{PostID: np.ID, Position: i, Text: it.Text, MediaIDs: db.NewJSON([]int64{})}
			if err := model.Create(ctx, &item); err != nil {
				return np, err
			}
		}
		return np, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	fresh, err := posts.Find(r, draft.ID)
	if err != nil {
		return web.Fail(err)
	}
	view, err := posts.PresentOne(r, fresh)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"post": view})
}

type PictureForm struct {
	Text        string  `json:"text"`
	Hint        string  `json:"hint"`
	Instruction string  `json:"instruction"`
	Mode        string  `json:"mode"`
	MediaIDs    []int64 `json:"media_ids"`
	Size        string  `json:"size"`
}

// Picture makes an image for one post item: fully generated, or built from the owner's own photos.
func Picture(r *web.Request) *web.Response {
	form, err := r.Bind[PictureForm]()
	if err != nil {
		return web.Fail(err)
	}
	size, ok := ai.Sizes[form.Size]
	if !ok {
		size = ai.Sizes["square"]
	}
	edit := form.Mode == "edit"
	if edit && len(form.MediaIDs) == 0 {
		return web.Invalid("media_ids", "Pilih foto yang mau diolah dulu.")
	}
	if !edit && strings.TrimSpace(form.Text+form.Hint+form.Instruction) == "" {
		return web.Invalid("instruction", "Tulis dulu gambar seperti apa yang diinginkan.")
	}
	c, res := client(r)
	if res != nil {
		return res
	}
	var sources []ai.Image
	if edit {
		if sources, err = images(r, form.MediaIDs); err != nil {
			return web.Fail(err)
		}
		if len(sources) == 0 {
			return web.Invalid("media_ids", "Foto tidak ditemukan.")
		}
	}
	data, err := c.Picture(r, ai.PicturePrompt(form.Text, form.Hint, form.Instruction, edit), size, sources)
	if err != nil {
		return upstream(err)
	}
	m, err := media.Save(r, data, "ai")
	if err != nil {
		return upstream(err)
	}
	return web.JSON(map[string]any{"media": media.Present(r, m)}).WithStatus(http.StatusCreated)
}

type DesignForm struct {
	Text        string  `json:"text"`
	Hint        string  `json:"hint"`
	Instruction string  `json:"instruction"`
	Previous    string  `json:"previous"`
	MediaIDs    []int64 `json:"media_ids"`
	Size        string  `json:"size"`
}

var designSizes = map[string][2]int{"square": {1080, 1080}, "portrait": {1080, 1350}, "landscape": {1200, 675}}

// Design asks the AI for an HTML layout; the browser turns it into the image.
func Design(r *web.Request) *web.Response {
	form, err := r.Bind[DesignForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(form.Text+form.Hint+form.Instruction) == "" && len(form.MediaIDs) == 0 {
		return web.Invalid("instruction", "Tulis dulu desain seperti apa yang diinginkan.")
	}
	if len(form.Previous) > 60000 {
		return web.Invalid("previous", "HTML terlalu panjang.")
	}
	size, ok := designSizes[form.Size]
	if !ok {
		size = designSizes["square"]
	}
	c, res := client(r)
	if res != nil {
		return res
	}
	in := ai.DesignInput{Text: form.Text, Hint: form.Hint, Instruction: form.Instruction, Previous: form.Previous, Width: size[0], Height: size[1]}
	if len(form.MediaIDs) > 0 {
		ids := form.MediaIDs
		if len(ids) > 4 {
			ids = ids[:4]
		}
		rows, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(r)).WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, m := range rows {
			data, err := media.Read(r, m)
			if err != nil {
				return web.Fail(err)
			}
			in.Photos = append(in.Photos, ai.Image{Mime: m.Mime, Data: data})
			in.PhotoURLs = append(in.PhotoURLs, "/media/"+m.Name)
		}
	}
	html, err := c.Design(r, in)
	if err != nil {
		return upstream(err)
	}
	return web.JSON(map[string]any{"html": html, "width": size[0], "height": size[1]})
}
