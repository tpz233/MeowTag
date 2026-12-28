package main

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	n := m.Run()

	os.Exit(n)
}
func wav(t *testing.T) string {
	p := filepath.Join(t.TempDir(), "测试.wav")
	b := append([]byte("RIFF\x24\x40\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x00\x20\x00\x00\x00\x40\x00\x00\x02\x00\x10\x00data\x00\x40\x00\x00"), make([]byte, 16384)...)
	os.WriteFile(p, b, 0600)
	return p
}
func TestWrite(t *testing.T) {
	p := wav(t)
	a, n := scan([]string{p, p})
	if n != 0 || len(a) != 1 {
		t.Fatal(a[0].Note)
	}
	a[0].Values[0] = "中文测试"
	a[0].Values[1] = "艺术家"
	a[0].Values[5] = "3/12"
	var out []song
	if e := call("save", a, "", &out); e != nil || out[0].Note != "" {
		t.Fatal(e, out)
	}
	a, n = scan([]string{p})
	if n != 0 || a[0].Values[0] != "中文测试" {
		t.Fatal(a[0])
	}
	b, _ := os.ReadFile(p)
	b = append(b, 1)
	os.WriteFile(p, b, 0600)
	a[0].Values[0] = "错误"
	if e := call("save", a, "", &out); e != nil || out[0].Note == "" {
		t.Fatal("conflict", e)
	}
	r, _ := os.ReadFile(p)
	if !bytes.Equal(r, b) {
		t.Fatal("file changed")
	}
	var parsed [][]any
	if e := call("parse", a, "01. Hello - World", &parsed); e != nil || len(parsed) == 0 {
		t.Fatal(e)
	}
}
func shot(w *ui.Tester, name string) {
	w.Advance(time.Second)
	if os.Getenv("PREVIEW") != "" {
		f, _ := os.Create("../" + name + ".png")
		png.Encode(f, w.Image())
		f.Close()
	}
}
func TestUI(t *testing.T) {
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	shot(w, "empty")
	list := make([]*song, 10000)
	for i := range list {
		v := fields{fmt.Sprintf("曲目 %02d", i+1), "云端电台", "城市漫游"}
		list[i] = &song{Path: fmt.Sprintf("D:/Music/%05d.flac", i), Values: v, Original: v, Format: "FLAC", Sec: 183}
	}
	a.ctx.Post(func() { a.all.Set(list); a.sel.Replace(list[0]) })
	w.Frame()
	shot(w, "light")
	if len(w.Texts()) > 900 {
		t.Fatal("virtualization")
	}
	r, ok := w.Find("曲目 02")
	if !ok {
		t.Fatal(w.Texts()[:min(40, len(w.Texts()))])
	}
	p := r.Center()
	w.ClickAt(p)
	w.PressButton(p, 0, 2)
	w.ReleaseButton(p, 0)
	w.Type("中文")
	shot(w, "edit")
	w.Key(0, ui.KeyEnter)
	if list[1].Values[0] == list[1].Original[0] {
		t.Fatal("edit")
	}
	w.Click("深色")
	shot(w, "dark")
	w.Click("匹配")
	shot(w, "online")
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)
	w.Click("全选")
	if a.sel.Len() != 10000 {
		t.Fatal(a.sel.Len())
	}
	f, _ := w.Find("艺术家")
	w.ClickAt(ui.Point{X: 165, Y: f.Center().Y})
	w.Key(ui.Ctrl, ui.KeyA)
	w.Type("合集")
	w.Key(0, ui.KeyEnter)
	if list[9999].Values[1] != "合集" {
		t.Fatal(list[9999].Values)
	}
	w.Click("撤销")
	if list[9999].Values[1] == "合集" {
		t.Fatal("undo")
	}
}
func TestConvert(t *testing.T) {
	var out string
	if e := call("convert", nil, `[3,0,"[00:02]后\n[00:01]先"]`, &out); e != nil || !bytes.Contains([]byte(out), []byte("<tt ")) {
		t.Fatal(e, out)
	}
}
func TestDialogs(t *testing.T) {
	cfg.Dark = false
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	x := &song{Path: "01.flac"}
	y := &song{Path: "02.flac"}
	a.ctx.Post(func() { a.all.Set([]*song{x, y}); a.sel.Replace(x, y) })
	w.Frame()
	w.Click("歌词与扩展")
	shot(w, "lyrics")
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)
	w.Click("文字导入")
	w.Advance(time.Second)
	a.ctx.Post(func() { a.close() })
	w.Advance(time.Second)
	a.ctx.Post(func() {
		a.pop(func() {
			a.title("配对")
			a.pairView([]*pairRow{{x, map[string]string{"TITLE": "甲", "DATE": "2026"}, ui.NewSignal(true), "标题"}, {y, map[string]string{"TITLE": "乙"}, ui.NewSignal(false), "文件名"}}, a.close)
		})
	})
	shot(w, "pair")
	w.Click("暂存勾选结果")
	w.Advance(time.Second)
	if x.Values[0] != "甲" || y.Values[0] != "" || x.Values[4] != "2026" {
		t.Fatal(x, y)
	}
}
func TestAsyncSave(t *testing.T) {
	paths := []string{wav(t), wav(t)}
	songs, n := scan(paths)
	if n != 0 {
		t.Fatal(n)
	}
	w := ui.NewTester(view, 1100, 710)
	defer w.Close()
	a := current
	a.ctx.Post(func() {
		a.all.Set(songs)
		a.sel.Replace(songs...)
		a.change(songs, func(x *song) { x.Values[0] = "批量" })
		a.save(songs, true)
	})
	w.Frame()
	until := time.Now().Add(20 * time.Second)
	for a.busy.Peek() && time.Now().Before(until) {
		time.Sleep(time.Millisecond * 20)
		w.Frame()
	}
	if a.busy.Peek() || a.dirty.Peek() != 0 {
		t.Fatal(a.status.Peek())
	}
	out, n := scan(paths)
	if n != 0 || len(out) != 2 || out[1].Values[0] != "批量" || out[0].Values[0] != "批量" {
		t.Fatal(n, out)
	}
}
