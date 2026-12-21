package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path"
	"time"

	_ "golang.org/x/image/webp"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const MaxSize = 8 << 20

var (
	ErrTooLarge    = errors.New("Ukuran gambar maksimal 8 MB.")
	ErrUnsupported = errors.New("Gambar harus JPG, PNG, atau WebP.")
	ErrEmpty       = errors.New("File kosong.")
)

var extensions = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

// Save stores image bytes and records them. Only the sniffed type counts, never the file name.
func Save(ctx context.Context, data []byte, kind string) (models.Media, error) {
	if len(data) == 0 {
		return models.Media{}, ErrEmpty
	}
	if len(data) > MaxSize {
		return models.Media{}, ErrTooLarge
	}
	mime := http.DetectContentType(data)
	ext, ok := extensions[mime]
	if !ok {
		return models.Media{}, ErrUnsupported
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return models.Media{}, ErrUnsupported
	}

	name := randomName() + ext
	now := time.Now().UTC()
	stored := path.Join("media", now.Format("2006"), now.Format("01"), name)
	if err := storage.Put(ctx, stored, data); err != nil {
		return models.Media{}, err
	}
	m := models.Media{UserID: models.OwnerID(ctx), Name: name, Path: stored, Kind: kind, Mime: mime, Width: cfg.Width, Height: cfg.Height, Size: int64(len(data))}
	return m, model.Create(ctx, &m)
}

func SaveUpload(ctx context.Context, upload *web.Upload) (models.Media, error) {
	if upload == nil {
		return models.Media{}, ErrEmpty
	}
	if upload.Size > MaxSize {
		return models.Media{}, ErrTooLarge
	}
	file, err := upload.Open()
	if err != nil {
		return models.Media{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxSize+1))
	if err != nil {
		return models.Media{}, err
	}
	return Save(ctx, data, "upload")
}

func Read(ctx context.Context, m models.Media) ([]byte, error) {
	return storage.Get(ctx, m.Path)
}

func Delete(ctx context.Context, m models.Media) error {
	if err := storage.Delete(ctx, m.Path); err != nil {
		return err
	}
	return model.Delete(ctx, &m)
}

// URL is the public address Threads downloads the image from, so it must use APP_URL.
func URL(ctx context.Context, m models.Media) string {
	return services.From(ctx).AppURL + "/media/" + m.Name
}

type View struct {
	ID     int64  `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Kind   string `json:"kind"`
}

func Present(ctx context.Context, m models.Media) View {
	return View{ID: m.ID, URL: "/media/" + m.Name, Width: m.Width, Height: m.Height, Kind: m.Kind}
}

func randomName() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
