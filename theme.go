package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"math"
	"time"
)

//go:embed cat.png
var cat []byte
var logo, _ = ui.DecodeBitmapScaled(cat, 256)
var schemes = []string{"薄荷海岸", "靛蓝夜空", "落日橘", "蔷薇粉", "松林绿", "紫藤"}
var shades = []string{"#079783", "#5068ed", "#e56722", "#d7477a", "#26864d", "#8856db"}
var speeds = []string{"标准", "舒缓", "快速", "关闭"}

func speed() float64 { return []float64{1, .58, 1.75, 0}[cfg.Speed] }

var motionRevision = ui.NewSignal(0)

func motion() s.Attr {
	return s.Dynamic(func() s.Attr {
		motionRevision.Get()
		if speed() == 0 {
			return s.Of()
		}
		return s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(float64(230*time.Millisecond) / speed())}, Opacity: true, Pose: true}), s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(-4)))
	})
}

func contrast(c s.Color) float64 {
	f := func(n uint8) float64 {
		x := float64(n) / 255
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return f(c.R)*.2126 + f(c.G)*.7152 + f(c.B)*.0722
}
func (a *app) recolor() {
	a.ctx.SetAnimationsEnabled(cfg.Speed != 3)
	color := s.Hex(shades[cfg.Scheme])
	if cfg.Auto && a.tint.IsSet() {
		color = a.tint
	}
	th := ui.LightTheme()
	base := s.Hex("#f1f4f8")
	face := s.Hex("#ffffff")
	hint := s.Hex("#f9fafc")
	fg := s.Hex("#182333")
	if cfg.Dark {
		th = ui.DarkTheme()
		base = s.Hex("#10131a")
		face = s.Hex("#1b212c")
		hint = s.Hex("#252b35")
		fg = s.Hex("#f2f6fc")
	}
	ac := color
	for i := 0; i < 16; i++ {
		lum := contrast(ac)
		if cfg.Dark && lum > .40 || !cfg.Dark && lum < .135 {
			break
		}
		ac = ac.Mix(fg, .12)
	}
	th = th.WithAccent(ac)
	if contrast(ac) > .18 {
		th.AccentText = s.Hex("#10141b")
	} else {
		th.AccentText = s.Hex("#ffffff")
	}
	th.Background = base.Mix(color, .095)
	th.Surface = hint.Mix(color, .065)
	th.SurfaceHover = face.Mix(color, .18)
	th.SurfacePressed = face.Mix(color, .29)
	th.Border = face.Mix(fg, .18)
	th.Text = fg
	th.TextMuted = face.Mix(fg, .73)
	th.Focus = ac
	th.InverseText = face.Mix(color, .04)
	th.MenuHighlight = face.Mix(color, .22)
	th.MenuHighlightText = fg
	a.ctx.SetTheme(th)
}
func (a *app) themePanel() {
	a.pop(func() {
		a.title("主题")
		ui.Text("配色方案").Style(muted)
		sel := ui.NewSignal(cfg.Scheme)
		ui.Row().Style(row).Children(func() {
			for i, n := range schemes {
				ui.Column().Style(s.Gap(6), s.Grow(1), s.Width(0)).Children(func() {
					ui.Box().Style(s.Height(40), s.Width(s.Fill), s.Radius(9), s.Background(s.Hex(shades[i]))).OnClick(func() { sel.Set(i); cfg.Scheme = i; a.recolor(); persist() })
					ui.Button(func() string {
						if sel.Get() == i {
							return "✓ " + n
						}
						return n
					}).Style(s.Width(s.Fill)).OnClick(func() { sel.Set(i); cfg.Scheme = i; a.recolor(); persist() })
				})
			}
		})
		auto := ui.NewSignal(cfg.Auto)
		ui.Checkbox(auto, "从封面动态取色    ·    同步背景、面板、控件、选中行和强调色").OnChange(func() { cfg.Auto = auto.Peek(); a.recolor(); persist() })
		ui.Text("取消选择、无封面或封面不同时，保留最近一次取色。").Style(muted)
		ui.Row().Style(row).Children(func() {
			ui.Text("动画速度")
			v := ui.NewSignal(speeds[cfg.Speed])
			ui.Select(v, speeds).Style(s.Width(128)).OnChange(func() {
				for i, n := range speeds {
					if v.Peek() == n {
						cfg.Speed = i
					}
				}
				a.ctx.SetAnimationsEnabled(cfg.Speed != 3)
				motionRevision.Set(motionRevision.Peek() + 1)
				persist()
			})
			ui.Dynamic(func() { v.Get(); wave(false) })
			space()
			ui.Button("恢复默认分栏").OnClick(func() { a.pane.Set(285) })
			ui.Button(func() string {
				if a.dark.Get() {
					return "切换浅色"
				}
				return "切换深色"
			}).OnClick(a.toggle)
		})
	})
}

type artRef struct{ path, pic, stamp string }

func commonArt(refs []artRef, stop <-chan struct{}) (string, bool) {
	first := ""
	for i, t := range refs {
		select {
		case <-stop:
			return "", false
		default:
		}
		x := t.pic
		if x == "-" {
			x = ""
		} else if x == "" && t.path != "" {
			x = embedded(t.path)
			if x == "" && len(refs) == 1 {
				x = local(t.path)
			}
		}
		if i == 0 {
			first = x
		} else if x != first {
			return "", true
		}
	}
	return first, false
}
func colorOf(im *ui.Bitmap) s.Color {
	type bin struct{ n, r, g, b, score int }
	var bins [512]bin
	im.SampleRGBA(60, func(rr, gg, bb, aa uint8) {
		if aa < 156 {
			return
		}
		r, g, b := int(rr), int(gg), int(bb)
		idx := (r>>5)*64 + (g>>5)*8 + (b >> 5)
		p := &bins[idx]
		p.n++
		p.r += r
		p.g += g
		p.b += b
		p.score += 8 + max(r, g, b) - min(r, g, b)
	})
	best := bin{}
	for _, b := range bins {
		if b.score > best.score {
			best = b
		}
	}
	if best.n == 0 {
		return s.Color{}
	}
	return s.RGB(uint8(best.r/best.n), uint8(best.g/best.n), uint8(best.b/best.n))
}

// Keep only two scaled previews per panel. Never retain the full album art.
type previewEntry struct {
	key   [32]byte
	image *ui.Bitmap
	tint  s.Color
}
type previewCache struct {
	mu      sync.Mutex
	entries [2]previewEntry
}

func (p *previewCache) get(x string) (*ui.Bitmap, s.Color) {
	b, err := base64.StdEncoding.DecodeString(x)
	if err != nil {
		return nil, s.Color{}
	}
	key := sha256.Sum256(b)
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, v := range p.entries {
		if v.image != nil && v.key == key {
			p.entries[i], p.entries[0] = p.entries[0], v
			return v.image, v.tint
		}
	}
	im := bitmapBytes(b)
	if im == nil {
		return nil, s.Color{}
	}
	tint := colorOf(im)
	p.entries[1] = p.entries[0]
	p.entries[0] = previewEntry{key, im, tint}
	return im, tint
}

func (a *app) art() {
	var cache previewCache
	img := ui.NewSignal[*ui.Bitmap](nil)
	mixed := ui.NewSignal(false)
	first := true
	selection := ui.NewMemoFunc(func() []artRef {
		a.rev.Get()
		a.sel.Keys()
		a.rows.Get()
		items := a.picked()
		refs := make([]artRef, len(items))
		for i, t := range items {
			refs[i].pic = t.Pic
			if t.Stamp != "" {
				refs[i].path = t.Path
				refs[i].stamp = t.Stamp
			}
		}
		return refs
	}, slices.Equal[[]artRef])
	ui.Dynamic(func() {
		refs := selection.Get()
		done := make(chan struct{})
		ui.OnCleanup(func() { close(done) })
		go func() {
			// During range selection, skip intermediate requests before opening files.
			if len(refs) > 1 {
				select {
				case <-done:
					return
				case <-time.After(60 * time.Millisecond):
				}
			}
			select {
			case <-done:
				return
			case coverSlots <- struct{}{}:
			}
			defer func() { <-coverSlots }()
			x, m := commonArt(refs, done)
			var bm *ui.Bitmap
			var tint s.Color
			if x != "" {
				bm, tint = cache.get(x)
			}
			select {
			case <-done:
				return
			default:
			}
			a.ctx.Post(func() {
				select {
				case <-done:
					return
				default:
				}
				img.Set(bm)
				mixed.Set(m)
				if tint.IsSet() && a.tint != tint {
					a.tint = tint
					if cfg.Auto {
						a.recolor()
					}
				}
			})
		}()
	})
	ui.Dynamic(func() {
		if b := img.Get(); b != nil {
			im := ui.Image(b).Style(s.Width(s.Fill), s.Height(s.Fill))
			if first && speed() > 0 {
				im.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(float64(230*time.Millisecond) / speed())}, Opacity: true}), s.Enter(s.Opacity(0)))
			}
			first = false
		} else if mixed.Get() {
			ui.Text("多个封面").Style(muted)
		} else {
			ui.Image(logo).Style(s.Width(88), s.Height(88))
		}
	})
}
