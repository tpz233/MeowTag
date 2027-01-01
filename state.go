package main

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type prefs struct {
	CoverBackground             bool
	Brightness, Blur            int // active mode, compatible with 1.6.1 settings
	OtherBrightness, OtherBlur  int
	ControlOpacity              int
	FontSize, PageZoom          int
	Visibility, OtherVisibility int
	AutoContrast                bool
	Gradient                    bool
	RenamePattern               string
	Scheme, Speed               int
	Auto                        bool
	Pane                        float32
	Dark                        bool
	Layout                      ui.TableLayout
	Enabled                     [6]bool
	Defaults                    [2][3]string
	Guide                       bool
}

var cfg = prefs{FontSize: 14, PageZoom: 100, Visibility: 55, OtherVisibility: 55, AutoContrast: true, ControlOpacity: 30, Brightness: 32, Blur: 32, Enabled: [6]bool{true, true, true, true, true, true}, Guide: true}
var settings string

func persist() {
	if settings != "" {
		b, _ := json.Marshal(cfg)
		os.WriteFile(settings, b, 0600)
	}
}

type snap struct {
	t   *song
	v   fields
	pic string
}

func (a *app) commit() {
	if a.pending != nil {
		f := a.pending
		a.pending = nil
		f()
	}
}

type app struct {
	cover                    *ui.Bitmap
	backdrop                 backgroundFade
	regions                  corners
	wide                     bool
	diagnosis                *ui.Signal[string]
	diagnosing               bool
	pane                     *ui.Signal[float32]
	tint                     s.Color
	pending                  func()
	ctx                      *ui.Context
	all                      *ui.Signal[[]*song]
	sel                      *ui.Set[*song]
	rev, dirty               *ui.Signal[int]
	q, status, browse, group *ui.Signal[string]
	rows                     *ui.Memo[[]*song]
	order                    *ui.Signal[ui.SortOrder]
	layout                   *ui.Signal[ui.TableLayout]
	modal, busy, dark        *ui.Signal[bool]
	render                   func()
	history, future          [][]snap
}

