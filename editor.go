package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var coverSlots = make(chan struct{}, 1)

func (a *app) editor() {
	ui.Row().Style(row).Children(func() {
		ui.Text("标签编辑").Style(heading)
		space()
		ui.Text(func() string { return fmt.Sprintf("选中 %d 首", a.sel.Len()) }).Style(muted)
	})
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Overflow(s.Scroll), s.Gap(8)).Children(func() {
		ui.Row().Style(row).Children(func() {
			size := func() float32 { return max(110, min(a.pane.Get(), a.ctx.Size().Get().Width-730)-142) }
			ui.Column().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(9), s.Overflow(s.Clip), s.Background(soft)).PopoverMenu(func(m *ui.Menu) {
				disabled := a.busy.Peek() || a.sel.PeekLen() == 0
				m.Item("替换封面").Disabled(disabled).OnClick(a.filePic)
				m.Item("导出封面").Disabled(disabled).OnClick(func() { a.action(5) })
				m.Item("移除封面").Disabled(disabled).OnClick(func() { a.action(3) })
			}).Children(a.art)
			ui.Column().Style(s.Gap(6), s.Width(106)).Children(func() {
				none := func() bool { return a.sel.Len() == 0 || a.busy.Get() }
				ui.Button("替换封面").Disabled(none).OnClick(a.filePic).Style(s.Width(s.Fill))
				ui.Button("移除封面").Disabled(none).OnClick(func() { a.action(3) }).Style(s.Width(s.Fill))
				ui.Button("歌词与扩展").Disabled(none).OnClick(a.extra).Style(s.Width(s.Fill))
			})
		})
		ui.Dynamic(func() {
			a.rev.Get()
			a.sel.Keys()
			a.rows.Get()
			items := a.picked()
			if len(items) == 1 {
				t := items[0]
				name := filepath.Base(t.Path)
				if t.Note != "" {
					name = t.Note
				}
				ui.Text(name).Style(muted, japanese(name), line, s.Width(s.Fill))
			} else if len(items) > 1 {
				ui.Text("多值留空保留原值，输入后批量应用").Style(muted)
			} else {
				ui.Text("空白拖选，拖行排序，Ctrl 追加，Shift 连选").Style(muted)
			}
			for i, k := range labels[:10] {
				val := ""
				mixed := false
				if len(items) > 0 {
					val = items[0].Values[i]
					for _, t := range items[1:] {
						if t.Values[i] != val {
							val = ""
							mixed = true
							break
						}
					}
				}
				ui.Row().Style(row, s.Width(224)).Children(func() {
					ui.Text(k).Style(muted, s.Width(65))
					v := ui.NewSignal(val)
					hint := ""
					if mixed {
						hint = "多值 · 保持原样"
					}
					done := false
					apply := func() {
						if done || v.Peek() == val {
							return
						}
						done = true
						a.change(items, func(t *song) { t.Values[i] = v.Peek() })
					}
					ui.TextInput(v).Placeholder(hint).OnSubmit(apply).OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEscape {
							v.Set(val)
							return true
						}
						return false
					}).OnFocus(func(f bool) {
						if f {
							a.pending = apply
						} else {
							a.pending = nil
							apply()
						}
					}).Disabled(func() bool { return a.busy.Get() || len(items) == 0 }).Style(input, japanese(val), s.Width(0), s.Grow(1))
				})
			}
		})
	})
	ui.Button("还原所选修改").Disabled(func() bool { return a.dirty.Get() == 0 || a.sel.Len() == 0 }).OnClick(func() { a.change(a.picked(), func(t *song) { t.Values = t.Original; t.Pic = "" }) }).Style(s.Width(224))
}
func (a *app) title(t string) {
	ui.Row().Style(row).Children(func() { ui.Text(t).Style(heading); space(); ui.Button("关闭").OnClick(a.close) })
}
func (a *app) guide() {
	a.pop(func() {
		a.title("MeowTag 1.6.0  ·  使用指南")
		for _, x := range []string{"01   添加文件夹会追加曲目，拖入音乐会替换列表。拖入图片可暂存封面。", "02   空白拖选，拖行排序，Ctrl 追加，Shift 连选，左侧修改共同字段。双击表格只修改当前行。", "03   Enter 确认，Esc 取消。Ctrl+X 或 Ctrl+Z 撤销，Ctrl+Y 反撤销。", "04   Ctrl+M 搜索。发送关键词到启用的来源，选候选后才会下载图片或歌词。", "05   Ctrl+S 保存所选，Ctrl+Shift+S 保存全部。已保存的修改不能撤销。", "06   写入前请备份重要文件并预留空间。多值使用空格、竖线、空格分隔。", "07   文字导入与分项应用先暂存，全部写入直接保存。WebP 和 BMP 封面转为 PNG。"} {
			ui.Text(x)
		}
		ui.Text(a.diagnosis).Style(muted)
		ui.Button("诊断鼠标转圈 · 30 秒").Disabled(a.diagnosing).OnClick(func() { a.close(); a.diagnose() })
	})
}

var timing = regexp.MustCompile("\\[\\d+:\\d+(?:[.:]\\d+)?\\]")

