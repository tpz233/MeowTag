package main

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

var labels = []string{"标题", "艺术家", "专辑", "专辑艺术家", "日期", "音轨号", "碟号", "流派", "作曲", "评论", "歌词", "自定义字段"}
var colIDs = []int{-1, -2, -3, -4, 0, 1, 3, 2, 5, 6, 4, 7, 8, -5, -6, -7, 9}
var tech = []string{"", "文件名", "长度", "路径", "格式", "比特率", "采样率", "修改时间"}

var bg = s.Palette.Background
var surface = s.Palette.InverseText
var soft = s.Palette.SurfaceHover
var accent = s.Palette.Accent
var muted = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
var heading = s.Of(s.FontWeight(s.Bold), s.FontSize(16))
var line = s.Of(s.SingleLine(true), s.Overflow(s.Clip))
var row = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
var input = s.Of(s.TextColor(s.Palette.Text), s.Background(s.Palette.Surface), s.CaretColor(s.Palette.Text), s.SelectionColor(s.Palette.Selection), s.Width(s.Fill), s.MinWidth(25), s.Padding(5, 8))
var card = s.Of(s.Background(surface), s.Padding(13), s.Radius(12), s.Gap(9), s.Height(s.Fill), s.Overflow(s.Clip))
var win *mygo.Window
var current *app

