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
	a.toggle()
	shot(w, "tracks-light")
	check()
}
