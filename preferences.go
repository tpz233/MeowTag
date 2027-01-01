package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"sync"
	"unicode"
)

var jpFont = sync.OnceValue(func() string {
	families := ui.FontFamilies()
	for _, name := range []string{"Meiryo", "メイリオ", "BIZ UDGothic", "Yu Gothic", "游ゴシック"} {
		for _, f := range families {
			if strings.EqualFold(f.Name, name) {
				return f.Name
			}
		}
	}
	return ""
})

func japanese(text string) s.Attr {
	// Some Japanese fonts draw U+005C as a yen sign. Use a Windows UI
	// font for path separators and let DirectWrite fall back for kana.
	if strings.ContainsRune(text, '\\') {
		return s.Font("Segoe UI")
	}
	if strings.IndexFunc(text, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana) }) >= 0 {
		if family := jpFont(); family != "" {
			return s.Font(family)
		}
	}
	return s.Of()
}
func choices(enabled [6]bool, k int) []string {
	out := []string{"全部来源", "不匹配"}
	for j, n := range sources {
		if enabled[j] && (k != 1 || j < 4) {
			out = append(out, n)
		}
	}
	return out
}
func (p prefs) source(i, k int) string {
	v := p.Defaults[i][k]
	if slices.Contains(choices(p.Enabled, k), v) {
		return v
	}
	return "全部来源"
}
func (a *app) sources() {
	a.pop(func() {
		draft := cfg
		enabled := ui.NewSignal(cfg.Enabled)
		ui.Text("匹配设置").Style(heading)
		ui.Text("分别设置两种匹配方式的默认来源。搜索时仅向启用的服务发送关键词。").Style(muted)
		ui.Row().Style(row).Children(func() {
			for _, label := range []string{"默认来源", "歌曲信息", "歌词", "封面"} {
				ui.Text(label).Style(muted, s.Width(175))
			}
		})
		var selects [2][3]*ui.Signal[string]
		for i, name := range []string{"一键匹配", "匹配"} {
			ui.Row().Style(row).Children(func() {
				ui.Text(name).Style(s.Width(175))
				for k := range 3 {
					v := ui.NewSignal(draft.source(i, k))
					selects[i][k] = v
					options := ui.NewMemoFunc(func() []string { return choices(enabled.Get(), k) }, nil)
					ui.Select(v, options).Style(s.Width(175))
				}
			})
		}
		ui.Text("启用搜索来源").Style(heading, s.Padding(10, 0))
		ui.Text("取消勾选后，该来源将从下拉列表移除。歌词支持前四项。").Style(muted)
		for r := range 2 {
			ui.Row().Style(row).Children(func() {
				for col := range 3 {
					j := r*3 + col
					on := ui.NewSignal(draft.Enabled[j])
					ui.Checkbox(on, sources[j]).Style(s.Width(228)).OnChange(func() {
						draft.Enabled[j] = on.Peek()
						enabled.Set(draft.Enabled)
						for i, group := range selects {
							for k, v := range group {
								draft.Defaults[i][k] = v.Peek()
								v.Set(draft.source(i, k))
							}
						}
					})
				}
			})
		}
		ui.Row().Style(row, s.Padding(10, 0)).Children(func() {
			space()
			ui.Button("取消").OnClick(a.close)
			primaryAction("保存设置").OnClick(func() {
				for i, group := range selects {
					for k, v := range group {
						draft.Defaults[i][k] = v.Peek()
					}
				}
				cfg.Enabled = draft.Enabled
				cfg.Defaults = draft.Defaults
				persist()
				a.close()
			})
		})
	})
}
