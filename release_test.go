package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func waitText(t *testing.T, w *ui.Tester, s string) {
	for range 400 {
		w.Frame()
		for _, v := range w.Texts() {
			if strings.Contains(v, s) {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(s, w.Texts())
}
func TestMatchFlow(t *testing.T) {
	old, orig := cfg, client
	defer func() { cfg = old; client = orig }()
	cfg.Enabled = [6]bool{true}
	cfg.Dark = true
	client = &http.Client{Transport: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		b := cat
		if strings.Contains(r.URL.Path, "lyric") {
			b = []byte(`{"lrc":{"lyric":"[00:01]测试行"}}`)
		} else if r.URL.Host != "img.example.org" {
			title := strings.Fields(r.URL.Query().Get("s"))[0]
			b = []byte(fmt.Sprintf(`{"result":{"songs":[{"name":"%s","dt":183000,"ar":[{"name":"云端电台"}],"al":{"name":"城市漫游","picUrl":"https://img.example.org/1"},"id":1},{"name":"%s (现场版)","dt":190000,"ar":[{"name":"云端电台"}],"al":{"name":"现场录音"},"id":2}]}}`, title, title))
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})}
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	var items []*song
	for i, name := range []string{"雨后", "回声", "夏夜", "山海"} {
		v := fields{name, "云端电台"}
		items = append(items, &song{Path: fmt.Sprintf("%02d.%s.flac", i+1, name), Original: v, Values: v, Sec: 183})
	}
	a.ctx.Post(func() { a.all.Set(items); a.sel.Replace(items...) })
	w.Frame()
	w.Click("一键匹配")
	waitText(t, w, "搜索完成")
	shot(w, "collapsed")
	w.Click("▸")
	w.Advance(time.Second)
	waitText(t, w, "雨后 (现场版)")
	w.Click("全部展开")
	shot(w, "expanded")
	for i, n := range purposes {
		w.Click("应用" + n)
		waitText(t, w, n+"已暂存")
		for _, x := range items {
			if x.Values[2] != "城市漫游" || i == 0 && x.Values[10] != "" || i > 0 && x.Values[10] == "" || i < 2 && x.Pic != "" || i == 2 && x.Pic == "" {
				t.Fatal(i, x.Values)
			}
		}
	}
	w.Click("全部收起")
	w.Advance(time.Second)
	w.Click("关闭")
	w.Advance(time.Second)
	w.Click("主题")
	shot(w, "theme")
	w.Click("紫藤")
	w.Advance(time.Second)
	shot(w, "violet")
	if cfg.Scheme != 5 {
		t.Error("theme")
	}
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)
	w.Key(ui.Ctrl, ui.KeyX)
	if items[0].Pic != "" {
		t.Fatal("undo")
	}
	w.Key(ui.Ctrl, ui.KeyY)
	if items[0].Pic == "" {
		t.Fatal("redo")
	}
	w.Drag(ui.Point{X: 305, Y: 410}, ui.Point{X: 392, Y: 410})
	w.Advance(time.Second)
	if a.pane.Peek() < 340 {
		t.Error("divider", a.pane.Peek())
	}
}
func TestSharedArt(t *testing.T) {
	p := base64.StdEncoding.EncodeToString(cat)
	items, _ := scan([]string{wav(t), wav(t)})
	refs := []artRef{}
	for _, x := range items {
		x.Pic = p
		if _, e := storeSong(x, false); e != nil {
			t.Fatal(e)
		}
		refs = append(refs, artRef{path: x.Path})
	}
	if v, m := commonArt(refs, nil); v != p || m || !colorOf(bitmap(v)).IsSet() {
		t.Fatal("shared")
	}
	refs[0].pic = "-"
	if _, m := commonArt(refs, nil); !m {
		t.Fatal("mixed")
	}
}
func TestParseNative(t *testing.T) {
	items := []*song{{Path: "02.flac"}, {Path: "01.flac"}}
	for _, v := range []string{"TRACKLIST\n1. Rain\nMusic: 作曲\n2. A-B - Echo 03:01", "|编号|标题|艺术家|\n|---|---|---|\n|1|Rain|L|\n|2|Echo|A-B|", "DISC 1\n1.\nL - Rain\n2.\nA-B - Echo 03:01"} {
		slots := parseTracks(items, v)
		if slots[0][0].(map[string]any)["TITLE"] != "Echo" {
			t.Error(slots)
		}
	}
	for _, mode := range []int{1, 2, 3} {
		s := "[00:02]行二\n[00:01]行一"
		for _, kind := range []int{mode, 0} {
			data, _ := json.Marshal([]any{kind, 0, s})
			var e error
			s, e = convertLyrics(string(data))
			if e != nil {
				t.Fatal(e)
			}
		}
		if !strings.HasPrefix(s, "[00:01.000]行一") {
			t.Error(s)
		}
	}
}
func TestCompact(t *testing.T) {
	orig := cfg
	defer func() { cfg = orig }()
	cfg.Pane = 285
	cfg.Dark = false
	cfg.Auto = true
	w := ui.NewTester(view, 1080, 700)
	defer w.Close()
	a := current
	var list []*song
	for i := range 7 {
		v := fields{fmt.Sprintf("云端 %d", i+1), "乐队", "沿海日记"}
		list = append(list, &song{Path: fmt.Sprintf("%02d.云端.flac", i+1), Values: v, Original: v, Pic: base64.StdEncoding.EncodeToString(cat)})
	}
	a.ctx.Post(func() { a.all.Set(list); a.sel.Replace(list[0]) })
	w.Frame()
	for range 10 {
		time.Sleep(time.Millisecond * 5)
		w.Frame()
	}
	if !a.tint.IsSet() {
		t.Error("tint")
	}
	get := func(name string) ui.Point {
		r, ok := w.Find(name)
		if !ok {
			t.Fatal(name, w.Texts())
		}
		return r.Center()
	}
	w.Drag(get("● 01.云端.flac"), get("● 04.云端.flac"))
	if a.sel.Len() != 1 || a.rows.Peek()[0] != list[1] {
		t.Errorf("drag %d", a.sel.Len())
	}
	shot(w, "compact")
	w.Click("匹配")
	shot(w, "compactmatch")
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)

}

