package main

import (
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"path/filepath"
)

var maximized = ui.NewSignal(false)

const captionHeight = 40
const captionButtonWidth = 34
const captionInset = 8

func (a *app) caption() {
	ui.Row().Style(s.Width(s.Fill), s.Height(captionHeight), s.NoShrink(true), s.Align(s.Center), s.Background(s.Transparent), s.Padding(0, captionInset, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(0), s.Grow(1), s.Height(s.Fill), s.Align(s.Center), s.Padding(0, 0, 0, 14)).DragWindow().Children(func() {
			ui.Row().Style(s.Width(198), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Dynamic(func() { a.rev.Get(); wave(a.busy.Get()) })
				ui.Image(logo).Style(s.Width(30), s.Height(30))
				ui.Text("MeowTag").Style(s.FontWeight(s.Bold), scaledFont(19), s.TextColor(accent), themeFade)
				ui.Text("v1.6.1").Style(muted)
			})
			ui.Row().Style(s.Width(0), s.Grow(1), s.Justify(s.Center), s.Overflow(s.Clip)).Children(func() {
				ui.Text(func() string {
					a.rev.Get()
					if n := a.sel.Len(); n == 0 {
						return ""
					} else if n > 1 {
						return fmt.Sprintf("已选 %d 首音轨", n)
					}
					for _, v := range a.sel.Keys() {
						title := v.Values[0]
						if title == "" {
							title = filepath.Base(v.Path)
						}
						if v.Values[1] != "" {
							title += "  ·  " + v.Values[1]
						}
						return title
					}
					return ""
				}).Style(line, muted, themeFade)
			})
			ui.Box().Style(s.Width(212 - 3*captionButtonWidth - captionInset))
		})
		for i, label := range []string{"最小化", "最大化或还原", "关闭窗口"} {
			hover, pressed := s.Palette.Text.Alpha(.10), s.Palette.Text.Alpha(.17)
			if i == 2 {
				danger := s.Hex("#ef495a")
				hover, pressed = danger.Alpha(.22), danger.Alpha(.35)
			}
			el := ui.Button("").Label(label).Style(s.Width(captionButtonWidth), s.Height(30), s.Padding(0), s.BorderWidth(0), s.Radius(7), s.Background(s.Transparent), s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed)))
			if i == 1 {
				el.MaximizeButton()
			}
			el.OnClick(func() {
				if win == nil {
					return
				}
				switch i {
				case 0:
					win.Minimize()
				case 1:
					win.ToggleMaximize()
				case 2:
					win.Close()
				}
			})
			el.Children(func() {
				ui.Dynamic(func() {
					restore := i == 1 && maximized.Get()
					ui.Box().Style(s.Width(16), s.Height(16)).Draw(func(p *ui.Painter, r ui.Rect) {
						x, y := r.Center().X, r.Center().Y
						ink := s.Palette.Text
						switch i {
						case 0:
							p.Line(x-7, y, x+7, y, 1.2, ink)
						case 1:
							if restore {
								p.Line(x-2, y-6, x+6, y-6, 1, ink)
								p.Line(x+6, y-6, x+6, y+2, 1, ink)
								p.Border(ui.Rect{X: x - 5, Y: y - 3, W: 9, H: 9}, ink, 1, 1)
							} else {
								p.Border(ui.Rect{X: x - 6.5, Y: y - 6.5, W: 13, H: 13}, ink, 1.2, 2)
							}
						case 2:
							var cross ui.Path
							cross.MoveTo(x-6, y-6).LineTo(x+6, y+6)
							cross.MoveTo(x+6, y-6).LineTo(x-6, y+6)
							p.StrokePath(&cross, 1.3, ink)
						}
					})
				})
			})
		}
	})
}
