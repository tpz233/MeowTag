package main

import (
	"encoding/base64"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func BenchmarkPair(b *testing.B) {
	for _, size := range []int{24, 1000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			items := make([]*song, size)
			var text strings.Builder
			for i := range items {
				items[i] = &song{Path: fmt.Sprintf("%02d.样本.flac", i+1)}
				fmt.Fprintf(&text, "%d. 甲 - 歌曲%d\n", i+1, i)
			}
			b.ReportAllocs()
			for b.Loop() {
				parseTracks(items, text.String())
			}
		})
	}
}

func TestImportSelection(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	for _, dark := range []bool{true, false} {
		cfg.Dark = dark
		cfg.Auto = true
		cfg.Scheme = 0
		w := ui.NewTester(view, 1280, 800)
		a := current
		var items []*song
		for i := range 24 {
			items = append(items, &song{Path: fmt.Sprintf("%02d.城市漫游.flac", i+1)})
		}
		a.all.Set(items)
		a.sel.Replace(items...)
		w.Frame()
		a.tint = s.Hex("#fafafa")
		a.recolor()
		w.Click("文字导入")
		w.Advance(time.Second)
		r, _ := w.Find("识别并配对")
		w.ClickAt(ui.Point{X: r.Center().X, Y: r.Center().Y - 95})
		w.Type("1. 小北 - 雨后\n2. 云端电台 - 晚风\n3. 南山 - 山海\n4. 小岛 - 夜航\n5. 南山 - 林间")
		w.Click("识别并配对")
		waitText(t, w, "勾选所选")
		w.Advance(time.Second)
		row, ok := w.Find("02.城市漫游")
		if !ok {
			t.Fatal(w.Texts())
		}
		w.ClickAt(row.Center())
		name := "import-light"
		if dark {
			name = "import-dark"
		}
		shot(w, name)
		if dark {
			rr, gg, bb, _ := w.Image().At(int(row.X)+2, int(row.Center().Y)+22).RGBA()
			if max(rr, gg, bb) > 0x9900 {
				t.Fatal("selected row too bright", rr, gg, bb)
			}
		}
		w.Click("暂存勾选结果")
		w.Advance(time.Second)
		if items[1].Values[0] != "晚风" {
			t.Fatal(items[1].Values)
		}
		w.Close()
	}
}

func TestDiagnostic(t *testing.T) {
	w := ui.NewTester(view, 1280, 800)
	defer w.Close()
	a := current
	a.diagnoseFor(350 * time.Millisecond)
	waitText(t, w, "窗口内采样")
	if a.diagnosing || !strings.Contains(a.diagnosis.Peek(), "最大响应延迟") {
		t.Fatal(a.diagnosis.Peek())
	}
	w.Click("指南")
	w.Advance(time.Second)
	waitText(t, w, "诊断鼠标转圈")
}
func TestDirectoryAndRename(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	path := wav(t)
	items, n := scan([]string{path})
	if n != 0 || len(items) != 1 {
		t.Fatal(n)
	}
	if e := os.WriteFile(filepath.Join(filepath.Dir(path), "cover.png"), cat, 0600); e != nil {
		t.Fatal(e)
	}
	w := ui.NewTester(view, 1320, 830)
	defer w.Close()
	a := current
	a.all.Set(items)
	a.sel.Replace(items...)
	w.Frame()
	a.directoryArt()
	waitText(t, w, "已暂存")
	if items[0].Pic != base64.StdEncoding.EncodeToString(cat) {
		t.Fatal("cover")
	}
	a.undo(false)
	items[0].Values[0] = "样本"
	items[0].Original = items[0].Values
	w.Frame()
	w.Click("重命名")
	w.Advance(time.Second)
	w.Click("确认重命名")
	waitText(t, w, "重命名 1 首，跳过或失败 0 首")
	if items[0].Path == path || items[0].Stamp == "" {
		t.Fatal("rename")
	}
}