func TestInputShortcuts(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	x := &song{Path: "01.flac", Values: fields{"原始标题"}}
	a.ctx.Post(func() {
		a.all.Set([]*song{x})
		a.sel.Replace(x)
		a.change([]*song{x}, func(t *song) { t.Values[2] = "暂存专辑" })
	})
	w.Frame()
	r, ok := w.Find("标题")
	if !ok {
		t.Fatal("标题")
	}
	w.ClickAt(ui.Point{X: 170, Y: r.Center().Y})
	w.Key(ui.Ctrl, ui.KeyA)
	w.Key(ui.Ctrl, ui.KeyX)
	if w.Clipboard() != "原始标题" {
		t.Fatal("cut", w.Clipboard())
	}
	if x.Values[2] != "暂存专辑" || len(a.history) != 1 {
		t.Fatal("cut triggered document undo")
	}
	w.Key(ui.Ctrl, ui.KeyZ)
	w.Key(ui.Ctrl, ui.KeyY)
	if x.Values[2] != "暂存专辑" || len(a.history) != 1 {
		t.Fatal("input undo/redo escaped")
	}
	w.Type("新标题")
	w.Key(0, ui.KeyEnter)
	if x.Values[0] != "新标题" {
		t.Fatal(x.Values)
	}
}
func TestAnimationSettings(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Speed = 3
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	w.Frame()
	if !current.ctx.Instant() {
		t.Fatal("animation off did not persist")
	}
	w.Advance(time.Second)
	if !current.ctx.Instant() {
		t.Fatal("animation off after frames")
	}
	current.ctx.Post(func() { cfg.Speed = 0; current.recolor() })
	w.Frame()
	if current.ctx.Instant() {
		t.Fatal("animation enable")
	}
}
func TestChangedSearch(t *testing.T) {
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	f := &finder{a: current, busy: ui.NewSignal(false), mode: ui.NewSignal("标准"), status: ui.NewSignal("")}
	for i := range 3 {
		f.sources[i] = ui.NewSignal("全部来源")
	}
	for i := range 4 {
		f.fields[i] = ui.NewSignal("")
	}
	f.criteria = f.signature()
	f.fields[0].Set("新标题")
	f.search(true)
	if !strings.Contains(f.status.Peek(), "更改") {
		t.Fatal("retry stale")
	}
	f.apply(0)
	if !strings.Contains(f.status.Peek(), "更改") {
		t.Fatal("apply stale")
	}
}