func main() {
	configureMemory()
	root, _ := os.UserConfigDir()
	root = filepath.Join(root, "MeowTagGo")
	os.MkdirAll(root, 0700)
	settings = filepath.Join(root, "ui.json")
	b, _ := os.ReadFile(settings)
	json.Unmarshal(b, &cfg)
	cfg.Scheme = max(0, min(cfg.Scheme, len(schemes)-1))
	cfg.Speed = max(0, min(cfg.Speed, 3))
	mygo.App.WhenReady(func() {
		if cfg.Dark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
		win = mygo.NewWindow(mygo.WindowOptions{Title: "MeowTag    ·    1.6.0", Width: 1320, Height: 830, MinWidth: 1080, MinHeight: 700, Content: ui.View(view)})
		win.OnClose(func(e *mygo.CloseEvent) {
			if current != nil && !current.guard() {
				e.PreventDefault()
			}
		})
	})
	if e := mygo.App.Run(); e != nil {
		log.Print(e)
	}

}
func space() { ui.Column().Style(s.Grow(1)) }
func view() {
	a := &app{ctx: ui.Current(), all: ui.NewSignalFunc([]*song{}, nil), sel: ui.NewSet[*song](), q: ui.NewSignal(""), rev: ui.NewSignal(0), dirty: ui.NewSignal(0), status: ui.NewSignal("拖入音乐或文件夹开始整理 · 空白处拖选，拖动曲目调整顺序"), busy: ui.NewSignal(false), modal: ui.NewSignal(false), dark: ui.NewSignal(cfg.Dark), order: ui.NewSignal(ui.SortOrder{}), layout: ui.NewSignalFunc(cfg.Layout, ui.TableLayout.Equal), browse: ui.NewSignal("歌曲"), group: ui.NewSignal("")}
	current = a
	a.diagnosis = ui.NewSignal("仅统计本窗口的忙碌指针和响应延迟，结果保留到退出。")
	a.rows = ui.NewMemoFunc(a.filter, nil)
	if cfg.Pane < 252 {
		cfg.Pane = 285
	}
	a.pane = ui.NewSignal(cfg.Pane)
	var deferred func()
	ui.Effect(func() {
		cfg.Pane = a.pane.Get()
		if deferred != nil {
			deferred()
		}
		deferred = a.ctx.After(200*time.Millisecond, persist)
	})
	a.recolor()
	ui.Effect(func() { cfg.Layout = a.layout.Get(); persist() })
	none := func() bool { return a.sel.Len() == 0 || a.busy.Get() }
	ui.Shortcut(ui.Ctrl, ui.KeyS, func() { a.save(a.picked(), true) })
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyS, func() { a.save(a.all.Peek(), true) })
	ui.Shortcut(ui.Ctrl, ui.KeyX, func() {
		if !a.modal.Peek() && a.pending == nil {
			a.undo(false)
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyZ, func() { a.undo(false) })
	ui.Shortcut(ui.Ctrl, ui.KeyY, func() { a.undo(true) })
	ui.Shortcut(ui.Ctrl, ui.KeyM, func() {
		if !a.modal.Peek() && !none() {
			a.online("标签", true)
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg), s.Padding(14), s.Gap(11)).OnFileDrop(func(p []string) {
		if !a.modal.Peek() {
			a.load(p, true)
		}
	}).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Dynamic(func() { a.rev.Get(); wave(a.busy.Get()) })
			ui.Image(logo).Style(s.Width(34), s.Height(34))
			ui.Text("MeowTag").Style(s.FontWeight(s.Bold), s.FontSize(24), s.TextColor(accent))
			ui.Button("＋ 文件夹").Disabled(a.busy.Get).OnClick(func() { a.load(choose(true, false), false) })
			ui.Button("添加文件").Disabled(a.busy.Get).OnClick(func() { a.load(choose(false, true), false) })
			ui.Button("清空列表").Disabled(a.busy.Get).OnClick(func() {
				if a.guard() {
					a.sel.Clear()
					a.all.Set(nil)
					a.history = nil
					a.future = nil
					a.group.Set("")
					a.q.Set("")
					a.msg("列表已清空")
				}
			})
			space()
			ui.Button("撤销").Disabled(func() bool { a.rev.Get(); return len(a.history) == 0 }).OnClick(func() { a.undo(false) })
			ui.Button("反撤销").Disabled(func() bool { a.rev.Get(); return len(a.future) == 0 }).OnClick(func() { a.undo(true) })
			ui.Button("保存所选").Disabled(none).OnClick(func() { a.save(a.picked(), true) })
			ui.PrimaryButton(func() string { return fmt.Sprintf("保存全部  %d", a.dirty.Get()) }).Disabled(func() bool { return a.dirty.Get() == 0 || a.busy.Get() }).OnClick(func() { a.save(a.all.Peek(), true) })
			ui.Button(func() string {
				if a.dark.Get() {
					return "浅色"
				}
				return "深色"
			}).OnClick(func() {
				a.toggle()
			})
			ui.Button("主题").OnClick(a.themePanel)
			ui.Button("指南").OnClick(a.guide)
		})
		ui.Split(a.pane, func() { ui.Column().Style(card, s.Width(s.Fill)).Children(a.editor) }, func() {
			ui.Column().Style(card, s.Width(s.Fill)).Children(func() {
				ui.Row().Style(row).Children(func() {
					ui.Select(a.browse, []string{"歌曲", "专辑", "艺术家", "文件夹"}).OnChange(func() { a.group.Set(""); a.sel.Clear() }).Style(s.Width(98))
					ui.Dynamic(func() {
						if a.browse.Get() != "歌曲" {
							opts := ui.NewMemoFunc(func() []string {
								a.rev.Get()
								set := map[string]bool{}
								for _, t := range a.all.Get() {
									if x := a.category(t); x != "" {
										set[x] = true
									}
								}
								r := []string{}
								for k := range set {
									r = append(r, k)
								}
								slices.Sort(r)
								return append([]string{""}, r...)
							}, nil)
							ui.Select(a.group, opts).OnChange(func() { a.sel.Clear() }).Style(s.Width(160))
						}
					})
					ui.TextInput(a.q).Placeholder("搜索标题、艺术家、专辑或路径").OnChange(func() { a.sel.Clear() }).Style(s.Grow(1), s.Width(0))
					ui.Button("重置").OnClick(func() { a.q.Set(""); a.group.Set(""); a.browse.Set("歌曲"); a.order.Set(ui.SortOrder{}) })
					ui.Button("全选").OnClick(func() { a.sel.Replace(a.rows.Peek()...) })
					ui.Text(func() string { return fmt.Sprintf("%d 首", len(a.rows.Get())) }).Style(muted)
				})
				ui.Row().Style(row, s.Gap(4), s.Wrap(true)).Children(func() {
					ui.PrimaryButton("一键匹配").Disabled(none).OnClick(func() { a.online("标签", true) })
					ui.Button("匹配").Disabled(none).OnClick(func() { a.online("标签", false) })
					ui.Button("专辑与封面").Disabled(none).OnClick(func() { a.online("封面", false) })
					ui.Button("文字导入").Disabled(none).OnClick(a.importText)
					ui.Button("重命名").Disabled(none).OnClick(a.rename)
					for i, name := range actions {
						ui.Button(name).Disabled(none).OnClick(func() { a.action(i) }).Style(s.Padding(6, 7))
					}
					ui.Button("匹配设置").OnClick(a.sources).Style(s.Padding(6, 7))

				})
				ui.DynamicOn(func() bool { return len(a.rows.Get()) == 0 }, func(empty bool) {
					if empty {
						ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(15)).Children(func() {
							ui.Image(logo).Style(s.Width(104), s.Height(104), motion())
							ui.Text(func() string {
								if len(a.all.Get()) != 0 {
									return "没有符合条件的歌曲"
								}
								return "把音乐拖到这里"
							}).Style(s.FontSize(22), s.FontWeight(s.Bold))
							ui.Text("MP3   /   FLAC   /   M4A   /   OGG   /   OPUS   /   WAV   /   AIFF").Style(muted)
							ui.PrimaryButton("选择音乐文件夹").OnClick(func() { a.load(choose(true, false), false) })
						})
						return
					}
					a.table()
				})
			})
		}).Limits(ui.SplitLimits{FirstMin: 252, SecondMin: 690}).Gap(12).Handle(10).Reset(285).Style(s.Width(s.Fill), s.Height(0), s.Grow(1))
		ui.Row().Style(row).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("已选 %d    ·    待保存 %d", a.sel.Len(), a.dirty.Get()) }).Style(s.TextColor(accent), s.FontWeight(s.Bold))
			ui.Dynamic(func() {
				if a.busy.Get() {
					ui.Spinner()
				}
			})
			ui.Text(a.status).Style(muted, line, s.Grow(1))
			ui.Text("Ctrl+S  保存所选     Ctrl+Shift+S  保存全部").Style(muted)
		})
	})
	ui.Dialog(a.modal, func(p ui.Element) {
		width := float32(820)
		if a.wide {
			width = min(1150, a.ctx.Size().Peek().Width-50)
		}
		p.Style(s.Width(width), s.MaxWidth(width), s.Gap(12), s.Background(surface), motion())
		a.render()
	})
}

