package main

import (
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestTrackSelection(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Dark = true
	cfg.Auto = true
	cfg.Pane = 285
	w := ui.NewTester(view, 1440, 820)
	defer w.Close()
	a := current
	var tracks []*song
	for i := range 28 {
		name := fmt.Sprintf("曲目 %02d", i+1)
		v := fields{name, "云端电台", "城市漫游"}
		tracks = append(tracks, &song{Path: fmt.Sprintf("%02d. %s.flac", i+1, name), Format: "FLAC", Sec: 180 + i, Values: v, Original: v})
	}
	a.all.Set(tracks)
	a.tint = s.Hex("#39bdb6")
	a.recolor()
	w.Frame()
	r, ok := w.Find("01. 曲目 01.flac")
	if !ok {
		t.Fatal("first row")
	}
	w.ClickAt(r.Center())
	w.Advance(time.Second)
	x, y := int(r.X)-8, int(r.Center().Y)
	check := func() {
		w.Advance(time.Second)
		im := w.Image()
		rgb := func(x, y int) s.Color {
			r, g, b, _ := im.At(x, y).RGBA()
			return s.RGB(uint8(r>>8), uint8(g>>8), uint8(b>>8))
		}
		bar, bg := rgb(x, y), rgb(x+4, y-14)
		t.Log(x, y, bar, bg)
		if bar != a.ctx.Theme().Accent {
			t.Error("missing marker", bar, a.ctx.Theme().Accent)
		}
		if bg == bar || bg == a.ctx.Theme().InverseText || cfg.Dark && contrast(bg) > .18 {
			t.Error("selection fill", bg)
		}
	}
	shot(w, "tracks-single")
	base := w.Image().RGBAAt(x+4, y-14)
	divider := w.Image().RGBAAt(305, 400)
	if divider == w.Image().RGBAAt(306, 400) {
		t.Fatal("missing split line")
	}
	saved := cfg.ControlOpacity
	for _, opacity := range []int{0, 100, saved} {
		cfg.ControlOpacity = opacity
		a.recolor()
		w.Advance(time.Second)
		if got := w.Image().RGBAAt(305, 400); got != divider {
			t.Fatal("split opacity", got, divider)
		}
		if got := w.Image().RGBAAt(x+4, y-14); got != base {
			t.Fatal("row fill changed", base, got)
		}
		if abs := int(a.ctx.Theme().Surface.A) - opacity*255/100; abs < -1 || abs > 1 {
			t.Fatal("surface opacity", opacity)
		}
		if opacity == 0 {
			shot(w, "transparent161")
		} else if opacity == 100 {
			shot(w, "opaque161")
		}
	}
	active := w.Image()
	w.SetWindowActive(false)
	w.Advance(time.Second)
	inactive := w.Image()
	for y := 5; y < 150; y++ {
		for x := 5; x < 1400; x++ {
			if active.RGBAAt(x, y) != inactive.RGBAAt(x, y) {
				t.Fatalf("inactive color at %d,%d", x, y)
			}
		}
	}
	w.SetWindowActive(true)
	check()
	w.Click("全选")
	if a.sel.Len() != 28 {
		t.Fatal("select all")
	}
	w.Frame()
	shot(w, "tracks-all")
	check()
	w.Scroll(r.Center(), 480, 0)
	w.Advance(time.Second)
	if after, ok := w.Find("01. 曲目 01.flac"); ok && after.X == r.X {
		t.Fatal("no horizontal scroll")
	}
	shot(w, "tracks-scroll")
	check()
	a.tint = s.Hex("#ededed")
	a.recolor()
	check()
	if w.Image().RGBAAt(305, 400) == divider {
		t.Fatal("split tint")
	}
	a.toggle()
	shot(w, "tracks-light")
	check()
	w.Drag(ui.Point{X: 305, Y: 400}, ui.Point{X: 355, Y: 400})
	w.MoveTo(ui.Point{X: 500, Y: 400})
	w.Advance(time.Second)
	im := w.Image()
	if im.RGBAAt(355, 400) == im.RGBAAt(356, 400) || im.RGBAAt(305, 400) != im.RGBAAt(306, 400) {
		t.Fatal("split drag", a.pane.Peek())
	}
}

func TestHorizontalBarFade(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Dark = true
	cfg.Pane = 285
	cfg.Speed = 0
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	a.all.Set([]*song{{Path: "01. 海上落日.flac", Values: fields{"海上落日", "沿海电台"}}})
	away := ui.Point{X: 450, Y: 500}
	bar := ui.Point{X: 450, Y: 770}
	w.MoveTo(away)
	shot(w, "barIdle161")
	sample := func() int { return int(w.Image().RGBAAt(int(bar.X), int(bar.Y)).R) }
	idle := sample()
	w.MoveTo(bar)
	w.Advance(motionDuration() / 2)
	mid := sample()
	shot(w, "barHover161")
	full := sample()
	t.Log(idle, mid, full)
	if !(idle < mid && mid < full) {
		t.Fatal("fade in")
	}
	w.MoveTo(away)
	w.Advance(motionDuration() / 2)
	if v := sample(); v <= idle || v >= full {
		t.Fatal("fade out", v)
	}
	w.Advance(time.Second)
	if sample() != idle {
		t.Fatal("hovering list should not show thumb")
	}
	w.MoveTo(bar)
	w.MoveTo(away)
	w.Advance(100 * time.Millisecond)
	if sample() == idle {
		t.Fatal("fast pass")
	}
	w.Advance(time.Second)
	if sample() != idle {
		t.Fatal("pass remained")
	}
	w.Scroll(away, 80, 0)
	w.Advance(300 * time.Millisecond)
	if sample() == idle {
		t.Fatal("side scroll")
	}
	w.Advance(2 * time.Second)
	if sample() != idle {
		t.Fatal("side scroll remained")
	}
	w.MoveTo(bar)
	w.PressButton(bar, 0, 1)
	out := ui.Point{X: 470, Y: 500}
	w.MoveTo(out)
	w.Advance(time.Second)
	if sample() == idle {
		t.Fatal("drag left track")
	}
	w.ReleaseButton(out, 0)
	w.Advance(time.Second)
	if sample() != idle {
		t.Fatal("release")
	}
	for _, mode := range []int{1, 2, 3} {
		cfg.Speed = mode
		a.recolor()
		w.MoveTo(bar)
		w.Advance(150 * time.Millisecond)
		v := sample()
		if mode == 1 && (v <= idle || v >= mid) || mode >= 2 && v != full {
			t.Fatal("speed", mode, v)
		}
		w.MoveTo(away)
		if mode == 3 && sample() != idle {
			t.Fatal("disabled fade")
		}
		w.Advance(time.Second)
	}
}