func TestTextCompatibility(t *testing.T) {
	items := []*song{{Path: "02.flac"}, {Path: "01.flac"}}
	rows := parseTracks(items, "0. Zero\n1. One")
	if rows[0][0].(map[string]any)["TITLE"] != "One" || rows[1][0].(map[string]any)["TITLE"] != "Zero" {
		t.Fatal("zero based", rows)
	}
	rows = parseTracks(items, "# Track List\n1. Love - Rain\n艺术家：甲\n2. Echo\n作曲：乙")
	if rows[1][0].(map[string]any)["TITLE"] != "Love - Rain" || rows[1][0].(map[string]any)["ARTIST"] != "甲" {
		t.Fatal("credits", rows)
	}
	rows = parseTracks(items, "1  Rain Alice\n2  Echo Bob")
	if rows[0][0].(map[string]any)["ARTIST"] != "Bob" {
		t.Fatal("columns", rows)
	}
}
func TestPairDrag(t *testing.T) {
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	var rows []*pairRow
	for i := range 5 {
		rows = append(rows, &pairRow{&song{Path: fmt.Sprintf("拖选 %d.flac", i)}, map[string]string{"TITLE": fmt.Sprint(i)}, ui.NewSignal(false), "测试配对"})
	}
	a.ctx.Post(func() { a.pop(func() { a.title("拖选检查"); a.pairView(rows, a.close) }) })
	w.Advance(time.Second)
	from, ok := w.Find("拖选 0")
	if !ok {
		t.Fatal(w.Texts())
	}
	to, ok := w.Find("拖选 3")
	if !ok {
		t.Fatal(w.Texts())
	}
	w.Drag(from.Center(), to.Center())
	w.Click("勾选所选")
	for i, r := range rows {
		if r.On.Peek() != (i < 4) {
			t.Fatal("drag", i, r.On.Peek())
		}
	}
}

func TestCandidateDrag(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Speed = 0
	var f *finder
	w := ui.NewTester(func() {
		f = &finder{a: &app{ctx: ui.Current()}, rows: ui.NewSignalFunc([]*candidate{}, nil), sel: ui.NewSet[*candidate](), rev: ui.NewSignal(0), busy: ui.NewSignal(false)}
		for i := range 5 {
			f.roots = append(f.roots, &candidate{t: &song{Path: fmt.Sprintf("文件%d.flac", i)}})
		}
		f.refresh()
		f.table()
	}, 1150, 700)
	defer w.Close()
	w.Frame()
	x, ok := w.Find("文件0")
	if !ok {
		t.Fatal(w.Texts())
	}
	y, ok := w.Find("文件3")
	if !ok {
		t.Fatal(w.Texts())
	}
	w.Drag(x.Center(), y.Center())
	if f.sel.Len() != 4 {
		t.Fatal(f.sel.Len())
	}
	before, _ := w.Find("文件1")
	f.roots[0].children = []*candidate{{root: f.roots[0], r: result{Source: "模拟来源", Title: "模拟候选"}}}
	f.toggle(f.roots[0])
	w.Advance(35 * time.Millisecond)
	middle, _ := w.Find("文件1")
	w.Advance(time.Second)
	after, _ := w.Find("文件1")
	if !(before.Y < middle.Y && middle.Y < after.Y) {
		t.Fatal("expand animation", before.Y, middle.Y, after.Y)
	}
}