type cell struct {
	t *song
	i int
}

func (a *app) table() {
	edit := ui.NewSignal(cell{})
	var hit cell
	var cols []ui.TableColumn
	for _, id := range colIDs {
		var title string
		if id < 0 {
			title = tech[-id]
		} else {
			title = labels[id]
		}
		w := float32(144)
		switch id {
		case -3:
			w = 248
		case -1, 0, 2:
			w = 192
		case -4, -2, 5, 6, -5, -6:
			w = 75
		}
		cols = append(cols, ui.TableColumn{Title: title, ID: strconv.Itoa(id), Width: w, MinWidth: 64, Sortable: true})
	}
	table := ui.Table(a.rows, func(t *song) *song { return t }, cols, func(t *song, col int) {
		i := colIDs[col]
		c := cell{t, i}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center)).OnPressInside(func() { hit = c }).Children(func() {
			ui.DynamicOn(func() bool { return edit.Get() == c }, func(on bool) {
				if !on {
					ui.Text(func() string {
						a.rev.Get()
						v := t.val(i)
						if i == -1 {
							if t.Note != "" {
								return "⚠ " + v
							}
							if t.dirty() {
								return "● " + v
							}
						}
						if v == "" {
							return "—"
						}
						return v
					}).Style(line, s.Dynamic(func() s.Attr { a.rev.Get(); return japanese(t.val(i)) }))
					return
				}
				v := ui.NewSignal(t.Values[i])
				finish := func() {
					if edit.Peek() != c {
						return
					}
					edit.Set(cell{})
					a.change([]*song{t}, func(t *song) { t.Values[i] = v.Peek() })
				}
				ui.TextInput(v).OnSubmit(finish).OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape {
						edit.Set(cell{})
						return true
					}
					return false
				}).OnFocus(func(f bool) {
					if f {
						a.pending = finish
					} else {
						a.pending = nil
						finish()
					}
				}).AutoFocus().Style(input, japanese(v.Peek()), s.Height(29))
			})
		})
	}).Columns(a.layout).Sort(a.order).HeaderMenu(func(m *ui.Menu, i int) { m.Item("恢复默认列").OnClick(func() { a.layout.Set(ui.TableLayout{}) }) }).CellMenu(func(m *ui.Menu, t *song, i int) {
		if a.busy.Peek() {
			return
		}
		for _, x := range []string{"标签", "歌词", "封面"} {
			m.Item("匹配" + x).OnClick(func() { a.online(x, false) })
		}
		m.Separator()
		m.Item("文字导入").OnClick(a.importText)
		m.Item("替换封面").OnClick(a.filePic)
		m.Item("批量重命名").OnClick(a.rename)
		m.Separator()
		for i, name := range actions {
			m.Item(name).OnClick(func() { a.action(i) })
		}
		m.Separator()
		m.Item("嵌入目录封面").OnClick(a.directoryArt)
		m.Item("还原封面").OnClick(func() { a.change(a.picked(), func(t *song) { t.Pic = "" }) })
	}).SelectedRowOverlay(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 5, W: 3, H: r.H - 10}, accent, 2)
	}).SelectMany(a.sel).DragSelect().Reorder(a.moveRows).RowHeight(38).OnActivate(func(t *song) {
		if !a.busy.Peek() && hit.t == t && hit.i >= 0 {
			edit.Set(hit)
		}
	})
	table.Rows.SelectionColor(accent.Alpha(.15)).SelectionTextColor(s.Palette.Text)
	table.Style(s.Width(s.Fill), s.Height(0), s.Grow(1))
}
func base(p string) string { return strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)) }
func wave(busy bool) {
	var start time.Time
	ui.Box().Style(s.Width(26), s.Height(30)).Draw(func(p *ui.Painter, r ui.Rect) {
		now := p.Now()
		if start.IsZero() {
			start = now
		}
		t := now.Sub(start).Seconds() * speed()
		motion := 0.0
		if speed() > 0 && !p.ReduceMotion() && (busy || t < 0.85) {
			motion = 1
			if !busy {
				motion = 1 - t/0.85
			}
			p.AnimationFrameRate(30)
		}
		for i, h := range []float64{8, 17, 25, 14, 9} {
			height := float32(h*(1-motion) + (14+10*math.Sin(t*10+float64(i)*1.5))*motion)
			p.Fill(ui.Rect{X: r.X + float32(i)*5.5, Y: r.Y + 15 - height/2, W: 3.8, H: height}, accent, 2)
		}
	})
}

func (a *app) toggle() {
	cfg.Dark = !a.dark.Peek()
	a.dark.Set(cfg.Dark)
	a.recolor()
	persist()
	if win != nil {
		if cfg.Dark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
	}
}
