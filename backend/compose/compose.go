package compose

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const size = 1080

var (
	ink   = color.RGBA{244, 244, 240, 255}
	muted = color.RGBA{140, 146, 158, 255}
	base  = color.RGBA{12, 13, 17, 255}
	frame = color.RGBA{52, 56, 66, 255}
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

var (
	fontsOnce sync.Once
	fonts     map[string]*opentype.Font
	fontsErr  error
)

func face(name string, px float64) (font.Face, error) {
	fontsOnce.Do(func() {
		fonts = map[string]*opentype.Font{}
		for _, n := range []string{"Medium", "Bold", "Black"} {
			data, err := fontFiles.ReadFile("fonts/Inter-" + n + ".ttf")
			if err != nil {
				fontsErr = err
				return
			}
			f, err := opentype.Parse(data)
			if err != nil {
				fontsErr = err
				return
			}
			fonts[n] = f
		}
	})
	if fontsErr != nil {
		return nil, fontsErr
	}
	return opentype.NewFace(fonts[name], &opentype.FaceOptions{Size: px, DPI: 72, Hinting: font.HintingNone})
}

type Spec struct {
	Target  [4]int
	Crop    *[4]int
	Big     string
	Line1   string
	Line2   string
	Label   string
	Accent  string
	Theme   string
	Ratio   string
	Enhance bool
}

type palette struct {
	base        color.RGBA
	ink         color.RGBA
	muted       color.RGBA
	frame       color.RGBA
	glowFactor  float64
	shadowAlpha float64
}

func resolvePalette(theme string) palette {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "light":
		return palette{
			base:        color.RGBA{248, 250, 252, 255},
			ink:         color.RGBA{15, 23, 42, 255},
			muted:       color.RGBA{100, 116, 139, 255},
			frame:       color.RGBA{203, 213, 225, 255},
			glowFactor:  0.08,
			shadowAlpha: 0.22,
		}
	case "paper":
		return palette{
			base:        color.RGBA{247, 243, 235, 255},
			ink:         color.RGBA{28, 25, 23, 255},
			muted:       color.RGBA{120, 113, 108, 255},
			frame:       color.RGBA{214, 211, 209, 255},
			glowFactor:  0.07,
			shadowAlpha: 0.2,
		}
	default:
		return palette{
			base:        base,
			ink:         ink,
			muted:       muted,
			frame:       frame,
			glowFactor:  0.19,
			shadowAlpha: 0.72,
		}
	}
}

var ErrBox = errors.New("Kotak penanda atau area zoom tidak valid.")

func ParseAccent(hex string) color.RGBA {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) == 6 {
		if v, err := strconv.ParseUint(hex, 16, 32); err == nil {
			return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
		}
	}
	return color.RGBA{255, 204, 0, 255}
}

func toRect(b [4]int) image.Rectangle { return image.Rect(b[0], b[1], b[2], b[3]) }

// DefaultCrop pads the target so the zoom shows some context around it.
func DefaultCrop(target image.Rectangle, bounds image.Rectangle) image.Rectangle {
	w, h := target.Dx(), target.Dy()
	padX := max(w/2, 24)
	padY := max(h, 16)
	r := image.Rect(target.Min.X-padX, target.Min.Y-padY, target.Max.X+padX, target.Max.Y+padY)
	if r.Dx() < r.Dy()*3/2 {
		extra := (r.Dy()*3/2 - r.Dx()) / 2
		r.Min.X -= extra
		r.Max.X += extra
	}
	return r.Intersect(bounds)
}

func rgba(img image.Image) *image.RGBA {
	if r, ok := img.(*image.RGBA); ok && r.Rect.Min == (image.Point{}) {
		return r
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, img, b.Min, draw.Src)
	return out
}

func resize(src image.Image, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(out, out.Rect, src, src.Bounds(), draw.Src, nil)
	return out
}