func TestThemeContrast(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	ratio := func(a, b float64) float64 {
		if a < b {
			a, b = b, a
		}
		return (a + .05) / (b + .05)
	}
	for _, dark := range []bool{false, true} {
		cfg.Dark = dark
		for i := range schemes {
			cfg.Scheme = i
			cfg.Auto = false
			current.recolor()
			th := current.ctx.Theme()
			for _, pair := range [][2]float64{{contrast(th.Text), contrast(th.Background)}, {contrast(th.Text), contrast(th.Surface)}, {contrast(th.AccentText), contrast(th.Accent)}} {
				if c := ratio(pair[0], pair[1]); c < 4.5 {
					t.Errorf("contrast %v %d %.2f", dark, i, c)
				}
			}
		}
	}
}
func TestPointerFrames(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	var list []*song
	for i := range 6 {
		v := fields{fmt.Sprintf("Drag %d", i), "Test Artist"}
		list = append(list, &song{Path: fmt.Sprintf("%02d.drag.flac", i), Values: v, Original: v})
	}
	a.ctx.Post(func() { a.all.Set(list); a.sel.Replace(list[0]) })
	w.Frame()
	// Use the title column for both endpoints. The caption includes the artist.
	r, ok := w.Find("Drag 0")
	end, found := w.Find("Drag 3")
	if !ok || !found || r.Y < captionHeight || r.X != end.X {
		t.Fatal("missing drag rows", r, end)
	}
	w.PressButton(r.Center(), 0, 1)
	w.MoveTo(end.Center())
	w.ReleaseButton(end.Center(), 0)
	if a.sel.Len() != 1 || a.rows.Peek()[0] != list[1] {
		t.Fatal("framed row", a.sel.Len())
	}
	a.sel.Clear()
	w.Frame()
	blank := ui.Point{X: min(r.Center().X+220, 1250), Y: end.Center().Y + 160}
	w.PressButton(blank, 0, 1)
	w.MoveTo(r.Center())
	shot(w, "dragselect")
	w.ReleaseButton(r.Center(), 0)
	if a.sel.Len() != 6 {
		t.Fatal("blank start", a.sel.Len())
	}
}
func TestDragScrollFrames(t *testing.T) {
	var list *ui.ListElement[int, int]
	sel := ui.NewSet[int]()
	items := make([]int, 200)
	for i := range items {
		items[i] = i
	}
	w := ui.NewTester(func() {
		list = ui.List(func() []int { return items }, func(i int) int { return i }, func(i int, _ ui.ListRow) { ui.Text(fmt.Sprintf("scroll %d", i)) }).SelectMany(sel).DragSelect().RowHeight(30)
		list.Style(s.Width(420), s.Height(240))
	}, 440, 260)
	defer w.Close()
	w.Frame()
	r, _ := w.Find("scroll 0")
	bottom := ui.Point{X: 120, Y: 236}
	w.PressButton(r.Center(), 0, 1)
	w.MoveTo(bottom)
	w.Advance(2 * time.Second)
	if sel.Len() < 30 {
		t.Fatal("autoscroll stopped", sel.Len(), list.DragSelecting())
	}
	w.ReleaseButton(bottom, 0)
	n := sel.Len()
	w.Advance(time.Second)
	if sel.Len() != n || list.DragSelecting() {
		t.Fatal("release did not stop")
	}
}

