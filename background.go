package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image"
	"math"
	"time"
)

type corners [4]s.Color
type coverPalette struct {
	s.Color
	regions corners
}

// Group related shades by hue. Area wins over tiny saturated highlights.
// Neutral pixels are kept for monochrome covers and light/dark regions.
type swatch struct{ weight, r, g, b int }
type histogram [16]swatch

func (h *histogram) add(r, g, b int) {
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	idx := (r + g + b) / 192
	weight := 24
	if d >= 18 {
		var hue int
		switch hi {
		case r:
			hue = 60 * (g - b) / d
		case g:
			hue = 120 + 60*(b-r)/d
		default:
			hue = 240 + 60*(r-g)/d
		}
		idx = 4 + (hue+375)%360/30
		weight = 55 + min(d, 145)
	}
	v := &h[idx]
	v.weight += weight
	v.r += r * weight
	v.g += g * weight
	v.b += b * weight
}
func (h *histogram) pick(fallback s.Color) s.Color {
	best := swatch{}
	for _, v := range h {
		if v.weight > best.weight {
			best = v
		}
	}
	if best.weight == 0 {
		return fallback
	}
	return s.RGB(uint8(best.r/best.weight), uint8(best.g/best.weight), uint8(best.b/best.weight))
}
func extractPalette(im *ui.Bitmap) coverPalette {
	var bins [5]histogram
	im.SampleRegions(60, func(i int, r, g, b, a uint8) {
		if a < 156 {
			return
		}
		bins[4].add(int(r), int(g), int(b))
		bins[i].add(int(r), int(g), int(b))
	})
	pal := coverPalette{Color: bins[4].pick(s.Color{})}
	for i := range pal.regions {
		pal.regions[i] = bins[i].pick(pal.Color)
	}
	return pal
}

// Scale the hue into a narrow brightness range without mixing it with gray.
func ground(c s.Color, dark bool) s.Color {
	if !dark {
		return s.Hex("#fafbff").Mix(c, .21)
	}
	peak := float32(max(c.R, c.G, c.B, 1))
	gain := min(float32(.64), 51/peak)
	scale := func(v uint8) uint8 { return uint8(9 + float32(v)*gain) }
	return s.RGB(scale(c.R), scale(c.G), scale(c.B))
}

type backdropLayer struct {
	solid  s.Color
	bitmap *ui.Bitmap
	crop   bool
}

func (l backdropLayer) paint(p *ui.Painter, r ui.Rect, alpha float32) {
	if alpha <= 0 {
		return
	}
	if l.bitmap == nil {
		p.Fill(r, l.solid.Alpha(alpha), 0)
		return
	}
	w, h := l.bitmap.Size()
	src := ui.Rect{W: float32(w), H: float32(h)}
	if l.crop && r.W > 0 && r.H > 0 {
		scale := max(r.W/src.W, r.H/src.H)
		src.X = (src.W - r.W/scale) / 2
		src.Y = (src.H - r.H/scale) / 2
		src.W = r.W / scale
		src.H = r.H / scale
	}
	if alpha >= 1 {
		p.ImageRegion(l.bitmap, src, r)
		return
	}
	p.ImageRegion(l.bitmap, src, r, ui.ImageOptions{Tint: s.RGB(255, 255, 255).Alpha(alpha)})
}

type backgroundFade struct {
	colors                       corners
	previous, current            backdropLayer
	photo                        *ui.Bitmap
	blur, brightness, visibility int
	protect                      bool
	dark                         bool
	start                        time.Time
	duration                     time.Duration
	repaint                      func()
}

func (b *backgroundFade) set(colors corners, photo *ui.Bitmap, now time.Time) {
	if !cfg.CoverBackground {
		photo = nil
	}
	adjust := photo != nil && photo == b.photo && b.dark == cfg.Dark
	if b.colors == colors && photo == b.photo && b.dark == cfg.Dark && b.blur == cfg.Blur && b.brightness == cfg.Brightness && b.visibility == cfg.Visibility && b.protect == cfg.AutoContrast {
		if speed() == 0 {
			b.duration = 0
			b.previous = backdropLayer{}
			if b.repaint != nil {
				b.repaint()
			}
		}
		return
	}
	b.previous = b.current
	b.visibility, b.protect = cfg.Visibility, cfg.AutoContrast
	b.colors, b.photo, b.dark, b.blur, b.brightness = colors, photo, cfg.Dark, cfg.Blur, cfg.Brightness
	switch {
	case photo != nil:
		b.current = backdropLayer{bitmap: wallpaper(photo, cfg.Blur, cfg.Brightness, cfg.Visibility, cfg.Dark, cfg.AutoContrast), crop: true}
	case colors[0] == colors[1] && colors[0] == colors[2] && colors[0] == colors[3]:
		b.current = backdropLayer{solid: colors[0]}
	default:
		b.current = backdropLayer{bitmap: gradientBitmap(colors)}
	}
	b.start = now
	b.duration = 0
	if !adjust && speed() > 0 && (b.previous.bitmap != nil || b.previous.solid.IsSet()) {
		b.duration = time.Duration(float64(410*time.Millisecond) / speed())
	} else {
		b.previous = backdropLayer{}
	}
	if b.repaint != nil {
		b.repaint()
	}
}
func (b *backgroundFade) draw(p *ui.Painter, r ui.Rect) {
	alpha := float32(1)
	if elapsed := p.Now().Sub(b.start); elapsed < b.duration && b.duration > 0 {
		f := max(float32(0), float32(elapsed)/float32(b.duration))
		alpha = f * f * (3 - 2*f)
		if b.previous.bitmap == nil && b.current.bitmap == nil {
			p.Fill(r, b.previous.solid.Mix(b.current.solid, alpha), 0)
			p.AnimationFrame()
			return
		}
		b.previous.paint(p, r, 1)
		p.AnimationFrame()
	} else {
		b.previous = backdropLayer{}
	}
	b.current.paint(p, r, alpha)
}

