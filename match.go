package main

import (
	"bytes"
	"context"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image"
	"maps"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
)

var keys = strings.Fields("TITLE ARTIST ALBUM ALBUMARTIST DATE TRACKNUMBER DISCNUMBER GENRE COMPOSER COMMENT LYRICS")

type pairRow struct {
	T   *song
	V   map[string]string
	On  *ui.Signal[bool]
	Why string
}

func (a *app) pairView(rows []*pairRow, back func()) {
	// Keep neutral artwork from turning the entire import panel monochrome.
	th := a.ctx.Theme()
	ac := th.Accent
	if max(ac.R, ac.G, ac.B)-min(ac.R, ac.G, ac.B) < 28 {
		ac = s.Hex(shades[cfg.Scheme])
		if th.Dark {
			ac = ac.Mix(th.Text, .42)
		}
	}
	panel := th.WithAccent(ac)
	if contrast(ac) > .18 {
		panel.AccentText = s.Hex("#11202b")
	} else {
		panel.AccentText = s.Hex("#ffffff")
	}
	ui.Themed(panel).Style(s.Width(s.Fill), s.Gap(12), s.Background(surface)).Children(func() { a.pairList(rows, back) })
}
func (a *app) pairList(rows []*pairRow, back func()) {
	rev := ui.NewSignal(0)
	extra := ui.NewSignal(true)
	ui.Checkbox(extra, "同时写入下方所列附加字段（如日期、音轨号、碟号）")
	positions := map[*pairRow]int{}
	for i, r := range rows {
		positions[r] = i
	}
	ui.Row().Style(row, s.Padding(0, 10)).Children(func() {
		ui.Text("本地文件").Style(muted, s.Width(170))
		for _, n := range []string{"标题", "艺术家", "专辑"} {
			ui.Text(n).Style(muted, s.Width(0), s.Grow(1))
		}
		ui.Box().Style(s.Width(119))
	})
	selected := ui.NewSet[*pairRow]()
	ui.List(func() []*pairRow { return rows }, func(r *pairRow) *pairRow { return r }, func(r *pairRow, lr ui.ListRow) {
		ui.Column().Style(s.Width(s.Fill), s.Height(64), s.Padding(5, 10), s.Gap(3), s.Radius(8), s.Background(func() s.Color {
			if lr.Selected() {
				return accent.Alpha(.15)
			}
			return s.RGBA(0, 0, 0, 0)
		})).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if lr.Selected() {
				p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 8, W: 3, H: r.H - 16}, accent, 2)
			}
		}).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Box().Style(s.Width(17)).Children(func() { ui.Checkbox(r.On, "") })
				ui.Text(base(r.T.Path)).Style(line, japanese(base(r.T.Path)), s.TextColor(s.Palette.Text), s.Width(145))
				ui.Dynamic(func() {
					rev.Get()
					for _, k := range keys[:3] {
						v := ui.NewSignal(r.V[k])
						ui.TextInput(v).OnChange(func() { r.V[k] = v.Peek() }).Style(input, s.Width(0), s.Grow(1))
					}
				})
				for j, n := range []string{"↑", "↓"} {
					i := positions[r] + j*2 - 1
					ui.Button(n).Style(s.Width(34), s.Padding(4, 0), s.TextColor(s.Palette.Text), s.FontSize(16)).Disabled(i < 0 || i >= len(rows)).OnClick(func() {
						o := rows[i]
						r.V, o.V = o.V, r.V
						r.Why, o.Why = o.Why, r.Why
						on := r.On.Peek()
						r.On.Set(o.On.Peek())
						o.On.Set(on)
						rev.Set(rev.Peek() + 1)
					})
				}
				ui.Button("⇄").Style(s.Width(35), s.Padding(4, 0), s.TextColor(s.Palette.Text), s.FontSize(16)).OnClick(func() { r.V["TITLE"], r.V["ARTIST"] = r.V["ARTIST"], r.V["TITLE"]; rev.Set(rev.Peek() + 1) })
			})
			ui.Text(func() string {
				rev.Get()
				var details []string
				for k, v := range r.V {
					if !slices.Contains(keys[:3], k) && v != "" {
						details = append(details, k+"="+v)
					}
				}
				sort.Strings(details)
				return r.Why + "     " + strings.Join(details, "   ")
			}).Style(muted, line, s.Width(s.Fill))
		})
	}).SelectMany(selected).SelectionColor(s.RGBA(0, 0, 0, 0)).SelectionTextColor(s.Palette.Text).DragSelect().RowHeight(66).Style(s.Width(s.Fill), s.Height(310))
	ui.Row().Style(row).Children(func() {
		ui.Button("返回").OnClick(back)
		ui.Button("全选").OnClick(func() {
			for _, r := range rows {
				r.On.Set(true)
			}
		})
		ui.Button("全不选").OnClick(func() {
			for _, r := range rows {
				r.On.Set(false)
			}
		})
		ui.Button("勾选所选").OnClick(func() {
			for _, r := range selected.Keys() {
				r.On.Set(true)
			}
		})
		ui.Button("取消所选").OnClick(func() {
			for _, r := range selected.Keys() {
				r.On.Set(false)
			}
		})
		ui.Text("空值保留").Style(muted)
		space()
		ui.PrimaryButton("暂存勾选结果").OnClick(func() {
			changes := map[*song]map[string]string{}
			var items []*song
			for _, r := range rows {
				if r.On.Peek() {
					items = append(items, r.T)
					changes[r.T] = r.V
				}
			}
			a.change(items, func(t *song) {
				m := maps.Clone(changes[t])
				if !extra.Peek() {
					for k := range m {
						if !slices.Contains(keys[:3], k) {
							delete(m, k)
						}
					}
				}
				for i, k := range keys {
					if m[k] != "" {
						t.Values[i] = m[k]
					}
					delete(m, k)
				}
				for k, v := range m {
					if v != "" {
						lines := strings.Split(t.Values[11], "\n")
						found := false
						for j, l := range lines {
							key, _, _ := strings.Cut(l, "=")
							if strings.EqualFold(key, k) {
								lines[j] = k + "=" + v
								found = true
							}
						}
						if !found {
							lines = append(lines, k+"="+v)
						}
						t.Values[11] = strings.TrimSpace(strings.Join(lines, "\n"))
					}
				}
			})
			a.close()
		})
	})
}
func uiWidth(w float32) s.Attr { return s.Width(w) }
func (a *app) importText() {
	items := a.picked()
	if len(items) == 0 {
		return
	}
	a.pop(func() {
		a.title("文字导入")
		v := ui.NewSignal("")
		stage := ui.NewSignal(false)
		status := ui.NewSignal("粘贴曲目表、Markdown 表格或多行署名，按原版规则识别。")
		var rows []*pairRow
		ui.Text(status).Style(muted, line)
		ui.Dynamic(func() {
			if stage.Get() {
				a.pairView(rows, func() { stage.Set(false) })
				return
			}
			working := ui.NewSignal(false)
			ctx, cancel := context.WithCancel(context.Background())
			ui.OnCleanup(cancel)
			ui.TextArea(v).Disabled(working.Get).Style(input, s.Height(320))
			ui.PrimaryButton("识别并配对").Disabled(working.Get).OnClick(func() {
				working.Set(true)
				status.Set("正在识别曲目并配对…")
				text := v.Peek()
				snapshot := make([]*song, len(items))
				for i, t := range items {
					snapshot[i] = &song{Path: t.Path, Values: fields{0: t.Values[0], 5: t.Values[5], 6: t.Values[6]}}
				}
				go func() {
					out := parseTracks(snapshot, text)
					if ctx.Err() != nil {
						return
					}
					a.ctx.Post(func() {
						if ctx.Err() != nil {
							return
						}
						rows = nil
						for i, x := range out {
							if i >= len(items) {
								break
							}
							m := map[string]string{}
							for k, y := range x[0].(map[string]any) {
								m[k] = fmt.Sprint(y)
							}
							rows = append(rows, &pairRow{items[i], m, ui.NewSignal(len(m) > 0), fmt.Sprint(x[1])})
						}
						status.Set(fmt.Sprintf("共 %d 个本地文件，多余曲目 %d 条。请逐行核对。", len(items), len(out)-len(rows)))
						stage.Set(true)
					})
				}()
			})
		})
	})
}
func (a *app) online(mode string, instant bool) {
	if mode != "封面" {
		a.matchWindow(mode, instant)
		return
	}
	items := a.picked()
	if len(items) == 0 {
		return
	}
	a.pop(func() {
		a.title(fmt.Sprintf("在线匹配    /    %d 首", len(items)))
		ctx, cancel := context.WithCancel(context.Background())
		ui.OnCleanup(cancel)
		options := []string{"全部来源"}
		for i, n := range sources {
			if cfg.Enabled[i] {
				options = append(options, n)
			}
		}
		src := ui.NewSignal(options[0])
		kind := ui.NewSignal(mode)
		q := ui.NewSignal("")
		status := ui.NewSignal("搜索会发送关键词。选择候选预览，再暂存到本地。")
		busy := ui.NewSignal(false)
		idx := ui.NewSignal(0)
		data := ui.NewSignalFunc([]*result{}, nil)
		pick := ui.NewSignal[*result](nil)
		img := ui.NewSignal[*ui.Bitmap](nil)
		pic := ui.NewSignal("")
		lrc := ui.NewSignal("")
		album := ui.NewSignal(false)
		var paired []*pairRow
		keyword := func() {
			t := items[idx.Peek()]
			v := t.Values[0]
			if kind.Peek() == "封面" && t.Values[2] != "" {
				v = t.Values[2]
			}
			if v == "" {
				v = base(t.Path)
			}
			q.Set(strings.TrimSpace(v + " " + t.Values[1]))
			data.Set(nil)
			pick.Set(nil)
			img.Set(nil)
			pic.Set("")
			lrc.Set("")
		}
		keyword()
		active := func() []int {
			var ids []int
			for i, n := range sources {
				if cfg.Enabled[i] && (src.Peek() == options[0] || src.Peek() == n) && (kind.Peek() != "歌词" || i <= 3) {
					ids = append(ids, i)
				}
			}
			return ids
		}
		var failed []int
		var last string
		retry := ui.NewSignal(false)
		runSearch := func(again bool) {
			if busy.Peek() || strings.TrimSpace(q.Peek()) == "" {
				return
			}
			ids := active()
			if len(ids) == 0 {
				status.Set("没有可用来源，请调整来源或类型")
				return
			}
			text := q.Peek()
			if kind.Peek() == "封面" && strings.HasPrefix(strings.TrimSpace(text), "https://") {
				data.Set([]*result{{Title: "链接图片", Source: "HTTPS", Cover: strings.TrimSpace(text)}})
				pick.Set(nil)
				img.Set(nil)
				pic.Set("")
				retry.Set(false)
				status.Set("选择链接图片以下载预览")
				return
			}
			query := text + "|" + src.Peek() + "|" + kind.Peek()
			if again && query != last {
				status.Set("关键词、类型或来源已变化，请重新搜索")
				return
			}
			if again {
				ids = failed
			}
			failed = nil
			last = query
			retry.Set(false)
			v := items[idx.Peek()].Values
			busy.Set(true)
			status.Set("正在搜索…")
			if !again {
				data.Set(nil)
			}
			pick.Set(nil)
			img.Set(nil)
			pic.Set("")
			lrc.Set("")
			var wg sync.WaitGroup
			var failures []string
			total := len(data.Peek())
			for _, id := range ids {
				wg.Add(1)
				go func() {
					defer wg.Done()
					rs, e := search(ctx, id, text)
					rank(rs, v)
					a.ctx.Post(func() {
						if ctx.Err() != nil {
							return
						}
						if e != nil {
							failed = append(failed, id)
							retry.Set(true)
							failures = append(failures, sources[id]+" "+e.Error())
						}
						b := append([]*result{}, data.Peek()...)
						for j := range rs {
							b = append(b, &rs[j])
						}
						total += len(rs)
						if kind.Peek() == "封面" {
							b = slices.DeleteFunc(b, func(r *result) bool { return r.Cover == "" })
						}
						data.Set(b)
						total = len(b)
						status.Set(fmt.Sprintf("%d 条候选   %s", total, strings.Join(failures, " · ")))
					})
				}()
			}
			go func() { wg.Wait(); a.ctx.Post(func() { busy.Set(false) }) }()
		}
		start := func() { runSearch(false) }
		size := ui.NewSignal("")
		var ticket int
		preview := func(r *result) {
			ticket++
			id := ticket
			pick.Set(r)
			size.Set("")
			pic.Set("")
			img.Set(nil)
			lrc.Set("")
			k := kind.Peek()
			if k != "歌词" && r.Cover == "" {
				status.Set("该结果没有封面")
				return
			}
			go func() {
				var x string
				var e error
				var b *ui.Bitmap
				var info string
				if k == "歌词" {
					x, e = lyrics(ctx, *r)
				} else {
					var raw []byte
					raw, e = fetch(ctx, r.Cover)
					if e == nil {
						x, e = picture(raw)
						if e == nil {
							b = bitmap(x)
							c, _, _ := image.DecodeConfig(bytes.NewReader(raw))
							info = fmt.Sprintf("%d × %d   ·   %.1f MB", c.Width, c.Height, float64(len(raw))/(1<<20))
						}
					}
				}
				a.ctx.Post(func() {
					if id != ticket || r != pick.Peek() || ctx.Err() != nil {
						return
					}
					if e != nil || x == "" {
						status.Set("预览不可用 " + fmt.Sprint(e))
						return
					}
					if k == "歌词" {
						lrc.Set(x)
					} else {
						pic.Set(x)
						img.Set(b)
						size.Set(info)
					}
				})
			}()
		}
		ui.Dynamic(func() {
			if album.Get() {
				a.pairView(paired, func() { album.Set(false) })
				return
			}
			ui.Row().Style(row).Children(func() {
				ui.Select(kind, []string{"标签", "封面", "歌词"}).OnChange(keyword).Disabled(busy.Get).Style(s.Width(92))
				ui.Select(src, options).Disabled(busy.Get).Style(s.Width(133))
				ui.TextInput(q).OnSubmit(start).Style(input, s.Width(0), s.Grow(1))
				ui.PrimaryButton("搜索").OnClick(start).Disabled(busy.Get)

			})
			ui.Row().Style(row).Children(func() {
				ui.Dynamic(func() {
					if busy.Get() {
						ui.Spinner()
					}
				})
				ui.Text(status).Style(muted, line, s.Width(0), s.Grow(1))
				ui.Dynamic(func() {
					if retry.Get() && !busy.Get() {
						ui.Button("重试失败来源").OnClick(func() { runSearch(true) })
					}
				})
			})
			ui.Row().Style(row, s.Height(302)).Children(func() {
				artSel := ui.NewSet[*result]()
				ui.Effect(func() {
					picked := artSel.Keys()
					if len(picked) == 1 && picked[0] != pick.Peek() {
						preview(picked[0])
					}
				})
				ui.List(data, func(r *result) *result { return r }, func(r *result, _ ui.ListRow) {
					ui.Column().Style(s.Width(s.Fill), s.Padding(5, 8), s.Gap(3), s.Radius(6), s.Background(func() s.Color {
						if artSel.Has(r) {
							return s.Palette.SurfacePressed
						}
						if pick.Get() == r {
							return soft
						}
						return surface
					}), s.Hover(s.Background(soft))).Children(func() {
						ui.Text(r.Title+"   ·   "+r.Artist).Style(line, s.FontWeight(s.Semibold))
						ui.Text(r.Source+"    "+r.Album).Style(line, muted)
					})
				}).SelectMany(artSel).DragSelect().OnActivate(preview).RowHeight(54).Style(s.Width(0), s.Grow(1), s.Height(s.Fill))
				ui.Column().Style(s.Width(270), s.Height(s.Fill), s.Background(soft), s.Align(s.Center), s.Justify(s.Center), s.Radius(10), s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						r := pick.Get()
						if r == nil {
							ui.Image(logo).Style(s.Width(76), s.Height(76), motion())
							ui.Text("选择左侧候选").Style(muted)
							if kind.Get() == "封面" {
								ui.Text("也可搜索 HTTPS 图片链接").Style(muted)
							}
							return
						}
						if kind.Get() == "歌词" {
							ui.TextArea(lrc).Style(input, s.Height(260))
							return
						}
						if b := img.Get(); b != nil {
							ui.Image(b).Style(s.Width(198), s.Height(198), motion())
							ui.Text(size).Style(muted)
						}
						ui.Text(r.Title).Style(line)
						ui.Text(r.Album+"    "+r.Date).Style(muted, line)
					})
				})
			})
			ui.Row().Style(row).Children(func() {
				ui.Button("上一首").Disabled(func() bool { return busy.Get() || idx.Get() == 0 }).OnClick(func() { idx.Set(idx.Peek() - 1); keyword() })
				ui.Text(func() string {
					return fmt.Sprintf("%d / %d   %s", idx.Get()+1, len(items), base(items[idx.Get()].Path))
				}).Style(line, s.Width(155))
				ui.Button("下一首").Disabled(func() bool { return busy.Get() || idx.Get()+1 >= len(items) }).OnClick(func() { idx.Set(idx.Peek() + 1); keyword() })
				space()
				ui.Button("整专配对").Disabled(func() bool { return pick.Get() == nil || pick.Get().Source != "iTunes" || busy.Get() }).OnClick(func() {
					id := pick.Peek().ID
					busy.Set(true)
					go func() {
						x, e := api(ctx, "https://itunes.apple.com/lookup?id="+url.QueryEscape(id)+"&entity=song")
						a.ctx.Post(func() {
							busy.Set(false)
							if e != nil {
								status.Set(e.Error())
								return
							}
							var songs []obj
							for _, v := range list(x, "results") {
								if str(v, "trackName") != "" {
									songs = append(songs, v.(obj))
								}
							}
							paired = nil
							for _, t := range items {
								if len(songs) == 0 {
									break
								}
								j := 0
								for n, v := range songs {
									if strings.EqualFold(str(v, "trackName"), t.Values[0]) || str(v, "trackNumber") == t.Values[5] && str(v, "discNumber") == t.Values[6] {
										j = n
										break
									}
								}
								v := songs[j]
								songs = append(songs[:j], songs[j+1:]...)
								paired = append(paired, &pairRow{t, map[string]string{"TITLE": str(v, "trackName"), "ARTIST": str(v, "artistName"), "ALBUM": str(v, "collectionName"), "TRACKNUMBER": str(v, "trackNumber"), "DISCNUMBER": str(v, "discNumber")}, ui.NewSignal(true), "专辑"})
							}
							if len(paired) > 0 {
								album.Set(true)
							} else {
								status.Set("没有曲目")
							}
						})
					}()
				})
				ui.Button("封面应用全部").Disabled(func() bool { return pic.Get() == "" }).OnClick(func() { a.change(items, func(t *song) { t.Pic = pic.Peek() }); a.close() })
				ui.PrimaryButton(func() string { return "暂存" + kind.Get() }).Disabled(func() bool {
					return pick.Get() == nil || kind.Get() == "封面" && pic.Get() == "" || kind.Get() == "歌词" && lrc.Get() == ""
				}).OnClick(func() {
					r := pick.Peek()
					a.change([]*song{items[idx.Peek()]}, func(t *song) {
						switch kind.Peek() {
						case "歌词":
							t.Values[10] = lrc.Peek()
						case "封面":
							t.Pic = pic.Peek()
						default:
							for i, v := range []string{r.Title, r.Artist, r.Album, "", r.Date} {
								if v != "" {
									t.Values[i] = v
								}
							}
						}
					})
					status.Set("已暂存，可继续下一首。关闭后保存。")
				})
			})
		})
		if instant {
			start()
		}
	})
}