func (a *app) msg(f string, args ...any) { a.status.Set(fmt.Sprintf(f, args...)) }
func (a *app) pop(fn func())             { a.wide = false; a.render = fn; a.modal.Set(true) }
func (a *app) close()                    { a.modal.Set(false) }
func (a *app) picked() []*song {
	var b []*song
	for _, t := range a.rows.Peek() {
		if a.sel.PeekHas(t) {
			b = append(b, t)
		}
	}
	return b
}
func (a *app) refresh() {
	n := 0
	for _, t := range a.all.Peek() {
		if t.dirty() {
			n++
		}
	}
	a.dirty.Set(n)
	a.rev.Set(a.rev.Peek() + 1)
}
func (a *app) change(items []*song, fn func(*song)) {
	if a.busy.Peek() {
		return
	}
	var h []snap
	for _, t := range items {
		s := snap{t, t.Values, t.Pic}
		fn(t)
		if t.Values != s.v || t.Pic != s.pic {
			h = append(h, s)
		}
	}
	if len(h) == 0 {
		return
	}
	a.history = append(a.history, h)
	if len(a.history) > 50 {
		a.history = slices.Clone(a.history[1:])
	}
	a.future = nil
	a.refresh()
	a.msg("已暂存 %d 首，保存后写入音频", len(h))
}
func (a *app) undo(redo bool) {
	src, dst := &a.history, &a.future
	if redo {
		src, dst = dst, src
	}
	if len(*src) == 0 || a.busy.Peek() {
		return
	}
	n := len(*src) - 1
	h := (*src)[n]
	*src = (*src)[:n]
	for i, s := range h {
		h[i] = snap{s.t, s.t.Values, s.t.Pic}
		s.t.Values, s.t.Pic = s.v, s.pic
	}
	*dst = append(*dst, h)
	a.refresh()
	a.msg("已更新 %d 首草稿", len(h))
}
func (a *app) save(items []*song, async bool) bool {
	return a.saveReport(items, async, "")
}
func (a *app) saveReport(items []*song, async bool, report string) bool {
	if a.busy.Peek() {
		return false
	}
	a.commit()
	var jobs []*song
	for _, t := range items {
		if t.dirty() {
			jobs = append(jobs, t)
		}
	}
	if len(jobs) == 0 {
		a.msg("没有待保存的修改%s", report)
		return true
	}
	a.busy.Set(true)
	a.msg("正在保存 %d 首…", len(jobs))
	results := make([]song, len(jobs))
	finish := func() bool {
		a.busy.Set(false)
		var failures []string
		ok := 0
		for i, r := range results {
			t := jobs[i]
			if r.Note != "" {
				failures = append(failures, t.Path+" "+r.Note)
				continue
			}
			r.Original = r.Values
			*t = r
			ok++
		}
		if ok > 0 {
			a.history = nil
			a.future = nil
		}
		a.refresh()
		a.msg("已保存 %d 首，失败 %d 首%s", ok, len(failures), report)
		if len(failures) > 0 {
			mygo.Dialog.Message(mygo.MessageOptions{Title: "保存报告", Message: "失败项仍保留草稿", Detail: strings.Join(failures[:min(12, len(failures))], "\n")})
		}
		return len(failures) == 0
	}

	work := func() {
		for i := 0; i < len(jobs); {
			end, size := i, 0
			for end < len(jobs) && end-i < 64 && size < 12<<20 {
				size += len(jobs[end].Pic)
				end++
			}
			var out []song
			if e := call("save", jobs[i:end], "", &out); e != nil || len(out) != end-i {
				for n := i; n < end; n++ {
					results[n].Note = fmt.Sprintf("写入状态待核对 %v", e)
				}
			} else {
				copy(results[i:end], out)
			}
			i = end
			if async {
				done := end
				a.ctx.Post(func() { a.msg("正在保存 %d / %d", done, len(jobs)) })
			}
		}
	}
	if async {
		go func() { work(); a.ctx.Post(func() { finish() }) }()
		return false
	}
	work()
	return finish()
}
func ask(title, detail string, buttons ...string) int {
	r, e := mygo.Dialog.Message(mygo.MessageOptions{Parent: mygo.FocusedWindow(), Title: "MeowTag", Message: title, Detail: detail, Buttons: buttons, CancelButton: len(buttons) - 1, DefaultButton: len(buttons) - 1})
	if e != nil {
		return -1
	}
	return r.Button
}
func (a *app) guard() bool {
	if a.busy.Peek() {
		return false
	}
	a.commit()
	if a.dirty.Peek() == 0 {
		return true
	}
	switch ask("是否保存当前编辑？", "放弃将清除所有未保存的修改。", "保存全部", "放弃", "取消") {
	case 0:
		return a.save(a.all.Peek(), false)
	case 1:
		a.change(a.all.Peek(), func(t *song) { t.Values = t.Original; t.Pic = "" })
		a.history = nil
		a.future = nil
		return true
	}
	return false
}
func choose(dir, many bool) []string {
	p, _ := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: mygo.FocusedWindow(), Directory: dir, Multiple: many})
	return p
}
func (a *app) load(paths []string, replace bool) {
	if len(paths) == 0 || a.busy.Peek() {
		return
	}
	a.commit()
	if len(paths) == 1 {
		switch strings.ToLower(filepath.Ext(paths[0])) {
		case ".jpg", ".jpeg", ".png", ".webp", ".bmp":
			a.replacePic(paths[0])
			return
		}
	}
	a.busy.Set(true)
	a.msg("正在扫描…")
	go func() {
		out, n := scan(paths)
		a.ctx.Post(func() {
			a.busy.Set(false)
			if len(out) == 0 {
				a.msg("未找到音频，访问错误 %d 项", n)
				return
			}
			if replace && a.dirty.Peek() != 0 {
				if !a.guard() {
					return
				}
				a.load(paths, true)
				return
			}
			if replace {
				a.history = nil
				a.future = nil
			} else {
				old := slices.Clone(a.all.Peek())
				seen := map[string]bool{}
				for _, t := range old {
					seen[strings.ToLower(t.Path)] = true
				}
				for _, t := range out {
					if !seen[strings.ToLower(t.Path)] {
						old = append(old, t)
					}
				}
				out = old
			}
			a.q.Set("")
			a.group.Set("")
			a.sel.Replace(out[0])
			a.all.Set(out)
			a.msg("共 %d 首，读取问题 %d 项", len(out), n)
		})
	}()
}
func (a *app) replacePic(path string) {
	if a.busy.Peek() {
		return
	}
	a.commit()
	items := a.picked()
	if len(items) == 0 {
		a.msg("请先选曲")
		return
	}
	a.busy.Set(true)
	a.msg("正在读取封面…")
	go func() {
		b, e := os.ReadFile(path)
		var x string
		if e == nil {
			x, e = picture(b)
		}
		a.ctx.Post(func() {
			a.busy.Set(false)
			if e != nil {
				a.msg("%v", e)
				return
			}
			a.msg("已读取封面")
			a.change(items, func(t *song) { t.Pic = x })
		})
	}()
}
func (a *app) directoryArt() {
	if a.busy.Peek() {
		return
	}
	a.commit()
	items := a.picked()
	if len(items) == 0 {
		return
	}
	paths := map[string]string{}
	for _, t := range items {
		paths[filepath.Dir(t.Path)] = t.Path
	}
	a.busy.Set(true)
	a.msg("正在查找 %d 个目录的封面…", len(paths))
	go func() {
		for dir, path := range paths {
			paths[dir] = local(path)
		}
		a.ctx.Post(func() {
			a.busy.Set(false)
			a.msg("没有找到可替换的新封面")
			a.change(items, func(t *song) {
				if x := paths[filepath.Dir(t.Path)]; x != "" {
					t.Pic = x
				}
			})
		})
	}()
}
func (a *app) filePic() {
	if p := choose(false, false); len(p) > 0 {
		a.replacePic(p[0])
	}
}
func (t *song) val(i int) string {
	if i >= 0 {
		return t.Values[i]
	}
	switch i {
	case -1:
		return filepath.Base(t.Path)
	case -2:
		return fmt.Sprintf("%02d:%02d", t.Sec/60, t.Sec%60)
	case -3:
		return filepath.Dir(t.Path)
	case -4:
		return t.Format
	case -5:
		return strconv.Itoa(t.Bit)
	case -6:
		return strconv.Itoa(t.Rate)
	case -7:
		return t.Modified
	}
	return ""
}
func (a *app) category(t *song) string {
	switch a.browse.Get() {
	case "专辑":
		return t.Values[2]
	case "艺术家":
		return t.Values[1]
	case "文件夹":
		return filepath.Dir(t.Path)
	}
	return ""
}
func (a *app) filter() []*song {
	a.rev.Get()
	q := strings.ToLower(strings.TrimSpace(a.q.Get()))
	group := a.group.Get()
	o := a.order.Get()
	var out []*song
	for _, t := range a.all.Get() {
		if group != "" && a.category(t) != group {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(strings.Join(t.Values[:4], " ")+" "+t.Path), q) {
			out = append(out, t)
		}
	}
	if o.Column != "" {
		i, _ := strconv.Atoi(o.Column)
		slices.SortStableFunc(out, func(t, u *song) int {
			x, y := t.val(i), u.val(i)
			if o.Descending {
				x, y = y, x
			}
			if i == 5 || i == 6 || i == -5 || i == -6 {
				l, _ := strconv.Atoi(strings.Split(x, "/")[0])
				r, _ := strconv.Atoi(strings.Split(y, "/")[0])
				return l - r
			}
			return strings.Compare(strings.ToLower(x), strings.ToLower(y))
		})
	}
	return out
}

func (a *app) moveRows(indexes []int, to int) {
	if a.busy.Peek() {
		return
	}
	rows := a.rows.Peek()
	moved := ui.MoveItems(rows, indexes, to)
	if slices.Equal(rows, moved) {
		return
	}
	visible := make(map[*song]bool, len(rows))
	for _, t := range rows {
		visible[t] = true
	}
	all := slices.Clone(a.all.Peek())
	j := 0
	for i, t := range all {
		if visible[t] {
			all[i] = moved[j]
			j++
		}
	}
	a.order.Set(ui.SortOrder{})
	a.all.Set(all)
	a.msg("已调整 %d 首的列表顺序，文件和音轨号未变", len(indexes))
}