func TestBlankDragSelection(t *testing.T) {
	var list *ui.ListElement[int, int]
	sel := ui.NewSet[int](0, 4)
	items := []int{0, 1, 2, 3, 4, 5}
	w := ui.NewTester(func() {
		list = ui.List(func() []int { return items }, func(i int) int { return i }, func(i int, _ ui.ListRow) { ui.Text(fmt.Sprintf("row %d", i)) }).SelectMany(sel).DragSelect().RowHeight(30)
		list.Style(s.Width(420), s.Height(300))
	}, 440, 320)
	defer w.Close()
	w.Frame()
	point := func(i int) ui.Point {
		r, ok := w.Find(fmt.Sprintf("row %d", i))
		if !ok {
			t.Fatal(i)
		}
		return r.Center()
	}
	check := func(want ...int) {
		t.Helper()
		if sel.Len() != len(want) {
			t.Fatal("selection", sel.Keys(), "want", want)
		}
		for _, i := range want {
			if !sel.Has(i) {
				t.Fatal("missing", i, sel.Keys())
			}
		}
	}
	blank := ui.Point{X: 380, Y: 270}
	w.HoldModifiers(ui.Ctrl)
	w.PressButton(blank, 0, 1)
	w.MoveTo(ui.Point{X: 360, Y: 240})
	check(0, 4)
	w.MoveTo(point(1))
	check(0, 1, 2, 3, 4, 5)
	w.MoveTo(point(5))
	check(0, 4, 5)
	w.MoveTo(blank)
	check(0, 4)
	w.ReleaseButton(blank, 0)
	w.HoldModifiers(0)
	w.PressButton(blank, 0, 1)
	check()
	w.MoveTo(point(2))
	check(2, 3, 4, 5)
	w.ReleaseButton(point(2), 0)
	w.HoldModifiers(ui.Ctrl)
	sel.Replace(0, 4)
	w.Frame()
	w.PressButton(point(1), 0, 1)
	w.MoveTo(point(5))
	check(0, 1, 2, 3, 4, 5)
	w.MoveTo(point(3))
	check(0, 1, 2, 3, 4)
	w.ReleaseButton(point(3), 0)
	w.HoldModifiers(0)
	// Editing a small movement as a click must not start the marquee.
	w.ClickAt(blank)
	check()
	if list.DragSelecting() {
		t.Fatal("stuck drag")
	}
}

func TestSettingsAndArt(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	cfg.Dark = true
	cfg.Auto = true
	cfg.Pane = 285
	cfg.Defaults[0][0] = sources[0]
	cfg.Defaults[1][0] = sources[1]
	w := ui.NewTester(view, 1440, 880)
	defer w.Close()
	a := current
	one := &song{Path: "09.スードーム.flac", Values: fields{"スードーム", "水槽", "FLTR", 10: "保留", 11: "TEST=1"}, Pic: base64.StdEncoding.EncodeToString(cat)}
	two := &song{Path: "10.ロリポップ・バレット.flac"}
	a.ctx.Post(func() { a.all.Set([]*song{one, two}); a.sel.Replace(one) })
	for range 100 {
		w.Frame()
		if a.tint.IsSet() {
			break
		}
		time.Sleep(3 * time.Millisecond)
	}
	tint := a.tint
	if !tint.IsSet() {
		t.Fatal("tint")
	}
	a.pane.Set(380)
	shot(w, "wideart")
	a.sel.Clear()
	w.Frame()
	time.Sleep(20 * time.Millisecond)
	w.Frame()
	a.sel.Replace(two)
	w.Frame()
	time.Sleep(20 * time.Millisecond)
	w.Frame()
	if a.tint != tint {
		t.Fatal("lost tint")
	}
	a.sel.Replace(one)
	w.Frame()
	for i := range 4 {
		orig := one.Values
		pic := one.Pic
		a.action(i)
		if (one.Values[0] == "") != (i == 0 || i == 1) || (one.Values[10] == "") != (i == 0 || i == 2) || (one.Pic == "-") != (i == 0 || i == 3) {
			t.Fatal(i)
		}
		a.undo(false)
		if one.Pic != pic || one.Values != orig {
			t.Fatal("undo", i)
		}
	}
	w.Advance(time.Second)
	w.Click("匹配设置")
	shot(w, "settings")
	w.Click("酷狗")
	w.Click("取消")
	w.Advance(time.Second)
	if !cfg.Enabled[2] {
		t.Fatal("cancel")
	}
	w.Click("匹配设置")
	w.Advance(time.Second)
	w.Click("酷狗")
	w.Click("保存设置")
	w.Advance(time.Second)
	if cfg.Enabled[2] || cfg.source(0, 0) != sources[0] || cfg.source(1, 0) != sources[1] {
		t.Fatal(cfg)
	}
	w.Click("匹配")
	w.Advance(time.Second)
	w.Click("09.スードーム")
	shot(w, "selected")
}
func TestKana(t *testing.T) {
	w := ui.NewTester(func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			ui.Text("スードーム").Style(s.FontSize(14))
			ui.Text("スードーメ").Style(s.FontSize(14), japanese("ス"))
		})
	}, 400, 150)
	defer w.Close()
	w.Frame()
	x, _ := w.Find("スードーム")
	y, _ := w.Find("スードーメ")
	t.Log(jpFont(), x, y)
	shot(w, "kana")
	if jpFont() != "" && y.W < 68 {
		t.Fatal("narrow kana", y.W)
	}
}
func TestWriteAll(t *testing.T) {
	orig := client
	defer func() { client = orig }()
	client = &http.Client{Transport: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		b := cat
		if strings.Contains(r.URL.Path, "lyric") {
			b = []byte(`{"lrc":{"lyric":"[00:01]示例"}}`)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})}
	paths := []string{wav(t), wav(t)}
	items, _ := scan(paths)
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	a.all.Set(items)
	f := &finder{a: a, ctx: context.Background(), rev: ui.NewSignal(0), status: ui.NewSignal(""), busy: ui.NewSignal(false), mode: ui.NewSignal("标准")}
	for i := range f.sources {
		f.sources[i] = ui.NewSignal("全部来源")
	}
	for i := range f.fields {
		f.fields[i] = ui.NewSignal("")
	}
	for _, item := range items {
		item.Values[1] = "草稿"
		f.roots = append(f.roots, &candidate{t: item})
	}
	c := &candidate{r: result{Title: "样本", Source: sources[0], Cover: "https://img.example.org/1", ID: "1"}}
	f.roots[0].selected = [3]*candidate{c, c, c}
	f.criteria = f.signature()
	f.apply(-1)
	waitText(t, w, "已保存 1 首")
	saved, _ := scan(paths)
	if saved[0].Values[0] != "样本" || saved[0].Values[1] != "草稿" || saved[0].Values[10] != "[00:01]示例" || embedded(paths[0]) == "" || saved[1].Values[1] != "" {
		t.Fatal(saved[0].Values, saved[1].Values)
	}
}
func TestFilteredMove(t *testing.T) {
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	list := []*song{{Path: "show3"}, {Path: "hidden"}, {Path: "show2"}, {Path: "show1"}}
	a.all.Set(list)
	a.q.Set("show")
	a.order.Set(ui.SortOrder{Column: "-1"})
	w.Frame()
	a.moveRows([]int{1, 2}, 0)
	w.Frame()
	for i, j := range []int{2, 1, 0, 3} {
		if a.all.Peek()[i] != list[j] || list[j].dirty() {
			t.Fatal(i, j)
		}
	}
}

