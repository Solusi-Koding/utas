package feature

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/model"

	"app/media"
	"app/models"
	"app/services"
)

type fakeOpenAI struct {
	png      []byte
	edits    int
	gens     int
	lastBody string
}

func (f *fakeOpenAI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/images/generations":
		f.gens++
		body, _ := io.ReadAll(r.Body)
		f.lastBody = string(body)
		json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(f.png)}}})
	case "/images/edits":
		f.edits++
		if err := r.ParseMultipartForm(8 << 20); err != nil || len(r.MultipartForm.File["image[]"]) == 0 {
			w.WriteHeader(400)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(f.png)}}})
	case "/chat/completions":
		body, _ := io.ReadAll(r.Body)
		f.lastBody = string(body)
		content, _ := json.Marshal(map[string]string{"html": `<div style="width:1080px;height:1080px" onclick="x()"><script>alert(1)</script><b>4,3 W</b></div>`})
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{"content": string(content)}}}})
	default:
		w.WriteHeader(404)
	}
}

func TestAIPicturesAreGeneratedOrBuiltFromOwnPhotos(t *testing.T) {
	client, u := setup(t)
	fake := &fakeOpenAI{png: pngBytes(t)}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	svc := services.From(client.Context())
	old := svc.OpenAIBaseURL
	svc.OpenAIBaseURL = server.URL
	t.Cleanup(func() { svc.OpenAIBaseURL = old })
	s := models.Setting{UserID: u.ID, Timezone: "Asia/Jakarta", OpenAIKey: new(crypt.NewEncrypted("sk-test"))}
	if err := model.Create(client.Context(), &s); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&u)

	as.PostJSON("/api/ai/picture", map[string]any{"mode": "edit"}).AssertStatus(422)
	as.PostJSON("/api/ai/picture", map[string]any{"text": "mac mini di meja", "size": "portrait"}).AssertCreated().AssertJSONPath("media.kind", "ai")
	if fake.gens != 1 || !strings.Contains(fake.lastBody, "1024x1536") {
		t.Fatalf("expected one portrait generation, got %d: %s", fake.gens, fake.lastBody)
	}

	photo, err := media.Save(models.WithOwner(client.Context(), u.ID), pngBytes(t), "upload")
	if err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/api/ai/picture", map[string]any{"mode": "edit", "media_ids": []int64{photo.ID}, "hint": "zoom angka watt"}).AssertCreated()
	if fake.edits != 1 {
		t.Fatalf("expected the photo to go to the edits endpoint, got %d", fake.edits)
	}

	res := as.PostJSON("/api/ai/design", map[string]any{"text": "listrik 4,3 W", "media_ids": []int64{photo.ID}}).AssertOK().AssertJSONPath("width", float64(1080))
	var out struct {
		HTML string `json:"html"`
	}
	json.Unmarshal([]byte(res.Body), &out)
	if strings.Contains(out.HTML, "<script") || strings.Contains(out.HTML, "onclick") || !strings.Contains(out.HTML, "4,3 W") {
		t.Fatalf("design html not sanitized: %s", out.HTML)
	}
	if !strings.Contains(fake.lastBody, "/media/"+photo.Name) {
		t.Fatal("design prompt should name the photo URL")
	}
}

func TestDraftsExportAsZipForReview(t *testing.T) {
	client, u := setup(t)
	as := client.ActingAs(&u)
	photo, err := media.Save(models.WithOwner(client.Context(), u.ID), pngBytes(t), "upload")
	if err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/api/posts", map[string]any{"title": "Freelance dari desa", "topic_tag": "Freelance", "items": []map[string]any{
		{"text": "satu <b>", "media_ids": []int64{photo.ID}}, {"text": "dua"},
	}}).AssertCreated()

	res := as.Get("/api/posts/1/export").AssertOK()
	if ct := res.Header.Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("content type %s", ct)
	}
	if cd := res.Header.Get("Content-Disposition"); !strings.Contains(cd, "freelance-dari-desa.zip") {
		t.Fatalf("unexpected filename: %s", cd)
	}
	zr, err := zip.NewReader(bytes.NewReader([]byte(res.Body)), int64(len(res.Body)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		names[f.Name] = string(b)
	}
	if _, ok := names["gambar/01-1.png"]; !ok {
		t.Fatalf("image missing, got %v", len(names))
	}
	if !strings.Contains(names["naskah.md"], "## 2/2") || !strings.Contains(names["naskah.html"], "satu &lt;b&gt;") {
		t.Fatalf("script files wrong:\n%s", names["naskah.md"])
	}
}
