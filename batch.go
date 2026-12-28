package main

import (
	"context"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"sort"
	"strings"
	"sync"
	"time"
)

type candidate struct {
	root      *candidate
	t         *song
	r         result
	allow     [3]bool
	selected  [3]*candidate
	open      bool
	why, info string
	children  []*candidate
	failed    []int
}
type findTask struct {
	g     *candidate
	ids   []int
	v     fields
	query string
}
type finder struct {
	a            *app
	ctx          context.Context
	stop         context.CancelFunc
	roots        []*candidate
	rows         *ui.Signal[[]*candidate]
	sel          *ui.Set[*candidate]
	sources      [3]*ui.Signal[string]
	fields       [4]*ui.Signal[string]
	mode, status *ui.Signal[string]
	busy         *ui.Signal[bool]
	rev          *ui.Signal[int]
	logs         []string
	screen       *ui.Signal[string]
	preview      *ui.Signal[*ui.Bitmap]
	content      *ui.Signal[string]
	serial       int
	criteria     string
}

var purposes = []string{"标签", "歌词", "封面"}

func (a *app) matchWindow(mode string, instant bool) {
	items := a.picked()
	if len(items) == 0 {
		return
	}
	a.wide = true
	a.render = func() {
		ctx, cancel := context.WithCancel(context.Background())
		ui.OnCleanup(cancel)
		f := &finder{a: a, ctx: ctx, rows: ui.NewSignalFunc([]*candidate{}, nil), sel: ui.NewSet[*candidate](), busy: ui.NewSignal(false), rev: ui.NewSignal(0), mode: ui.NewSignal("标准"), screen: ui.NewSignal(""), preview: ui.NewSignal[*ui.Bitmap](nil), content: ui.NewSignal(""), status: ui.NewSignal("搜索会发送曲目信息。展开候选，双击选用或取消。应用后需保存。")}
		for _, t := range items {
			f.roots = append(f.roots, &candidate{t: t})
		}
		for i := range 3 {
			group := 1
			if instant {
				group = 0
			}
			v := cfg.source(group, i)
			if mode == "歌词" && i == 1 && v == "不匹配" {
				v = "全部来源"
			}
			if mode == "歌词" && i != 1 {
				v = "不匹配"
			}
			f.sources[i] = ui.NewSignal(v)
		}
		for i := range 4 {
			v := ""
			if len(items) == 1 {
				v = items[0].Values[i]
			}
			f.fields[i] = ui.NewSignal(v)
		}
		f.refresh()
		f.view()
		if instant {
			f.search(false)
		}
	}
	a.modal.Set(true)
}
func (f *finder) refresh() {
	var rows []*candidate
	for _, g := range f.roots {
		rows = append(rows, g)
		if g.open {
			rows = append(rows, g.children...)
		}
	}
	f.rows.Set(rows)
	f.rev.Set(f.rev.Peek() + 1)
}
func (f *finder) allowed(i, id int) bool {
	v := f.sources[i].Peek()
	return cfg.Enabled[id] && (v == "全部来源" || v == sources[id]) && (i != 1 || id < 4)
}
func (f *finder) begin() (context.Context, int) {
	ctx, cancel := context.WithCancel(f.ctx)
	f.stop = cancel
	f.serial++
	f.busy.Set(true)
	return ctx, f.serial
}
func (f *finder) end() {
	if f.stop != nil {
		f.stop()
	}
	f.busy.Set(false)
}
func (f *finder) signature() string {
	values := []string{f.mode.Peek(), fmt.Sprint(cfg.Enabled)}
	for _, v := range f.sources {
		values = append(values, v.Peek())
	}
	for _, v := range f.fields {
		values = append(values, v.Peek())
	}
	return strings.Join(values, "\x00")
}
func (f *finder) search(retry bool) {
	if f.busy.Peek() {
		return
	}
	if retry && f.criteria != f.signature() {
		f.status.Set("搜索条件已更改，请先重新开始搜索")
		return
	}
	f.criteria = f.signature()
	var tasks []findTask
	for _, g := range f.roots {
		var ids []int
		for id := range sources {
			if f.allowed(0, id) || f.allowed(1, id) || f.allowed(2, id) {
				ids = append(ids, id)
			}
		}
		if retry {
			ids = append([]int{}, g.failed...)
		} else {
			g.failed = nil
			g.children = nil
			g.selected = [3]*candidate{}
			g.open = false
			g.info = ""
		}
		if len(ids) == 0 {
			continue
		}
		v := g.t.Values
		for i, x := range f.fields {
			if val := strings.TrimSpace(x.Peek()); val != "" {
				v[i] = val
			}
		}
		if v[0] == "" {
			title, artist := splitName(prefixNum.ReplaceAllString(base(g.t.Path), ""))
			v[0] = title
			if v[1] == "" {
				v[1] = artist
			}
		}
		if v[1] == "" {
			v[1] = v[3]
		}
		q := strings.TrimSpace(v[0] + " " + v[1])
		if q == "" {
			q = base(g.t.Path)
		}
		tasks = append(tasks, findTask{g, ids, v, q})
	}
	if len(tasks) == 0 {
		f.status.Set("没有要查询的来源，请检查设置")
		return
	}
	if !retry {
		f.logs = nil
	}
	f.sel.Clear()
	f.refresh()
	ctx, id := f.begin()
	f.status.Set("正在连接来源…")
	go func() {
		for j, t := range tasks {
			if j > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(340 * time.Millisecond):
				}
			}
			var wg sync.WaitGroup
			for _, i := range t.ids {
				wg.Add(1)
				go func() {
					defer wg.Done()
					rs, e := search(ctx, i, t.query)
					rank(rs, t.v)
					f.a.ctx.Post(func() {
						if ctx.Err() != nil || id != f.serial {
							return
						}
						g := t.g
						if e != nil {
							f.logs = append(f.logs, base(g.t.Path)+" · "+sources[i]+"  "+e.Error())
						} else {
							f.logs = append(f.logs, fmt.Sprintf("%s · %s   %d 条", base(g.t.Path), sources[i], len(rs)))
						}
						f.accept(t, i, rs, e)
						f.refresh()
						f.status.Set(fmt.Sprintf("搜索 %d / %d   ·   %s   %s", j+1, len(tasks), sources[i], g.info))
					})
				}()
			}
			wg.Wait()
			if ctx.Err() != nil {
				return
			}
		}
		f.a.ctx.Post(func() {
			if ctx.Err() != nil || id != f.serial {
				return
			}
			f.end()
			count, bad := 0, 0
			for _, g := range f.roots {
				if len(g.children) > 0 {
					count++
				}
				bad += len(g.failed)
			}
			f.status.Set(fmt.Sprintf("搜索完成    %d / %d 首有候选    ·    失败 %d 项    ·    点击箭头展开，双击切换选用，右键分项选择", count, len(f.roots), bad))
		})
	}()
}
func (f *finder) accept(t findTask, id int, rs []result, e error) {
	g := t.g
	if e != nil {
		if len(g.children) == 0 {
			g.info = sources[id] + " " + e.Error()
		}
		for _, i := range g.failed {
			if i == id {
				return
			}
		}
		g.failed = append(g.failed, id)
		return
	}
	for j, i := range g.failed {
		if i == id {
			g.failed = append(g.failed[:j], g.failed[j+1:]...)
			break
		}
	}
	for _, r := range rs {
		delta := g.t.Sec - r.Sec
		if delta < 0 {
			delta = -delta
		}
		timed := g.t.Sec > 0 && r.Sec > 0
		why := []string{}
		for j, x := range []string{r.Title, r.Artist, r.Album} {
			if x != "" && normalized(t.v[j]) == normalized(x) {
				why = append(why, labels[j])
			}
		}
		if timed && delta <= 3 {
			why = append(why, "时长")
			r.Score = min(100, r.Score+5)
		} else if timed && delta > 12 {
			r.Score = max(0, r.Score-15)
		}
		if f.mode.Peek() == "严格" && (r.Score < 85 || timed && delta > 4 || t.v[2] != "" && normalized(t.v[2]) != normalized(r.Album)) {
			continue
		}
		if f.mode.Peek() == "标准" && r.Score < 15 {
			continue
		}
		c := &candidate{root: g, r: r, why: strings.Join(why, "·")}
		for k := range 3 {
			c.allow[k] = f.allowed(k, id) && (k != 2 || r.Cover != "")
		}
		if !c.allow[0] && !c.allow[1] && !c.allow[2] {
			continue
		}
		g.children = append(g.children, c)
	}
	sort.SliceStable(g.children, func(i, j int) bool { return g.children[i].r.Score > g.children[j].r.Score })
	for k := range 3 {
		for _, c := range g.children {
			if c.allow[k] && c.r.Score >= 90 && normalized(c.r.Title) == normalized(t.v[0]) && normalized(c.r.Artist) == normalized(t.v[1]) && (g.t.Sec == 0 || c.r.Sec == 0 || g.t.Sec-c.r.Sec <= 5 && c.r.Sec-g.t.Sec <= 5) && (g.selected[k] == nil || g.selected[k].r.Score < c.r.Score) {
				g.selected[k] = c
				break
			}
		}
	}
	g.info = fmt.Sprintf("%d 条候选", len(g.children))
}
func (f *finder) toggle(c *candidate) {
	if c.root == nil {
		c.open = !c.open
		f.refresh()
		return
	}
	if f.busy.Peek() {
		return
	}
	off := true
	for i, v := range c.allow {
		if v && c.root.selected[i] != c {
			off = false
		}
	}
	for i, v := range c.allow {
		if v {
			if off {
				c.root.selected[i] = nil
			} else {
				c.root.selected[i] = c
			}
		}
	}
	f.rev.Set(f.rev.Peek() + 1)
}
func (f *finder) choose() {
	seen := map[*candidate]bool{}
	for _, c := range f.rows.Peek() {
		if !f.sel.PeekHas(c) {
			continue
		}
		g := c.root
		if g == nil {
			g = c
			if len(g.children) == 0 {
				continue
			}
			c = g.children[0]
		}
		if !seen[g] {
			f.toggle(c)
			seen[g] = true
		}
	}
}
func (f *finder) apply(kind int) {
	if f.criteria != f.signature() {
		f.status.Set("搜索条件已更改，请重新搜索后应用")
		return
	}
	if f.busy.Peek() {
		return
	}
	type job struct {
		k int
		t *song
		r result
	}
	var jobs []job
	for _, g := range f.roots {
		for k, c := range g.selected {
			if kind >= 0 && kind != k {
				continue
			}
			if c != nil && f.sources[k].Peek() != "不匹配" && (f.sources[k].Peek() == "全部来源" || f.sources[k].Peek() == c.r.Source) {
				jobs = append(jobs, job{k, g.t, c.r})
			}
		}
	}
	if len(jobs) == 0 {
		f.status.Set("请先选用可应用的候选")
		return
	}
	f.rev.Set(f.rev.Peek() + 1)
	ctx, id := f.begin()
	f.status.Set("正在获取选用项目…")
	go func() {
		values := map[*song]result{}
		covers := map[*song]string{}
		seen := map[*song]bool{}
		raw := map[*song]string{}
		var targets []*song
		var failed []string
		for _, j := range jobs {
			if ctx.Err() != nil {
				return
			}
			var x string
			var e error
			k := j.k
			switch k {
			case 1:
				x, e = lyrics(ctx, j.r)
			case 2:
				var b []byte
				b, e = fetch(ctx, j.r.Cover)
				if e == nil {
					x, e = picture(b)
				}
			}
			if e != nil || k > 0 && x == "" {
				failed = append(failed, base(j.t.Path)+" "+j.r.Source+" "+purposes[k]+"不可用")
				continue
			}
			if !seen[j.t] {
				targets = append(targets, j.t)
				seen[j.t] = true
			}
			switch k {
			case 0:
				values[j.t] = j.r
			case 1:
				raw[j.t] = x
			case 2:
				covers[j.t] = x
			}

		}
		f.a.ctx.Post(func() {
			if ctx.Err() != nil || id != f.serial {
				return
			}
			f.end()
			f.logs = append(f.logs, failed...)
			f.a.change(targets, func(t *song) {
				if r, ok := values[t]; ok {
					for i, x := range []string{r.Title, r.Artist, r.Album, "", r.Date} {
						if x != "" {
							t.Values[i] = x
						}
					}
				}
				if x := raw[t]; x != "" {
					t.Values[10] = x
				}
				if x := covers[t]; x != "" {
					t.Pic = x
				}
			})
			if kind < 0 {
				if len(targets) == 0 {
					f.status.Set("未获取到可写入的项目，请查看查询记录")
					return
				}
				f.a.close()
				report := ""
				if len(failed) > 0 {
					report = fmt.Sprintf(" · %d 项获取失败，保留原值", len(failed))
				}
				f.a.saveReport(targets, true, report)
				return
			}
			f.status.Set(fmt.Sprintf("%s已暂存 %d 首，失败 %d 项。关闭后保存。", purposes[kind], len(targets), len(failed)))
		})
	}()
}
func (f *finder) inspect() {
	var c *candidate
	for _, r := range f.rows.Peek() {
		if f.sel.PeekHas(r) {
			c = r
			break
		}
	}
	if c == nil {
		f.status.Set("请先选中一行")
		return
	}
	if c.root == nil {
		if len(c.children) == 0 {
			return
		}
		c = c.children[0]
	}
	r := c.r
	f.preview.Set(nil)
	f.screen.Set("预览")
	f.content.Set(r.Title + "  ·  " + r.Artist + "  ·  " + r.Album + "  " + r.Date + "\n加载中…")
	ctx, id := f.begin()
	go func() {
		var b *ui.Bitmap
		var l string
		if c.allow[2] {
			raw, e := fetch(ctx, r.Cover)
			if e == nil {
				if x, e := picture(raw); e == nil {
					b = bitmap(x)
				}
			}
		}
		if c.allow[1] {
			l, _ = lyrics(ctx, r)
			if l == "" {
				l = "这个版本没有可用歌词"
			}
		}
		f.a.ctx.Post(func() {
			if ctx.Err() != nil || id != f.serial {
				return
			}
			f.end()
			if b == nil {
				l = "无可用封面\n" + l
			}
			f.preview.Set(b)
			f.content.Set(r.Title + "  ·  " + r.Artist + "  ·  " + r.Album + "  " + r.Date + "\n" + l)
		})
	}()
}
func (f *finder) view() {
	ui.Row().Style(row).Children(func() {
		ui.Text(fmt.Sprintf("联网匹配    /    %d 个文件", len(f.roots))).Style(heading)
		space()
		ui.Button("从文字中导入").Disabled(f.busy.Get).OnClick(func() { f.a.close(); f.a.ctx.After(250*time.Millisecond, f.a.importText) })
		ui.Button("关闭").OnClick(f.a.close)
	})
	ui.Dynamic(func() {
		if page := f.screen.Get(); page != "" {
			ui.Row().Style(row, s.Height(378)).Children(func() {
				if page == "预览" {
					ui.Dynamic(func() {
						if b := f.preview.Get(); b != nil {
							ui.Image(b).Style(s.Width(290), s.Height(290), motion())
						}
					})
				}
				ui.TextArea(f.content).Style(input, s.Width(0), s.Grow(1), s.Height(s.Fill))
			})
			ui.Button("返回结果").OnClick(func() { f.end(); f.screen.Set("") })
			return
		}
		ui.Row().Style(row).Children(func() {
			for i, n := range []string{"歌曲信息", "歌词", "封面"} {
				options := choices(cfg.Enabled, i)
				ui.Text(n).Style(muted)
				ui.Select(f.sources[i], options).Disabled(f.busy.Get).Style(s.Width(132))
			}
			space()
			ui.PrimaryButton("开始搜索").OnClick(func() { f.search(false) }).Disabled(f.busy.Get)
			ui.Button("重试失败来源").OnClick(func() { f.search(true) }).Disabled(f.busy.Get)
		})
		ui.Row().Style(row).Children(func() {
			for i, n := range []string{"标题", "艺术家", "专辑", "社团"} {
				ui.Text(n).Style(muted)
				ui.TextInput(f.fields[i]).Placeholder("沿用曲目").OnSubmit(func() { f.search(false) }).Disabled(f.busy.Get).Style(input, japanese(f.fields[i].Peek()), s.Width(0), s.Grow(1))
			}
			ui.Text("匹配模式").Style(muted)
			ui.Select(f.mode, []string{"标准", "严格", "宽松"}).Disabled(f.busy.Get).Style(s.Width(92))
		})
		ui.Row().Style(row).Children(func() {
			ui.Dynamic(func() {
				if f.busy.Get() {
					ui.Spinner()
				}
			})
			ui.Text(f.status).Style(line, muted, s.Width(0), s.Grow(1))
		})
		f.table()
		ui.Row().Style(row, s.Gap(6)).Children(func() {
			ui.Button("查询记录").Disabled(f.busy.Get).OnClick(func() { f.content.Set(strings.Join(f.logs, "\n")); f.screen.Set("记录") })
			for i, n := range []string{"全部展开", "全部收起"} {
				ui.Button(n).OnClick(func() {
					for _, g := range f.roots {
						g.open = i == 0
					}
					f.refresh()
				})
			}
			ui.Button("选用 / 取消").OnClick(f.choose).Disabled(f.busy.Get)
			ui.Button("预览").OnClick(f.inspect).Disabled(f.busy.Get)
			ui.Button("停止").Disabled(func() bool { return !f.busy.Get() }).OnClick(func() { f.end(); f.status.Set("已停止，保留已返回的结果") })
			space()
			ui.PrimaryButton("全部写入").Disabled(f.busy.Get).OnClick(func() {
				if f.criteria == "" || f.signature() != f.criteria {
					f.status.Set("请先按当前条件搜索")
					return
				}
				count := 0
				for _, g := range f.roots {
					if g.selected != [3]*candidate{} {
						count++
					}
				}
				if count == 0 {
					f.status.Set("请先选用候选")
					return
				}
				if ask(fmt.Sprintf("写入 %d 首已选用候选的曲目？", count), "按选用标记写入成功获取的项目，同时保存这些曲目已有的草稿。获取失败的项目保留原值。写入后无法撤销。", "写入", "取消") == 0 {
					f.apply(-1)
				}
			})
			for k, n := range purposes {
				ui.PrimaryButton("应用" + n).Disabled(func() bool { return f.busy.Get() || f.sources[k].Get() == "不匹配" }).OnClick(func() { f.apply(k) })
			}
		})
	})
}
func (f *finder) table() {
	cols := []float32{1.35, 99, 38, 107, 1.3, 1, 1, 83, 50}
	width := func(i int) s.Attr {
		if cols[i] > 5 {
			return s.Width(cols[i])
		}
		return s.Of(s.Width(0), s.Grow(cols[i]))
	}
	bar := s.Of(s.Width(s.Fill), s.Padding(0, 8), s.Gap(6), s.Align(s.Center))
	ui.Row().Style(bar, s.Height(32), s.Background(soft), s.Radius(6)).Children(func() {
		for i, n := range []string{"文件名 / 来源", "选用", "评分", "相近项", "标题", "艺术家", "专辑", "日期", "时长"} {
			ui.Text(n).Style(muted, width(i))
		}
	})
	l := ui.List(f.rows, func(c *candidate) *candidate { return c }, func(c *candidate, lr ui.ListRow) {
		if c.root != nil {
			lr.Element().ContextMenu(func(m *ui.Menu) {
				for k, n := range purposes {
					if c.allow[k] {
						m.Item("切换此项 · " + n).OnClick(func() {
							if f.busy.Peek() {
								return
							}
							if c.root.selected[k] == c {
								c.root.selected[k] = nil
							} else {
								c.root.selected[k] = c
							}
							f.rev.Set(f.rev.Peek() + 1)
						})
					}
				}
			})
		}
		ui.Row().Style(bar, s.Height(34), s.Background(func() s.Color {
			if lr.Selected() {
				return s.Palette.SurfacePressed
			}
			if c.root == nil {
				return s.Palette.Surface
			}
			return surface
		}), s.Hover(s.Background(soft)), motion()).Children(func() {
			ui.Dynamic(func() {
				f.rev.Get()
				var values [9]string
				if c.root == nil {
					t := c.t
					ui.Row().Style(width(0), s.Gap(4), s.Align(s.Center)).Children(func() {
						label := "▸"
						if c.open {
							label = "▾"
						}
						ui.Button(label).Style(s.TextColor(s.Palette.Text), s.Width(25), s.Height(25), s.Padding(0)).OnClick(func() { f.toggle(c) })
						ui.Text(base(t.Path)).Style(line, japanese(base(t.Path)), s.TextColor(s.Palette.Text), s.Grow(1), s.Width(0), s.FontWeight(s.Bold))
					})
					values[4] = c.info
					values[5] = t.Values[1]
					values[6] = t.Values[2]
					values[7] = t.Values[4]
					values[8] = t.val(-2)
					for k, r := range c.selected {
						if r != nil {
							values[1] += purposes[k] + " "
						}
					}
				} else {
					r := c.r
					ui.Text("    "+r.Source).Style(width(0), line)
					for k, v := range c.root.selected {
						if v == c {
							values[1] += purposes[k] + " "
						}
					}
					values[2] = fmt.Sprint(r.Score)
					values[3] = c.why
					values[4] = r.Title
					values[5] = r.Artist
					values[6] = r.Album
					if r.Cover == "" {
						values[6] += "  · 无封面"
					}
					values[7] = r.Date
					if r.Sec > 0 {
						values[8] = fmt.Sprintf("%02d:%02d", r.Sec/60, r.Sec%60)
					}
				}
				col := s.Palette.Text
				if values[1] != "" {
					col = accent
				}
				for i := 1; i < len(values); i++ {
					ui.Text(values[i]).Style(japanese(values[i]), width(i), line, s.FontSize(12), s.TextColor(col))
				}
			})
		})
	}).SelectMany(f.sel).DragSelect().RowHeight(35).OnActivate(f.toggle)
	if speed() > 0 {
		l.MoveAnimation(ui.Animation{Duration: time.Duration(float64(225*time.Millisecond) / speed())})
	}
	l.Style(s.Width(s.Fill), s.Height(min(float32(390), f.a.ctx.Size().Peek().Height-328)), s.Background(surface))
}
