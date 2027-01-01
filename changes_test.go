package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestClearListOnly(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	path := wav(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	w := ui.NewTester(view, 1080, 700)
	defer w.Close()
	a := current
	one, two, other := &song{Path: path}, &song{Path: "second.flac"}, &song{Path: "hidden.flac"}
	a.all.Set([]*song{one, two, other})
	a.sel.Replace(one)
	w.Frame()
	if e := w.Click("搜索标题、艺术家、专辑或路径"); e != nil {
		t.Fatal(e)
	}
	w.Key(0, ui.KeyDelete)
	if len(a.all.Peek()) != 3 {
		t.Fatal("search delete")
	}
	w.Click("second.flac")
	w.Frame()
	w.Key(0, ui.KeyDelete)
	w.Frame()
	if len(a.all.Peek()) != 2 || a.all.Peek()[1] != other {
		t.Fatal("delete", w.Texts())
	}
	a.change([]*song{one, other}, func(s *song) { s.Values[1] = "共同修改" })
	a.sel.Replace(one)
	w.Frame()
	w.Click("清除选中音轨")
	w.Advance(time.Second)
	w.Click("取消")
	w.Advance(time.Second)
	if len(a.all.Peek()) != 2 {
		t.Fatal("cancel")
	}
	w.Click("清除选中音轨")
	w.Advance(time.Second)
	w.Click("丢弃草稿并移除")
	w.Advance(time.Second)
	if len(a.all.Peek()) != 1 || a.dirty.Peek() != 1 || len(a.history[0]) != 1 {
		t.Fatal("prune", w.Texts())
	}
	a.undo(false)
	if other.dirty() {
		t.Fatal("remaining undo")
	}
	a.q.Set("no match")
	w.Frame()
	w.Click("清除所有音轨")
	w.Frame()
	if len(a.all.Peek()) != 0 || a.dirty.Peek() != 0 || len(a.future) != 0 {
		t.Fatal("all")
	}
	after, e := os.ReadFile(path)
	end, err := os.Stat(path)
	if e != nil || err != nil || !bytes.Equal(original, after) || !os.SameFile(info, end) || !info.ModTime().Equal(end.ModTime()) {
		t.Fatal("local file changed")
	}
}
func TestGradientWindow(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Auto = true
	cfg.Dark = true
	cfg.Speed = 0
	cfg.Gradient = false
	im := image.NewRGBA(image.Rect(0, 0, 240, 240))
	for y := range 240 {
		for x := range 240 {
			im.SetRGBA(x, y, color.RGBA{uint8(245 - x*4/5), uint8(100 + y/2), uint8(65 + x*3/4), 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, im)
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	v := fields{"夏日来信", "沿海电台", "夏日来信"}
	one := &song{Path: "01 夏日来信.flac", Pic: base64.StdEncoding.EncodeToString(b.Bytes()), Values: v, Original: v}
	a.all.Set([]*song{one})
	a.sel.Replace(one)
	for range 150 {
		w.Frame()
		if a.tint.IsSet() {
			break
		}
		time.Sleep(3 * time.Millisecond)
	}
	if !a.tint.IsSet() {
		t.Fatal("missing tint")
	}
	shot(w, "solid161")
	orig := w.Image().RGBAAt(5, 45)
	if orig != w.Image().RGBAAt(1310, 600) {
		t.Fatal("uneven solid")
	}
	cfg.Gradient = true
	a.recolor()
	w.Frame()
	w.Advance(200 * time.Millisecond)
	mid := w.Image().RGBAAt(5, 45)
	shot(w, "gradient161")
	frame := w.Image()
	if frame.RGBAAt(5, 0) == frame.RGBAAt(1310, 0) {
		t.Fatal("gradient missing at top edge")
	}
	tl, tr := frame.RGBAAt(5, 45), frame.RGBAAt(1310, 45)
	if tl == tr || tl == mid || mid == orig || tl.R <= tr.R || tr.B <= tl.B {
		t.Fatal("transition", orig, mid, tl, tr)
	}
	w.Click("主题")
	shot(w, "gradientPanel161")
}

func TestListMenu(t *testing.T) {
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	a.ctx.SetMenuPresentation(ui.PopoverMenus)
	one, two, other := &song{Path: "01 海风.flac"}, &song{Path: "02 远航.flac"}, &song{Path: "03 落日.flac"}
	a.all.Set([]*song{one, two, other})
	a.sel.Replace(one, two)
	w.Advance(time.Second)
	if err := w.RightClick(two.Path); err != nil {
		t.Fatal(err)
	}
	shot(w, "menu161")
	waitText(t, w, "打开文件夹")
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	w.Advance(time.Second)
	if len(a.all.Peek()) != 1 || a.all.Peek()[0] != other {
		t.Fatal("menu selection", w.Texts())
	}
}

func TestCoverWallpaper(t *testing.T) {
	oldSettings := settings
	settings = filepath.Join(t.TempDir(), "ui.json")
	defer func() { settings = oldSettings }()
	old := cfg
	defer func() { cfg = old }()
	cfg.Auto, cfg.Dark, cfg.Gradient, cfg.CoverBackground = true, true, true, false
	cfg.Blur, cfg.Brightness, cfg.Speed = 32, 32, 0
	cfg.OtherBrightness, cfg.OtherBlur, cfg.ControlOpacity = 12, 19, 30
	im := image.NewRGBA(image.Rect(0, 0, 360, 360))
	for y := range 360 {
		for x := range 360 {
			c := color.RGBA{uint8(46 + y*3/4), uint8(56 + y/6), uint8(158 + y/6), 255}
			if y > 150 {
				c = color.RGBA{240, 105, 106, 255}
			}
			if (x-247)*(x-247)+(y-161)*(y-161) < 72*72 {
				c = color.RGBA{255, 198, 93, 255}
			}
			if y > 220 {
				c = color.RGBA{32, 126, 170, 255}
			}
			if y > 220 && (x-247)*(x-247) < (340-y)*35 && y%7 < 3 {
				c = color.RGBA{255, 160, 108, 255}
			}
			if y > 115+x*2/3 || y > 426-x*2/3 {
				c = color.RGBA{25, 32, 77, 255}
			}
			im.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	v := fields{"海上落日", "沿海电台", "暮色"}
	one := &song{Path: "01 海上落日.flac", Pic: base64.StdEncoding.EncodeToString(buf.Bytes()), Values: v, Original: v}
	a.all.Set([]*song{one})
	a.sel.Replace(one)
	for range 200 {
		w.Frame()
		if a.cover != nil {
			break
		}
		time.Sleep(4 * time.Millisecond)
	}
	if a.cover == nil {
		t.Fatal("missing cover")
	}
	click := func(s string) {
		t.Helper()
		if err := w.Click(s); err != nil {
			t.Fatal(err)
		}
		w.Advance(time.Second)
	}
	click("主题")
	click("以封面为背景")
	if cfg.Gradient || !cfg.CoverBackground || !a.backdrop.current.crop {
		t.Fatal("background mode")
	}
	slide := func(label string, x float32) {
		r, ok := w.Find(label)
		if !ok {
			t.Fatal(label)
		}
		w.ClickAt(ui.Point{X: x, Y: r.Center().Y})
		w.Frame()
	}
	slide("深色页面亮度", 760)
	w.Frame()
	slide("深色模糊度", 675)
	shot(w, "theme161")
	if cfg.Brightness <= 32 || cfg.Blur <= 32 || a.backdrop.blur != cfg.Blur || a.backdrop.brightness != cfg.Brightness {
		t.Fatal(cfg)
	}
	b, radius := cfg.Brightness, cfg.Blur
	slide("封面可见度", 765)
	dv := cfg.Visibility
	click("切换浅色")
	if cfg.Visibility == dv {
		t.Fatal("visibility not independent")
	}
	slide("封面可见度", 685)
	lv := cfg.Visibility
	if cfg.Brightness != 12 || cfg.Blur != 19 || a.backdrop.brightness != 12 || a.backdrop.blur != 19 {
		t.Fatal("light restore", cfg)
	}
	slide("浅色页面亮度", 575)
	slide("浅色模糊度", 835)
	lb, ll := cfg.Brightness, cfg.Blur
	if lb == 12 || ll == 19 {
		t.Fatal("light sliders")
	}
	click("切换深色")
	if cfg.Visibility != dv || cfg.OtherVisibility != lv || cfg.Brightness != b || cfg.Blur != radius || cfg.OtherBrightness != lb || cfg.OtherBlur != ll {
		t.Fatal("dark restore", cfg)
	}
	slide("控件透明度", 430)
	if cfg.ControlOpacity > 5 {
		t.Fatal("opacity slider", cfg.ControlOpacity)
	}
	slide("控件透明度", 582)
	click("关闭")
	shot(w, "coverbg161")
	before := w.Image().RGBAAt(880, 350)
	a.sel.Replace()
	w.Advance(time.Second)
	if w.Image().RGBAAt(880, 350) != before {
		t.Fatal("lost background")
	}
	a.sel.Replace(one)
	a.toggle()
	if cfg.Brightness != lb || cfg.Blur != ll {
		t.Fatal("toolbar restore")
	}
	shot(w, "coverlight161")
	data, err := os.ReadFile(settings)
	var restored prefs
	if err != nil || json.Unmarshal(data, &restored) != nil || restored.Dark || restored.Visibility != lv || restored.OtherVisibility != dv || restored.OtherBrightness != b || restored.OtherBlur != radius || restored.Brightness != lb || restored.Blur != ll || restored.ControlOpacity != cfg.ControlOpacity {
		t.Fatal("persisted settings", restored, err)
	}
	if w.Image().RGBAAt(880, 350).R <= before.R {
		t.Fatal("light mode")
	}
	click("主题")
	slide("浅色页面亮度", 400)
	slide("浅色模糊度", 430)
	click("关闭")
	shot(w, "dim161")
	click("主题")
	click("自动优化文字对比度")
	if cfg.AutoContrast || a.backdrop.protect {
		t.Fatal("contrast")
	}
	click("渐变底色")
	if cfg.CoverBackground || !cfg.Gradient || a.backdrop.current.crop {
		t.Fatal("gradient mode")
	}
}

func TestScaledJPEG(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 1500, 1000))
	for i := 0; i < len(im.Pix); i += 4 {
		im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = 240, 91, 22, 255
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, im, nil); err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(image.Rect(0, 0, 420, 280))
	if !jpegPreview(buf.Bytes(), out.Pix, 420, 280) {
		t.Fatal("scaled decode")
	}
	c := out.RGBAAt(210, 140)
	if c.R < 230 || c.G < 80 || c.G > 100 || c.B > 32 || c.A != 255 {
		t.Fatal(c)
	}
	bm := bitmapBytes(buf.Bytes())
	if w, h := bm.Size(); w != 420 || h != 280 {
		t.Fatal(w, h)
	}
}

func TestCustomCaption(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Dark = true
	w := ui.NewTester(view, 1080, 700)
	defer w.Close()
	shot(w, "caption161")
	im := w.Image()
	for y := 0; y < 52; y++ {
		if im.RGBAAt(320, y) != im.RGBAAt(320, 51) {
			t.Fatalf("title background seam at %d", y)
		}
	}
	if im.RGBAAt(1050, 15) == im.RGBAAt(1055, 15) || im.RGBAAt(1059, 15) == im.RGBAAt(1055, 15) {
		t.Fatal("close diagonals")
	}
	w.MoveTo(ui.Point{X: 1055, Y: 20})
	w.Advance(time.Second)
	shot(w, "captionHover161")
	if c := w.Image().RGBAAt(1045, 20); c.R <= c.G || c.R > 150 {
		t.Fatal("close hover", c)
	}

	p := ui.Point{X: 540, Y: 20}
	if !w.DragRegionAt(p) || w.DragRegionAt(ui.Point{X: 1060, Y: 20}) {
		t.Fatal("caption hit regions")
	}
	w.ClickCount(p, 2)
	if w.TitleBarDoubleClicks() != 1 || w.MaximizeButton().W != captionButtonWidth {
		t.Fatal("caption integration", w.TitleBarDoubleClicks(), w.MaximizeButton())
	}
	before := w.Image().RGBAAt(320, 15)
	current.toggle()
	w.Advance(time.Second)
	if w.Image().RGBAAt(320, 15).R <= before.R {
		t.Fatal("light caption")
	}
	w.Click("主题")
	shot(w, "themeSmall161")
}
func TestToneRange(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 256, 1))
	for i := range 256 {
		v := uint8(i)
		im.SetRGBA(i, 0, color.RGBA{v, v, v, 255})
	}
	src := ui.NewBitmap(im)
	for _, dark := range []bool{true, false} {
		stats := func(brightness, visibility int) (int, int) {
			var sum int
			lo, hi := 255, 0
			wallpaper(src, 0, brightness, visibility, dark, true).SampleRGBA(256, func(r, g, b, a uint8) {
				v := int(r)
				sum += v
				lo = min(lo, v)
				hi = max(hi, v)
			})
			return sum / 256, hi - lo
		}
		low, span := stats(5, 55)
		high, _ := stats(95, 55)
		_, flat := stats(5, 0)
		if low >= high-24 || span < 40 || flat > 1 {
			t.Fatal(dark, low, high, span, flat)
		}
	}
}

func TestPageScale(t *testing.T) {
	old := cfg
	defer func() { cfg = old; fontDIP.Set(float32(old.FontSize)) }()
	cfg.FontSize, cfg.PageZoom = 14, 100
	w := ui.NewTester(view, 1080, 700)
	defer w.Close()
	a := current
	find := func(name string) ui.Rect {
		r, ok := w.Find(name)
		if !ok {
			t.Fatal(name)
		}
		return r
	}
	for _, name := range []string{"替换封面", "移除封面", "歌词与扩展"} {
		if find(name).X < find("一键匹配").X {
			t.Fatal(name)
		}
	}
	before := find("替换封面")
	w.Click("主题")
	w.Advance(time.Second)
	w.ClickAt(ui.Point{X: 858, Y: find("字体大小").Center().Y})
	w.Advance(time.Second)
	if cfg.FontSize != 18 || a.ctx.Theme().FontSize != 18 {
		t.Fatal(cfg.FontSize, a.ctx.Theme().FontSize)
	}
	p := ui.Point{X: 90, Y: 320}
	wheel := func(d float32) { w.Wheel(p, 0, d, false, ui.Ctrl) }
	for range 7 {
		wheel(-99)
	}
	if a.ctx.Zoom() != 1.25 {
		t.Fatal("zoom", a.ctx.Zoom())
	}
	shot(w, "maxTheme161")
	w.Click("关闭")
	shot(w, "maxZoom161")
	if find("替换封面").H <= before.H {
		t.Fatal("button size", before, find("替换封面"))
	}
	for range 12 {
		wheel(99)
	}
	if a.ctx.Zoom() != .75 {
		t.Fatal("zoom out")
	}
	w.Wheel(p, 0, -99, false, 0)
	if a.ctx.Zoom() != .75 {
		t.Fatal("plain wheel")
	}
	w.Key(ui.Ctrl, ui.Key0)
	if a.ctx.Zoom() != 1 || cfg.FontSize != 18 {
		t.Fatal("reset")
	}
	shot(w, "font161")
}

func TestScaleStartup(t *testing.T) {
	old, path := cfg, settings
	defer func() { cfg, settings = old, path; fontDIP.Set(float32(old.FontSize)) }()
	settings = filepath.Join(t.TempDir(), "ui.json")
	cfg.FontSize, cfg.PageZoom = 11, 115
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	w.Advance(time.Second)
	if a.ctx.Zoom() != 1.15 || a.ctx.Theme().FontSize != 11 || a.ctx.Size().Peek().Width > 1150 {
		t.Fatal(a.ctx.Size().Peek(), a.ctx.Zoom())
	}
	w.Click("主题")
	w.Advance(time.Second)
	if err := w.Click("重置页面缩放"); err != nil {
		t.Fatal(err)
	}
	w.Advance(time.Second)
	if a.ctx.Zoom() != 1 || cfg.FontSize != 11 {
		t.Fatal("reset theme")
	}
	w.Click("关闭")
	w.Advance(time.Second)
	list := make([]*song, 60)
	for i := range list {
		list[i] = &song{Path: fmt.Sprintf("song%d.mp3", i)}
	}
	a.all.Set(list)
	w.Advance(time.Second)
	w.Wheel(ui.Point{X: 580, Y: 354}, 0, 99, false, ui.Ctrl)
	w.Advance(time.Second)
	if _, ok := w.Find("song0.mp3"); !ok || a.ctx.Zoom() != .95 {
		t.Fatal("table wheel", a.ctx.Zoom())
	}
	data, err := os.ReadFile(settings)
	var saved prefs
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.PageZoom != 95 || saved.FontSize != 11 {
		t.Fatal("scale persistence", err)
	}
}