func (a *app) extra() {
	items := a.picked()
	if len(items) == 0 {
		return
	}
	a.pop(func() {
		a.title(fmt.Sprintf("歌词与自定义标签   ·   %d 首", len(items)))
		var v [2]*ui.Signal[string]
		var before [2]string
		for i := range 2 {
			x := items[0].Values[i+10]
			for _, t := range items {
				if t.Values[i+10] != x {
					x = ""
					break
				}
			}
			before[i] = x
			v[i] = ui.NewSignal(x)
		}
		ui.Text("内嵌歌词   /   混合值显示为空，未修改的字段保留原值").Style(muted)
		ui.TextArea(v[0]).Style(input, s.Height(156))
		modes := []string{"普通 LRC", "逐字 LRC", "增强 LRC", "TTML"}
		orders := []string{"保留声部", "原文 / 译文 / 音", "原文 / 音 / 译文"}
		mode, order := ui.NewSignal(modes[0]), ui.NewSignal(orders[0])
		hint := ui.NewSignal("转换按时间排序，缺少逐字时间时均分行时长，普通 LRC 会丢失逐字时间。")
		ui.Row().Style(row).Children(func() {
			ui.Button("导入").OnClick(func() {
				p := choose(false, false)
				if len(p) == 0 {
					return
				}
				b, e := os.ReadFile(p[0])
				if e != nil || !utf8.Valid(b) || len(b) > 2<<20 {
					hint.Set("请使用 2 MB 以内的 UTF-8 歌词文件")
					return
				}
				v[0].Set(strings.TrimPrefix(string(b), "\ufeff"))
			})
			ui.Button("另存").OnClick(func() {
				p := choose(true, false)
				if len(p) == 0 {
					return
				}
				ext := ".lrc"
				if strings.HasPrefix(strings.TrimSpace(v[0].Peek()), "<") {
					ext = ".ttml"
				}
				if e := unique(p[0], base(items[0].Path), ext, []byte(v[0].Peek())); e != nil {
					hint.Set(e.Error())
				} else {
					hint.Set("已另存至 " + p[0])
				}
			})
			ui.Select(mode, modes).Style(s.Width(124))
			ui.Select(order, orders).Style(s.Width(165))
			ui.Button("排序并转换").OnClick(func() {
				data, _ := json.Marshal([]any{slices.Index(modes, mode.Peek()), slices.Index(orders, order.Peek()), v[0].Peek()})
				var out string
				if e := call("convert", nil, string(data), &out); e != nil || out == "" {
					hint.Set("未能转换，请检查时间戳与格式")
					return
				}
				v[0].Set(out)
				hint.Set("已转换，请核对后暂存")
			})
		})
		ui.Text(hint).Style(muted, line)
		ui.Row().Style(row).Children(func() {
			ui.Button("去时间戳").OnClick(func() { v[0].Set(timing.ReplaceAllString(v[0].Peek(), "")) })
			ui.Button("去空行").OnClick(func() {
				var lines []string
				for _, l := range strings.Split(v[0].Peek(), "\n") {
					if strings.TrimSpace(l) != "" {
						lines = append(lines, strings.TrimSpace(l))
					}
				}
				v[0].Set(strings.Join(lines, "\n"))
			})
			ui.Button("清除所选歌词").OnClick(func() { a.change(items, func(t *song) { t.Values[10] = "" }); a.close() })
		})
		ui.Text("自定义字段   /   每行 KEY=值，修改将替换所选曲目的自定义字段集合").Style(muted)
		ui.TextArea(v[1]).Style(input, s.Height(100))
		ui.PrimaryButton("暂存修改").OnClick(func() {
			a.change(items, func(t *song) {
				for i := range 2 {
					if v[i].Peek() != before[i] {
						t.Values[10+i] = v[i].Peek()
					}
				}
			})
			a.close()
		})
	})
}

var actions = []string{"清空所有", "清空标签", "清空歌词", "清空封面", "导出歌词", "导出封面"}

func (a *app) action(i int) {
	if a.busy.Peek() {
		return
	}
	a.commit()
	items := a.picked()
	if len(items) == 0 {
		return
	}
	if i < 4 {
		a.change(items, func(t *song) {
			if i == 0 || i == 1 {
				lyrics := t.Values[10]
				t.Values = fields{}
				t.Values[10] = lyrics
			}
			if i == 0 || i == 2 {
				t.Values[10] = ""
			}
			if i == 0 || i == 3 {
				t.Pic = "-"
			}
		})
		return
	}
	p := choose(true, false)
	if len(p) == 0 {
		return
	}
	draft := make([]*song, len(items))
	for j, t := range items {
		draft[j] = &song{Path: t.Path, Pic: t.Pic, Values: fields{10: t.Values[10]}}
	}
	a.busy.Set(true)
	a.msg("正在%s，共 %d 首…", actions[i], len(draft))
	go func() {
		count := exportItems(draft, p[0], i == 5)
		a.ctx.Post(func() {
			a.busy.Set(false)
			a.msg("%s %d / %d 首，空内容或失败已跳过", actions[i], count, len(draft))
		})
	}()
}
func exportItems(items []*song, dir string, cover bool) int {
	count := 0
	for _, t := range items {
		ext := ".lrc"
		b := []byte(t.Values[10])
		if cover {
			x := t.Pic
			if x == "" {
				x = embedded(t.Path)
			}
			b, _ = base64.StdEncoding.DecodeString(x)
			ext = ".jpg"
			if len(b) > 0 && b[0] == 137 {
				ext = ".png"
			}
		} else if strings.HasPrefix(strings.TrimSpace(string(b)), "<") {
			ext = ".ttml"
		}
		if len(b) > 0 && unique(dir, base(t.Path), ext, b) == nil {
			count++
		}
	}
	return count
}

