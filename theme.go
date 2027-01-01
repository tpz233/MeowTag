package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"fmt"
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

func motionDuration() time.Duration {
	if speed() == 0 {
		return 0
	}
	return time.Duration(float64(230*time.Millisecond) / speed())
}

func motion() s.Attr {
	return s.Dynamic(func() s.Attr {
		motionRevision.Get()
		if speed() == 0 {
			return s.Of()
		}
		return s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionDuration()}, Opacity: true, Pose: true}), s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(-4)))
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
	hint := s.Hex("#ededed")
	fg := s.Hex("#182333")
	if cfg.Dark {
		th = ui.DarkTheme()
		base = s.Hex("#10131a")
		face = s.Hex("#1b212c")
		hint = s.Hex("#303030")
		fg = s.Hex("#f2f6fc")
	}
	if cfg.CoverBackground && a.cover != nil {
		level := float32(cfg.Brightness) / 100
		if cfg.Dark {
			face = s.Hex("#11151e").Mix(face, level)
			hint = s.Hex("#202020").Mix(s.Hex("#444444"), level)
			if cfg.AutoContrast {
				fg = fg.Mix(s.Hex("#ffffff"), level)
			}
		} else {
			face = s.Hex("#babfc7").Mix(face, level)
			hint = s.Hex("#b4b4b4").Mix(s.Hex("#fafafa"), level)
			if cfg.AutoContrast {
				fg = fg.Mix(s.Hex("#050811"), 1-level)
			}
		}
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
	th.InactiveAccent = s.Color{}
	if contrast(ac) > .18 {
		th.AccentText = s.Hex("#10141b")
	} else {
		th.AccentText = s.Hex("#ffffff")
	}
	th.Background = base.Mix(color, .12)
	if cfg.Auto && a.tint.IsSet() {
		th.Background = ground(color, cfg.Dark)
	}
	c := th.Background
	target := corners{c, c, c, c}
	if cfg.Gradient && a.tint.IsSet() {
		for i, v := range a.regions {
			if !v.IsSet() {
				v = a.tint
			}
			target[i] = ground(v, cfg.Dark)
		}
	}
	a.backdrop.set(target, a.cover, a.ctx.Now())
	opacity := float32(cfg.ControlOpacity) / 100
	th.Surface = hint.Alpha(opacity)
	th.SurfaceHover = face.Mix(color, .18).Alpha(opacity)
	th.SurfacePressed = face.Mix(color, .29).Alpha(opacity)
	th.Border = face.Mix(fg, .18)
	th.Text = fg
	th.TextMuted = face.Mix(fg, .73)
	if cfg.AutoContrast && cfg.CoverBackground && a.cover != nil {
		th.TextMuted = face.Mix(fg, .9)
	}
	th.Focus = ac
	th.InverseText = face.Mix(color, .04)
	th.MenuHighlight = face.Mix(color, .22)
	th.MenuHighlightText = fg
	th.FontSize = float32(cfg.FontSize)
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
		gradient := ui.NewSignal(cfg.Gradient)
		photo := ui.NewSignal(cfg.CoverBackground)
		ui.Checkbox(gradient, "渐变底色").OnChange(func() {
			cfg.Gradient = gradient.Peek()
			if cfg.Gradient {
				cfg.CoverBackground = false
				photo.Set(false)
			}
			a.recolor()
			persist()
		})
		ui.Checkbox(photo, "以封面为背景").OnChange(func() {
			cfg.CoverBackground = photo.Peek()
			if cfg.CoverBackground {
				cfg.Gradient = false
				gradient.Set(false)
			}
			a.recolor()
			persist()
		})
		var saveLater func()
		ui.OnCleanup(func() {
			if saveLater != nil {
				saveLater()
				persist()
			}
		})
		slider := func(label string, field *int, lo, hi float64) {
			control := field == &cfg.ControlOpacity
			font := field == &cfg.FontSize
			value := ui.NewSignal(float64(*field))
			ui.Row().Style(row, s.Padding(0, 6)).Children(func() {
				ui.Text(label).Style(s.Width(110))
				if control {
					ui.Text("透明").Style(muted)
				}
				ui.StepSlider(value, lo, hi, 1).Label(label).Disabled(func() bool { return !control && !font && !photo.Get() }).Style(s.Grow(1), s.Width(0))
				if control {
					ui.Text("不透明").Style(muted)
				}
				ui.Text(func() string {
					if font {
						return fmt.Sprintf("%.0f", value.Get())
					}
					return fmt.Sprintf("%.0f%%", value.Get())
				}).Style(s.Width(45))
			})
			ui.Effect(func() {
				v := int(value.Get())
				if *field == v {
					return
				}
				*field = v
				if font {
					fontDIP.Set(float32(v))
				}
				if font || control || field == &cfg.Brightness {
					a.recolor()
				} else {
					a.backdrop.set(a.backdrop.colors, a.cover, a.ctx.Now())
				}
				if saveLater != nil {
					saveLater()
				}
				saveLater = a.ctx.After(250*time.Millisecond, persist)
			})
		}
		ui.Dynamic(func() {
			dark := a.dark.Get()
			mode := "浅色"
			if dark {
				mode = "深色"
			}
			slider(mode+"页面亮度", &cfg.Brightness, 5, 100)
			slider("封面可见度", &cfg.Visibility, 0, 100)
			slider(mode+"模糊度", &cfg.Blur, 0, 100)
		})
		slider("控件透明度", &cfg.ControlOpacity, 0, 100)
		slider("字体大小", &cfg.FontSize, 11, 18)
		protect := ui.NewSignal(cfg.AutoContrast)
		ui.Checkbox(protect, "自动优化文字对比度").Disabled(func() bool { return !photo.Get() }).OnChange(func() { cfg.AutoContrast = protect.Peek(); a.recolor(); persist() })
		ui.Row().Style(row).Children(func() {
			ui.Text("动画速度")
			v := ui.NewSignal(speeds[cfg.Speed])
			ui.Select(v, speeds).Style(s.Width(128)).OnChange(func() {
				for i, n := range speeds {
					if v.Peek() == n {
						cfg.Speed = i
					}
				}
				a.recolor()
				motionRevision.Set(motionRevision.Peek() + 1)
				persist()
			})
			ui.Dynamic(func() { v.Get(); wave(false) })
			space()
			ui.Button(func() string { return fmt.Sprintf("缩放 %.0f%% · 重置", a.ctx.Zoom()*100) }).Label("重置页面缩放").OnClick(func() { a.setPageZoom(100) })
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
func colorOf(im *ui.Bitmap) s.Color { return extractPalette(im).Color }

// Keep only two scaled previews per panel. Never retain the full album art.
type previewEntry struct {
	key   [32]byte
	image *ui.Bitmap
	tint  coverPalette
}
type previewCache struct {
	mu      sync.Mutex
	entries [2]previewEntry
}

func (p *previewCache) get(x string) (*ui.Bitmap, coverPalette) {
	b, err := base64.StdEncoding.DecodeString(x)
	if err != nil {
		return nil, coverPalette{}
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
		return nil, coverPalette{}
	}
	tint := extractPalette(im)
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
			var tint coverPalette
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
				if tint.IsSet() && (a.cover != bm || a.tint != tint.Color || a.regions != tint.regions) {
					a.cover = bm
					a.tint, a.regions = tint.Color, tint.regions
					if cfg.Auto || cfg.Gradient || cfg.CoverBackground {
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
				im.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionDuration()}, Opacity: true}), s.Enter(s.Opacity(0)))
			}
			first = false
		} else if mixed.Get() {
			ui.Text("多个封面").Style(muted)
		} else {
			ui.Image(logo).Style(s.Width(88), s.Height(88))
		}
	})
}

// Preserve emphasis without forcing an opaque fill over the artwork.
func primaryAction[V ui.StringValue](label V) ui.Element {
	return ui.Button(label).Style(s.BorderColor(accent), s.Padding(5, 13), s.FontWeight(s.Semibold))
}
