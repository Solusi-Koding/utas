package compositions

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/compose"
	"app/handlers/settings"
	"app/media"
	"app/models"
)

type Form struct {
	SourceID int64   `json:"source_id"`
	Target   [4]int  `json:"target"`
	Crop     *[4]int `json:"crop"`
	Big      string  `json:"big"`
	Line1    string  `json:"line1"`
	Line2    string  `json:"line2"`
	Label    string  `json:"label"`
	Accent   string  `json:"accent"`
	Theme    string  `json:"theme"`
	Ratio    string  `json:"ratio"`
	Enhance  bool    `json:"enhance"`
}

func render(r *web.Request) ([]byte, *web.Response) {
	form, err := r.Bind[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	src, err := model.Query[models.Media]().WhereEq("user_id", models.OwnerID(r)).Find(r, form.SourceID)
	if err != nil {
		return nil, web.Invalid("source_id", "Screenshot tidak ditemukan.")
	}
	data, err := media.Read(r, src)
	if err != nil {
		return nil, web.Fail(err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, web.Invalid("source_id", "Screenshot tidak bisa dibaca.")
	}
	out, err := compose.Render(r, img, compose.Spec{
		Target: form.Target, Crop: form.Crop, Big: form.Big, Line1: form.Line1, Line2: form.Line2,
		Label: form.Label, Accent: form.Accent, Theme: form.Theme, Ratio: form.Ratio, Enhance: form.Enhance,
	}, settings.Enhancer(r))
	if err == compose.ErrBox {
		return nil, web.Invalid("target", err.Error())
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	return out, nil
}

func Preview(r *web.Request) *web.Response {
	out, res := render(r)
	if res != nil {
		return res
	}
	return web.Text(string(out)).WithHeader("Content-Type", "image/jpeg").WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	out, res := render(r)
	if res != nil {
		return res
	}
	m, err := media.Save(r, out, "composed")
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"media": media.Present(r, m)})
}