// Render draws the 1:1 card: the screenshot on the left with a marker, the zoomed area on the right and the text.
func Render(ctx context.Context, src image.Image, spec Spec, enhancer Enhancer) ([]byte, error) {
	src = rgba(src)
	bounds := src.Bounds()
	target := toRect(spec.Target)
	if target.Empty() || !target.In(bounds) {
		return nil, ErrBox
	}
	crop := DefaultCrop(target, bounds)
	if spec.Crop != nil {
		crop = toRect(*spec.Crop).Intersect(bounds)
	}
	if crop.Dx() < 4 || crop.Dy() < 4 {
		return nil, ErrBox
	}
	accent := ParseAccent(spec.Accent)
	pal := resolvePalette(spec.Theme)
	outW := size
	outH := size
	if strings.TrimSpace(spec.Ratio) == "4:5" {
		outH = 1350
	}

	c := image.NewRGBA(image.Rect(0, 0, outW, outH))
	backgroundWithPalette(c, outW, outH, accent, pal)

	maxW, maxH := 470.0, float64(outH)-100.0
	k := math.Min(maxW/float64(bounds.Dx()), maxH/float64(bounds.Dy()))
	pw, ph := int(float64(bounds.Dx())*k), int(float64(bounds.Dy())*k)
	px, py := 56, (outH-ph)/2
	phone := resize(src, pw, ph)
	phoneRect := rectF{float64(px), float64(py), float64(px + pw), float64(py + ph)}
	shadow(c, phoneRect, 34, 22, 14, pal.shadowAlpha)
	pasteRounded(c, phone, px, py, 34)
	strokeRoundRect(c, phoneRect, 34, 3, pal.frame)

	mark := rectF{
		float64(px) + float64(target.Min.X)*k - 7, float64(py) + float64(target.Min.Y)*k - 7,
		float64(px) + float64(target.Max.X)*k + 7, float64(py) + float64(target.Max.Y)*k + 7,
	}
	strokeRoundRect(c, mark, 10, 4, accent)

	col := px + pw + 56
	cw := outW - col - 56
	zoomSrc := image.Image(src.(*image.RGBA).SubImage(crop))
	if spec.Enhance && enhancer.Available() {
		if up, err := enhancer.Upscale(ctx, zoomSrc); err == nil {
			zoomSrc = up
		}
	}
	z := float64(cw) / float64(crop.Dx())
	maxZoomH := 380.0
	if outH > size {
		maxZoomH = 440.0
	}
	if float64(crop.Dy())*z > maxZoomH {
		z = maxZoomH / float64(crop.Dy())
	}
	zw, zh := int(float64(crop.Dx())*z), int(float64(crop.Dy())*z)
	zoom := resize(zoomSrc, zw, zh)
	inner := rectF{
		float64(target.Min.X-crop.Min.X)*z - 10, float64(target.Min.Y-crop.Min.Y)*z - 10,
		float64(target.Max.X-crop.Min.X)*z + 10, float64(target.Max.Y-crop.Min.Y)*z + 10,
	}
	strokeRoundRect(zoom, inner, 14, 5, accent)

	zy := 150
	if outH > size {
		zy = 220
	}
	zoomRect := rectF{float64(col), float64(zy), float64(col + zw), float64(zy + zh)}
	midY := float64(zy) + float64(zh)/2
	line(c, mark.x1, (mark.y0+mark.y1)/2, float64(col), midY, 3, accent)
	dot(c, float64(col), midY, 7, accent)
	shadow(c, zoomRect, 22, 20, 12, pal.shadowAlpha)
	pasteRounded(c, zoom, col, zy, 22)
	strokeRoundRect(c, zoomRect, 22, 4, accent)

	if err := text(c, "Bold", 22, accent, col, zy-54, "ZOOM"); err != nil {
		return nil, err
	}

	y := zy + zh + 70
	if strings.TrimSpace(spec.Big) != "" {
		px := 130.0
		for px > 60 && width("Black", px, spec.Big) > float64(cw) {
			px -= 6
		}
		if err := text(c, "Black", px, accent, col-4, y, spec.Big); err != nil {
			return nil, err
		}
		y += int(px) + 30
	}
	for _, part := range []struct {
		name  string
		px    float64
		color color.RGBA
		value string
	}{{"Bold", 40, pal.ink, spec.Line1}, {"Medium", 28, pal.muted, spec.Line2}} {
		if strings.TrimSpace(part.value) == "" {
			continue
		}
		for _, ln := range strings.Split(part.value, "\n") {
			if err := text(c, part.name, part.px, part.color, col, y, ln); err != nil {
				return nil, err
			}
			y += int(part.px) + 12
		}
		y += 14
	}
	if spec.Label != "" {
		if err := text(c, "Medium", 22, pal.muted, col, outH-96, spec.Label); err != nil {
			return nil, err
		}
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, c, &jpeg.Options{Quality: 92}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func backgroundWithPalette(c *image.RGBA, w, h int, accent color.RGBA, pal palette) {
	glow := color.RGBA{
		uint8(clampByte(float64(pal.base.R) + (float64(accent.R)-float64(pal.base.R))*pal.glowFactor)),
		uint8(clampByte(float64(pal.base.G) + (float64(accent.G)-float64(pal.base.G))*pal.glowFactor)),
		uint8(clampByte(float64(pal.base.B) + (float64(accent.B)-float64(pal.base.B))*pal.glowFactor)),
		255,
	}
	cx, cy, radius := float64(w)*0.84, float64(h)*0.18, 780.0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := clamp01(1 - math.Hypot(float64(x)-cx, float64(y)-cy)/radius)
			t = t * t
			i := c.PixOffset(x, y)
			c.Pix[i] = uint8(float64(pal.base.R) + (float64(glow.R)-float64(pal.base.R))*t)
			c.Pix[i+1] = uint8(float64(pal.base.G) + (float64(glow.G)-float64(pal.base.G))*t)
			c.Pix[i+2] = uint8(float64(pal.base.B) + (float64(glow.B)-float64(pal.base.B))*t)
			c.Pix[i+3] = 255
		}
	}
}

func clampByte(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func width(name string, px float64, s string) float64 {
	f, err := face(name, px)
	if err != nil {
		return 0
	}
	defer f.Close()
	return float64(font.MeasureString(f, s)) / 64
}

// text draws s with its top edge at y, like PIL's text anchor.
func text(c *image.RGBA, name string, px float64, col color.RGBA, x, y int, s string) error {
	f, err := face(name, px)
	if err != nil {
		return fmt.Errorf("font: %w", err)
	}
	defer f.Close()
	d := font.Drawer{Dst: c, Src: image.NewUniform(col), Face: f}
	d.Dot = fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y) + f.Metrics().Ascent}
	d.DrawString(s)
	return nil
}
