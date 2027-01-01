package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
)

// Removing list entries never calls the save/discard guard or file operations.
func (a *app) clearTracks(all bool) {
	if a.busy.Peek() || a.modal.Peek() {
		return
	}
	a.commit()
	items := a.all.Peek()
	if !all {
		items = a.picked()
	}
	if len(items) == 0 {
		return
	}
	drop := make(map[*song]bool, len(items))
	dirty := 0
	for _, t := range items {
		drop[t] = true
		if t.dirty() {
			dirty++
		}
	}
	remove := func() {
		if a.busy.Peek() {
			return
		}
		var keep []*song
		for _, t := range a.all.Peek() {
			if !drop[t] {
				keep = append(keep, t)
			}
		}
		prune := func(groups [][]snap) [][]snap {
			for i, g := range groups {
				groups[i] = slices.DeleteFunc(g, func(v snap) bool { return drop[v.t] })
			}
			return slices.DeleteFunc(groups, func(g []snap) bool { return len(g) == 0 })
		}
		a.history = prune(a.history)
		a.future = prune(a.future)
		a.sel.Clear()
		a.all.Set(keep)
		if all || len(keep) == 0 {
			a.q.Set("")
			a.group.Set("")
		}
		a.refresh()
		a.msg("已从列表移除 %d 首，本地文件未改动", len(drop))
	}
	if dirty == 0 {
		remove()
		return
	}
	a.pop(func() {
		a.title("从列表移除音轨")
		ui.Text(fmt.Sprintf("将从列表移除 %d 首，其中 %d 首有未保存的修改。继续会丢弃这些草稿，本地文件保持不变。", len(drop), dirty))
		ui.Row().Style(row).Children(func() {
			space()
			ui.Button("取消").OnClick(a.close)
			primaryAction("丢弃草稿并移除").OnClick(func() { a.close(); remove() })
		})
	})
}
