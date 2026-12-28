package main

import (
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRenamePanel(t *testing.T) {
	old, path := cfg, settings
	defer func() { cfg, settings = old, path }()
	settings = filepath.Join(t.TempDir(), "prefs.json")
	cfg.Dark = true
	cfg.RenamePattern = "{标题}"
	w := ui.NewTester(view, 1080, 700)
	defer w.Close()
	a := current
	v := fields{"だって僕は", "星街すいせい", "星空", "", "2025", "01"}
	item := &song{Path: `C:\Users\Administrator\Music\アニメ\01.m4a`, Values: v, Original: v}
	if item.val(-3) != `C:\Users\Administrator\Music\アニメ` {
		t.Fatal(item.val(-3))
	}
	a.all.Set([]*song{item})
	a.sel.Replace(item)
	w.Frame()
	shot(w, "paths224")
	w.Click("重命名")
	shot(w, "rename224")
	waitText(t, w, "→    だって僕は.m4a")
	if err := w.Click(renamePresets[2]); err != nil {
		t.Fatal(err)
	}
	waitText(t, w, "01. だって僕は.m4a")
	r, ok := w.Find("{作曲}")
	if !ok {
		t.Fatal("missing field")
	}
	l, h := r.Center(), r.Center()
	l.X = r.X + 1
	h.X = r.X + r.W - 1
	w.Drag(l, h)
	w.Key(ui.Ctrl, ui.KeyC)
	if w.Clipboard() != "{作曲}" {
		t.Fatalf("copy %q", w.Clipboard())
	}
	w.Click("关闭")
	w.Advance(time.Second)
	if cfg.RenamePattern != "{标题}" {
		t.Fatal("cancel")
	}
	w.RightClickAt(ui.Point{X: 90, Y: 160})
	shot(w, "cover224")
	if strings.Count(strings.Join(w.Texts(), "|"), "移除封面") < 2 {
		t.Fatal("cover menu")
	}
	w.Click("移除封面")
	w.Frame()
	if item.Pic != "-" {
		t.Fatal("remove")
	}
	a.undo(false)
	if item.Pic != "" {
		t.Fatal("undo")
	}
	item.Path = wav(t)
	item.Stamp = stamp(item.Path)
	a.rename()
	w.Advance(time.Second)
	w.Click(renamePresets[2])
	w.Frame()
	w.Click("确认重命名")
	waitText(t, w, "重命名 1 首，跳过或失败 0 首")
	b, err := os.ReadFile(settings)
	var saved prefs
	if err != nil || json.Unmarshal(b, &saved) != nil || saved.RenamePattern != renamePresets[2] {
		t.Fatal(string(b))
	}
}