// Interpolate in floating point and dither once before converting to bytes.
// The noise is fixed across frames to avoid shimmer when switching albums.
func gradientBitmap(colors corners) *ui.Bitmap {
	const w, h = 512, 320
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	var rgb [4][3]float32
	for i, c := range colors {
		rgb[i] = [3]float32{float32(c.R), float32(c.G), float32(c.B)}
	}
	seed := uint32(78319)
	for y := range h {
		v := float32(y) / (h - 1)
		var l, r [3]float32
		for k := range 3 {
			l[k] = rgb[0][k] + (rgb[2][k]-rgb[0][k])*v
			r[k] = rgb[1][k] + (rgb[3][k]-rgb[1][k])*v
		}
		for x := range w {
			u := float32(x) / (w - 1)
			seed = 1664525*seed + 1013904223
			noise := float32(seed>>16)/32768 - .5
			i := 4 * (y*w + x)
			for k := range 3 {
				im.Pix[i+k] = uint8(max(0, min(255, l[k]+(r[k]-l[k])*u+noise)))
			}
			im.Pix[i+3] = 255
		}
	}
	return ui.NewBitmap(im)
}

// Work on the existing preview only. Three separable box passes approximate
// a Gaussian blur. Transpose each pass so both axes have contiguous reads.
func wallpaper(b *ui.Bitmap, blur, brightness, visibility int, dark, protect bool) *ui.Bitmap {
	w, h := b.Size()
	grid := max(w, h)
	// Blur suppresses subpixel detail. Halve large sources before the six passes.
	if blur >= 15 && grid > 320 {
		grid /= 2
		w, h = (w-1)/max(1, w/grid)+1, (h-1)/max(1, h/grid)+1
	}
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	i := 0
	b.SampleRegions(grid, func(_ int, r, g, bl, a uint8) {
		im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = r, g, bl, 255
		i += 4
	})
	if blur > 0 {
		radius := max(1, (min(w, h)*blur+1000)/2000)
		tmp := make([]byte, len(im.Pix))
		for range 3 {
			blurRows(im.Pix, tmp, w, h, radius)
			blurRows(tmp, im.Pix, h, w, radius)
		}
	}
	// Brightness moves the midpoint. Visibility controls how far the
	// picture extends on either side of it, even at minimum brightness.
	level := float32(brightness) / 100
	center := float32(153) + 66*level
	span := float32(195)
	if dark {
		center = 20 + 49*level
		span = 151
	}
	span *= float32(visibility) / 100
	var curve [256]float32
	for n := range curve {
		curve[n] = float32(math.Pow(float64(n)/255, 1.25-.52*float64(level)))
	}
	// Sample the preview's tone distribution to compensate for
	// predominantly bright or dark artwork without flattening its detail.
	var sum float64
	for i := 0; i < len(im.Pix); i += 4 {
		sum += float64(.213*curve[im.Pix[i]] + .715*curve[im.Pix[i+1]] + .072*curve[im.Pix[i+2]])
	}
	mean := float32(sum / float64(w*h))
	for n := range curve {
		curve[n] = center + (curve[n]-mean)*span
	}
	seed := uint32(78319)
	for i := 0; i < len(im.Pix); i += 4 {
		seed = 1664525*seed + 1013904223
		noise := float32(seed>>16) / 65536
		r, g, b := curve[im.Pix[i]], curve[im.Pix[i+1]], curve[im.Pix[i+2]]
		if protect {
			// Compress only the end of the range that competes with text.
			lum := .213*r + .715*g + .072*b
			if !dark && lum < 166 {
				d := 166 - lum
				lift := d * d / (d + 28)
				r += lift
				g += lift
				b += lift
			} else if dark && lum > 79 {
				d := lum - 79
				drop := d * d / (d + 19)
				r -= drop
				g -= drop
				b -= drop
			}
		}
		byteValue := func(n float32) uint8 { return uint8(max(0, min(255, n+noise))) }
		im.Pix[i], im.Pix[i+1], im.Pix[i+2] = byteValue(r), byteValue(g), byteValue(b)
	}
	return ui.NewBitmap(im)
}
func blurRows(src, dst []byte, w, h, r int) {
	size := 2*r + 1
	for y := range h {
		row := src[y*w*4 : (y+1)*w*4]
		var sum [3]int
		for x := -r; x <= r; x++ {
			for k := range 3 {
				sum[k] += int(row[4*max(0, min(x, w-1))+k])
			}
		}
		for x := range w {
			i := 4 * (x*h + y)
			lo, hi := 4*max(0, x-r), 4*min(w-1, x+r+1)
			for k := range 3 {
				dst[i+k] = uint8((sum[k] + r) / size)
				sum[k] += int(row[hi+k]) - int(row[lo+k])
			}
			dst[i+3] = 255
		}
	}
}