var invalid = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

var renamePresets = []string{"{艺术家} - {标题}", "{标题} - {艺术家}", "{音轨号}. {标题}", "{专辑} - {音轨号} - {标题}", "{标题}"}

const originalStem = -100

var renameIDs = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, originalStem, -2, -4, -5, -6, -7}

func renameField(id int) string {
	if id == originalStem {
		return "{原名}"
	}
	if id < 0 {
		return "{" + tech[-id] + "}"
	}
	return "{" + labels[id] + "}"
}

var renameLookup = func() map[string]int {
	m := make(map[string]int, len(renameIDs))
	for _, id := range renameIDs {
		m[renameField(id)] = id
	}
	return m
}()
var renameToken = regexp.MustCompile(`\{([^{}]+)\}`)

func nameFor(t *song, template string) string {
	r := renameToken.ReplaceAllStringFunc(template, func(token string) string {
		id, ok := renameLookup[token]
		if !ok {
			return token
		}
		if id == originalStem {
			return base(t.Path)
		}
		return t.val(id)
	})
	r = strings.Trim(invalid.ReplaceAllString(r, "_"), " .")
	if r == "" || r == "-" {
		return ""
	}
	return r + filepath.Ext(t.Path)
}
func (a *app) rename() {
	items := a.picked()
	if len(items) == 0 || !a.guard() {
		return
	}
	a.pop(func() {
		a.title("批量重命名")
		initial := cfg.RenamePattern
		if initial == "" {
			initial = renamePresets[0]
		}
		v := ui.NewSignal(initial)
		ui.TextInput(v).Style(input)
		ui.Row().Style(row).Children(func() {
			ui.Text("推荐方案").Style(muted)
			for _, preset := range renamePresets {
				ui.Button(preset).OnClick(func() { v.Set(preset) }).Style(s.Padding(6, 7), s.FontSize(12))
			}
		})
		ui.Column().Style(s.Background(soft), s.Radius(8), s.Padding(10, 12), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Text("可用字段   ·   选中后按 Ctrl+C 复制，粘贴到命名方案中").Style(muted)
			for group := range 2 {
				ui.Row().Style(row).Children(func() {
					for _, key := range renameIDs[group*8 : group*8+8] {
						ui.Text(renameField(key)).Selectable().Style(s.Width(0), s.Grow(1), s.FontSize(13), s.TextColor(s.Palette.Text))
					}
				})
			}
		})
		ui.Row().Style(row).Children(func() {
			ui.Text("文件名预览").Style(s.FontWeight(s.Bold))
			space()
			ui.Text("保留扩展名，同名跳过").Style(muted)
		})
		selection := ui.NewSet[*song]()
		ui.List(func() []*song { return items }, func(t *song) *song { return t }, func(t *song, _ ui.ListRow) {
			ui.Text(func() string { return filepath.Base(t.Path) + "    →    " + nameFor(t, v.Get()) }).Style(line)
		}).SelectMany(selection).DragSelect().RowHeight(32).Style(s.Height(min(300, a.ctx.Size().Get().Height-410)), s.Width(s.Fill))
		ui.Text("未选中预览行时处理全部，拖选后只重命名高亮行。").Style(muted)
		ui.PrimaryButton("确认重命名").OnClick(func() {
			pattern := v.Peek()
			var jobs []*song
			for _, t := range items {
				if selection.PeekLen() > 0 && !selection.PeekHas(t) {
					continue
				}
				if n := nameFor(t, pattern); n != "" && n != filepath.Base(t.Path) {
					t.NewName = n
					jobs = append(jobs, t)
				}
			}
			if len(jobs) == 0 {
				return
			}
			a.close()
			a.busy.Set(true)
			a.msg("正在重命名 %d 首…", len(jobs))
			go func() {
				var out []song
				e := call("rename", jobs, "", &out)
				a.ctx.Post(func() {
					a.busy.Set(false)
					if e != nil {
						a.msg("%v", e)
					} else {
						ok := 0
						for i, r := range out {
							if r.Note == "" {
								jobs[i].Path = r.Path
								jobs[i].Stamp = r.Stamp
								ok++
							} else {
								jobs[i].Note = r.Note
							}
						}
						if ok > 0 {
							cfg.RenamePattern = pattern
							persist()
						}
						a.msg("重命名 %d 首，跳过或失败 %d 首", ok, len(items)-ok)
						a.refresh()
					}
				})
			}()

		})
	})
}
