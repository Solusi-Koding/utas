package postexports

import (
	"archive/zip"
	"bytes"
	"fmt"
	"html"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/media"
	"app/models"
	"app/posts"
)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

type file struct {
	name string
	data []byte
}

// Show packs a post into a zip for review outside the app: the script as Markdown and HTML, plus every image.
func Show(r *web.Request) *web.Response {
	p, err := posts.Find(r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := s.Location()

	var ids []int64
	for _, it := range p.Items {
		ids = append(ids, it.MediaIDs.V...)
	}
	byID := map[int64]models.Media{}
	if len(ids) > 0 {
		rows, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(r)).WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, m := range rows {
			byID[m.ID] = m
		}
	}

	var md, page strings.Builder
	var images []file
	title := strings.TrimSpace(p.Title)
	if title == "" {
		title = "Utas tanpa judul"
	}
	fmt.Fprintf(&md, "# %s\n\n", title)
	meta := []string{"Status: " + statusLabel(p.Status), fmt.Sprintf("%d item", len(p.Items))}
	if p.TopicTag != nil && *p.TopicTag != "" {
		meta = append(meta, "Topik: "+*p.TopicTag)
	}
	if p.ScheduledAt != nil && p.Status == models.StatusScheduled {
		meta = append(meta, "Jadwal: "+p.ScheduledAt.In(loc).Format("02/01/2006 15:04"))
	}
	meta = append(meta, "Diekspor: "+time.Now().In(loc).Format("02/01/2006 15:04"))
	fmt.Fprintf(&md, "%s\n", strings.Join(meta, " · "))

	fmt.Fprintf(&page, `<!DOCTYPE html><html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title><style>
body{font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:#f6f6f4;color:#18181b;margin:0;padding:32px 16px}
main{max-width:620px;margin:0 auto}h1{font-size:22px;margin:0 0 4px}.meta{color:#71717a;font-size:13px;margin-bottom:24px}
article{background:#fff;border:1px solid #e4e4e7;border-radius:14px;padding:16px 18px;margin-bottom:12px}
.n{font-size:12px;font-weight:600;color:#71717a;margin-bottom:6px;display:flex;justify-content:space-between}
p{white-space:pre-line;line-height:1.55;margin:0;font-size:15px}img{display:block;max-width:100%%;border-radius:10px;margin-top:12px;border:1px solid #e4e4e7}
</style></head><body><main><h1>%s</h1><div class="meta">%s</div>`, html.EscapeString(title), html.EscapeString(title), html.EscapeString(strings.Join(meta, " · ")))

	for i, it := range p.Items {
		n := i + 1
		count := utf8.RuneCountInString(it.Text)
		fmt.Fprintf(&md, "\n## %d/%d\n\n%s\n\n_%d/500 karakter_\n", n, len(p.Items), strings.TrimSpace(it.Text), count)
		fmt.Fprintf(&page, `<article><div class="n"><span>%d/%d</span><span>%d/500</span></div><p>%s</p>`, n, len(p.Items), count, html.EscapeString(strings.TrimSpace(it.Text)))
		for j, id := range it.MediaIDs.V {
			m, ok := byID[id]
			if !ok {
				continue
			}
			data, err := media.Read(r, m)
			if err != nil {
				continue
			}
			name := fmt.Sprintf("gambar/%02d-%d%s", n, j+1, path.Ext(m.Name))
			images = append(images, file{name, data})
			fmt.Fprintf(&md, "\n![Gambar %d.%d](%s)\n", n, j+1, name)
			fmt.Fprintf(&page, `<img src="%s" alt="Gambar %d.%d">`, name, n, j+1)
		}
		page.WriteString("</article>")
	}
	page.WriteString("</main></body></html>")

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	all := append([]file{{"naskah.md", []byte(md.String())}, {"naskah.html", []byte(page.String())}}, images...)
	for _, f := range all {
		w, err := zw.Create(f.name)
		if err != nil {
			return web.Fail(err)
		}
		if _, err := w.Write(f.data); err != nil {
			return web.Fail(err)
		}
	}
	if err := zw.Close(); err != nil {
		return web.Fail(err)
	}
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(slug) > 50 {
		slug = strings.Trim(slug[:50], "-")
	}
	if slug == "" {
		slug = fmt.Sprintf("utas-%d", p.ID)
	}
	return web.Text(buf.String()).
		WithStatus(http.StatusOK).
		WithHeader("Content-Type", "application/zip").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, slug)).
		WithHeader("Cache-Control", "no-store")
}

func statusLabel(s string) string {
	switch s {
	case models.StatusScheduled:
		return "Terjadwal"
	case models.StatusPublished:
		return "Terbit"
	}
	return "Draf"
}
