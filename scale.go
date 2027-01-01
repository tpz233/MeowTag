package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fontDIP = ui.NewSignal(float32(14))

func scaledFont(base float32) s.Attr {
	return s.Dynamic(func() s.Attr { return s.FontSize(base * fontDIP.Get() / 14) })
}

func (a *app) setPageZoom(percent int) {
	percent = max(75, min(125, percent))
	if cfg.PageZoom != percent {
		cfg.PageZoom = percent
		persist()
	}
	a.ctx.SetZoom(float32(percent) / 100)
}
func (a *app) setupScale() {
	cfg.FontSize = max(11, min(18, cfg.FontSize))
	fontDIP.Set(float32(cfg.FontSize))
	a.setPageZoom(cfg.PageZoom)
	var partial float64
	a.ctx.OnCtrlZoom(func(dy, scale float64) {
		steps := 1
		if scale > 0 {
			// Windows maps three high-resolution notches to a factor of two.
			partial += 3 * math.Log2(scale)
			steps = int(math.Trunc(partial + math.Copysign(1e-6, partial)))
			partial -= float64(steps)
		} else {
			partial = 0
			if dy > 0 {
				steps = -1
			}
		}
		if steps != 0 {
			a.setPageZoom(cfg.PageZoom + 5*steps)
		}
	})
	ui.Shortcut(ui.Ctrl, ui.Key0, func() { partial = 0; a.setPageZoom(100) })
}
