package compose

import (
	"context"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Enhancer runs realesrgan-ncnn-vulkan on the zoomed area only, which keeps it fast even without a GPU.
type Enhancer struct {
	Bin    string
	Models string
}

func (e Enhancer) Available() bool {
	if e.Bin == "" {
		return false
	}
	info, err := os.Stat(e.Bin)
	return err == nil && !info.IsDir()
}

func (e Enhancer) Upscale(ctx context.Context, src image.Image) (image.Image, error) {
	dir, err := os.MkdirTemp("", "utas-enhance-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	in, out := filepath.Join(dir, "in.png"), filepath.Join(dir, "out.png")
	f, err := os.Create(in)
	if err != nil {
		return nil, err
	}
	if err := png.Encode(f, rgba(src)); err != nil {
		f.Close()
		return nil, err
	}
	f.Close()

	models := e.Models
	if models == "" {
		models = filepath.Join(filepath.Dir(e.Bin), "models")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, e.Bin, "-i", in, "-o", out, "-n", "realesrgan-x4plus-anime", "-s", "4", "-m", models)
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	r, err := os.Open(out)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return png.Decode(r)
}