func TestExportDraft(t *testing.T) {
	d := t.TempDir()
	x := &song{Path: "测试.flac", Values: fields{10: "草稿"}, Pic: base64.StdEncoding.EncodeToString(cat)}
	items := []*song{x, x}
	for _, cover := range []bool{false, true} {
		if exportItems(items, d, cover) != 2 {
			t.Fatal(cover)
		}
	}
	for name, want := range map[string][]byte{"测试.lrc": []byte("草稿"), "测试 (1).png": cat} {
		b, e := os.ReadFile(filepath.Join(d, name))
		if e != nil || !bytes.Equal(want, b) {
			t.Fatal(name, e)
		}
	}
	x.Pic = "-"
	x.Values[10] = ""
	if exportItems(items, d, true)+exportItems(items, d, false) != 0 {
		t.Fatal("empty")
	}
}

func TestPreviewReuse(t *testing.T) {
	var cache previewCache
	x := base64.StdEncoding.EncodeToString(cat)
	im, tint := cache.get(x)
	if im == nil || !tint.IsSet() {
		t.Fatal("missing preview")
	}
	if bad, _ := cache.get("!"); bad != nil {
		t.Fatal("invalid preview")
	}
	// PNG readers ignore bytes following IEND. Exercise distinct content keys.
	variant := func(i byte) string { return base64.StdEncoding.EncodeToString(append(bytes.Clone(cat), i)) }
	other, _ := cache.get(variant(1))
	if other == nil || other == im {
		t.Fatal("second preview")
	}
	if next, color := cache.get(x); next != im || color != tint {
		t.Fatal("preview was not reused")
	}
	cache.get(variant(2))
	if cache.entries[1].image != im || cache.entries[0].image == other {
		t.Fatal("eviction order")
	}
}
