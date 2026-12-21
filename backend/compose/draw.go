package compose

import (
	"image"
	"image/color"
	"math"
)

// sdRoundRect is the signed distance from (px, py) to a rounded rectangle; negative inside.
func sdRoundRect(px, py float64, r rectF, radius float64) float64 {
	cx, cy := (r.x0+r.x1)/2, (r.y0+r.y1)/2
	hx, hy := (r.x1-r.x0)/2-radius, (r.y1-r.y0)/2-radius
	qx, qy := math.Abs(px-cx)-hx, math.Abs(py-cy)-hy
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	return outside + math.Min(math.Max(qx, qy), 0) - radius
}

type rectF struct{ x0, y0, x1, y1 float64 }

func (r rectF) grow(d float64) rectF { return rectF{r.x0 - d, r.y0 - d, r.x1 + d, r.y1 + d} }

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func blend(dst *image.RGBA, x, y int, c color.RGBA, a float64) {
	if a <= 0 || !(image.Point{x, y}.In(dst.Rect)) {
		return
	}
	a = clamp01(a) * float64(c.A) / 255
	i := dst.PixOffset(x, y)
	p := dst.Pix[i : i+4 : i+4]
	p[0] = uint8(float64(p[0])*(1-a) + float64(c.R)*a + 0.5)
	p[1] = uint8(float64(p[1])*(1-a) + float64(c.G)*a + 0.5)
	p[2] = uint8(float64(p[2])*(1-a) + float64(c.B)*a + 0.5)
	p[3] = 255
}

// shape walks the pixels around bounds and blends c with the coverage cover returns.
func shape(dst *image.RGBA, bounds rectF, c color.RGBA, cover func(px, py float64) float64) {
	b := image.Rect(int(math.Floor(bounds.x0)), int(math.Floor(bounds.y0)), int(math.Ceil(bounds.x1))+1, int(math.Ceil(bounds.y1))+1).Intersect(dst.Rect)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			blend(dst, x, y, c, cover(float64(x)+0.5, float64(y)+0.5))
		}
	}
}

func strokeRoundRect(dst *image.RGBA, r rectF, radius, width float64, c color.RGBA) {
	shape(dst, r.grow(width+1), c, func(px, py float64) float64 {
		d := sdRoundRect(px, py, r, radius)
		return clamp01(width/2 + 0.5 - math.Abs(d+width/2))
	})
}

func shadow(dst *image.RGBA, r rectF, radius, blur float64, offsetY float64, alpha float64) {
	r = rectF{r.x0, r.y0 + offsetY, r.x1, r.y1 + offsetY}
	shape(dst, r.grow(blur*2), color.RGBA{0, 0, 0, 255}, func(px, py float64) float64 {
		d := sdRoundRect(px, py, r, radius)
		t := clamp01((d + blur) / (2 * blur))
		return alpha * (1 - t*t*(3-2*t))
	})
}

// pasteRounded draws src at (x, y) clipped to a rounded rectangle.
func pasteRounded(dst *image.RGBA, src *image.RGBA, x, y int, radius float64) {
	sb := src.Bounds()
	r := rectF{float64(x), float64(y), float64(x + sb.Dx()), float64(y + sb.Dy())}
	for py := 0; py < sb.Dy(); py++ {
		for px := 0; px < sb.Dx(); px++ {
			a := clamp01(0.5 - sdRoundRect(float64(x+px)+0.5, float64(y+py)+0.5, r, radius))
			if a <= 0 {
				continue
			}
			i := src.PixOffset(sb.Min.X+px, sb.Min.Y+py)
			blend(dst, x+px, y+py, color.RGBA{src.Pix[i], src.Pix[i+1], src.Pix[i+2], 255}, a)
		}
	}
}

func line(dst *image.RGBA, x0, y0, x1, y1, width float64, c color.RGBA) {
	dx, dy := x1-x0, y1-y0
	length2 := dx*dx + dy*dy
	bounds := rectF{math.Min(x0, x1), math.Min(y0, y1), math.Max(x0, x1), math.Max(y0, y1)}.grow(width + 1)
	shape(dst, bounds, c, func(px, py float64) float64 {
		t := 0.0
		if length2 > 0 {
			t = clamp01(((px-x0)*dx + (py-y0)*dy) / length2)
		}
		d := math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
		return clamp01(width/2 + 0.5 - d)
	})
}

func dot(dst *image.RGBA, cx, cy, radius float64, c color.RGBA) {
	shape(dst, rectF{cx - radius, cy - radius, cx + radius, cy + radius}.grow(1), c, func(px, py float64) float64 {
		return clamp01(radius + 0.5 - math.Hypot(px-cx, py-cy))
	})
}
