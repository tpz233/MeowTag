package main

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

var rx = regexp.MustCompile
var discLine = rx("(?i)^(?:disc|disk|cd)\\s*[:：#-]?\\s*(\\d+)$")
var trackLine = rx("(?i)^(?:tr(?:ack)?\\.?\\s*)?(\\d{1,3})(?:\\s*[.．、:：)）-]\\s*|\\s+|$)(.*)$")
var endTime = rx("(?:^|\\s+|[(（【\\[])\\s*(?:\\d+:)?\\d{1,3}[:：][0-5]\\d\\s*[)）】\\]]?$")
var dash = rx("\\s+[-–—－]\\s+")
var prefixNum = rx("^([0-9]{1,3})(?:[^\\pL\\pN]+|$)")
var nameSeparator = rx("\\s{2,}|\\s+/\\s+")
var tabularNumber = rx("(?m)^\\s*[0-9]+\\s{2,}")
var listMarker = rx("^(?:[-*•]\\s+|#+\\s+)")
var bracketNumber = rx("^【[0-9]+】\\s*")
var fileNumber = rx("^[0-9]{1,3}[^\\pL\\pN]+")
var aliasCleaner = strings.NewReplacer(" ", "", ".", "", "_", "", "*", "")
var aliases = func() map[string]string {
	a := map[string]string{}
	for i, k := range keys {
		a[strings.ToLower(k)] = k
		a[labels[i]] = k
	}
	for k, v := range map[string]string{"TITLE": "曲名 歌名 歌曲 tracktitle 曲目", "TRACKNUMBER": "no # tr track 编号 序号 曲序 曲目编号", "DISCNUMBER": "disc cd disk 碟 cd号", "ALBUM": "专辑名 アルバム", "ARTIST": "vocal vocals singer 歌手 演唱 歌唱 歌", "COMPOSER": "music 作曲者", "MIXER": "mixer 混音 mix mixing", "DATE": "year 年份 发行日期", "LYRICIST": "lyricist lyrics 作词 作詞", "ARRANGER": "arranger 编曲 arrange 編曲", "COMMENT": "注释 备注"} {
		for _, x := range strings.Fields(v) {
			a[x] = k
		}
	}
	return a
}()

func alias(x string) string {
	return aliases[strings.ToLower(aliasCleaner.Replace(strings.TrimSpace(x)))]
}
func normalized(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func num(s string) string {
	n, e := strconv.Atoi(strings.TrimSpace(strings.Split(s, "/")[0]))
	if e != nil || n < 0 {
		return ""
	}
	return strconv.Itoa(n)
}
func splitName(s string) (string, string) {
	s = strings.TrimSpace(endTime.ReplaceAllString(s, ""))
	if x := dash.Split(s, 2); len(x) == 2 {
		return x[1], x[0]
	}
	if x := nameSeparator.Split(s, 2); len(x) == 2 {
		return x[0], x[1]
	}
	return s, ""
}
func parseTracks(items []*song, text string) [][]any {
	var rows []map[string]string
	common := map[string]string{}
	var current map[string]string
	var header []string
	pending := ""
	tabular := tabularNumber.MatchString(text)
	seen := map[string]bool{}
	lines := strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n")
	for i, l := range lines {
		l = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(strings.ReplaceAll(l, "**", "")), "\\"))
		l = listMarker.ReplaceAllString(l, "")
		if l == "" || strings.Contains(l, "://") || strings.Trim(l, "| :-–\t") == "" {
			continue
		}
		if d := discLine.FindStringSubmatch(l); d != nil {
			common["DISCNUMBER"] = num(d[1])
			current = nil
			pending = ""
			header = nil
			continue
		}
		if strings.EqualFold(strings.ReplaceAll(l, " ", ""), "tracklist") {
			current = nil
			header = nil
			continue
		}
		if pos := strings.IndexAny(l, ":："); pos > 0 {
			if k := alias(l[:pos]); k != "" {
				dst := current
				if current == nil || k == "DISCNUMBER" {
					dst = common
				}
				dst[k] = strings.TrimSpace(strings.TrimLeft(l[pos:], ":："))
				continue
			}
		}
		if pending != "" {
			if trackLine.FindStringSubmatch(l) == nil {
				if strings.Contains(l, "|") {
					l = pending + "|" + strings.TrimLeft(l, "|")
				} else {
					l = pending + ". " + l
				}
			}
			pending = ""
		}
		r := maps.Clone(common)
		if strings.ContainsAny(l, "|\t") {
			cells := strings.Split(strings.ReplaceAll(strings.Trim(l, "|"), "\t", "|"), "|")
			h := make([]string, len(cells))
			title := false
			for j, c := range cells {
				cells[j] = strings.TrimSpace(c)
				h[j] = alias(c)
				title = title || h[j] == "TITLE"
			}
			if title && len(cells) > 1 {
				header = h
				continue
			}
			if len(header) > 0 {
				for j, k := range header {
					if j < len(cells) && k != "" && cells[j] != "" {
						r[k] = cells[j]
					}
				}
			} else if len(cells) >= 2 {
				r["TRACKNUMBER"] = strings.TrimRight(cells[0], ".、")
				if len(cells) > 2 && endTime.ReplaceAllString(cells[2], "") != "" {
					r["TITLE"] = cells[1]
					r["ARTIST"] = cells[2]
				} else {
					r["TITLE"], r["ARTIST"] = splitName(cells[1])
				}
			}
		} else if x := trackLine.FindStringSubmatch(l); x != nil {
			if x[2] == "" {
				pending = x[1]
				continue
			}
			r["TRACKNUMBER"] = x[1]
			title := strings.TrimSpace(endTime.ReplaceAllString(x[2], ""))
			title = bracketNumber.ReplaceAllString(title, "")
			credit := false
			if i+1 < len(lines) {
				label, _, ok := strings.Cut(strings.ReplaceAll(strings.TrimSpace(lines[i+1]), "：", ":"), ":")
				credit = ok && slices.Contains([]string{"ARTIST", "COMPOSER", "MIXER", "LYRICIST", "ARRANGER"}, alias(label))
			}
			if credit || strings.Contains(x[2], "【") {
				r["TITLE"] = title
			} else {
				r["TITLE"], r["ARTIST"] = splitName(title)
				if tabular && r["ARTIST"] == "" {
					pos := strings.LastIndex(title, " ")
					if pos > 0 {
						r["TITLE"], r["ARTIST"] = title[:pos], title[pos+1:]
					}
				}
			}
			if r["ARTIST"] == "" {
				r["ARTIST"] = common["ARTIST"]
			}
		} else {
			if i == 0 && len(lines) > 1 {
				common["ALBUM"] = l
			}
			continue
		}
		for _, k := range []string{"TITLE", "ARTIST"} {
			r[k] = strings.TrimSpace(endTime.ReplaceAllString(r[k], ""))
		}
		if r["TITLE"] == "" {
			continue
		}
		for _, k := range []string{"TRACKNUMBER", "DISCNUMBER"} {
			if v := num(r[k]); v != "" {
				r[k] = v
			} else {
				delete(r, k)
			}
		}
		id := strings.Join([]string{r["TITLE"], r["ARTIST"], r["ALBUM"], r["TRACKNUMBER"], r["DISCNUMBER"]}, "\x00")
		if seen[id] && r["TRACKNUMBER"] != "" {
			continue
		}
		seen[id] = true
		current = r
		rows = append(rows, r)
	}
	slots := make([][]any, len(items))
	used := make([]bool, len(rows))
	set := func(i, j int, why string) {
		v := map[string]any{}
		if j >= 0 {
			used[j] = true
			for k, x := range rows[j] {
				if x != "" {
					v[k] = x
				}
			}
		}
		slots[i] = []any{v, why}
	}
	offset := len(items) > 0 && len(items) == len(rows)
	hints := []int{}
	for i, r := range rows {
		if r["TRACKNUMBER"] != strconv.Itoa(i) {
			offset = false
		}
	}
	for _, t := range items {
		n := num(t.Values[5])
		if n == "" {
			if x := prefixNum.FindStringSubmatch(base(t.Path)); x != nil {
				n = num(x[1])
			}
		}
		v, e := strconv.Atoi(n)
		if e != nil {
			offset = false
		}
		hints = append(hints, v)
	}
	slices.Sort(hints)
	for i, n := range hints {
		if n != i+1 {
			offset = false
		}
	}
	for mode, why := range []string{"标题", "文件名", "碟号+音轨", "音轨号", "文件编号"} {
		index := map[string][]int{}
		for j, r := range rows {
			if used[j] {
				continue
			}
			v := r["TRACKNUMBER"]
			if mode < 2 {
				v = normalized(r["TITLE"])
			} else if mode == 2 {
				if r["DISCNUMBER"] == "" || v == "" {
					continue
				}
				v = r["DISCNUMBER"] + "/" + v
			}
			if v != "" {
				index[v] = append(index[v], j)
			}
		}
		for i, t := range items {
			if slots[i] != nil {
				continue
			}
			v := num(t.Values[5])
			stem := base(filepath.Base(t.Path))
			switch mode {
			case 0:
				v = normalized(t.Values[0])
			case 1:
				v = normalized(fileNumber.ReplaceAllString(stem, ""))
			case 2:
				if offset && v != "" {
					n, _ := strconv.Atoi(v)
					v = strconv.Itoa(n - 1)
				}
				v = num(t.Values[6]) + "/" + v
			case 3:
				if offset && v != "" {
					n, _ := strconv.Atoi(v)
					v = strconv.Itoa(n - 1)
				}
			case 4:
				if x := prefixNum.FindStringSubmatch(stem); x != nil {
					v = num(x[1])
					if offset && num(t.Values[5]) == "" {
						n, _ := strconv.Atoi(v)
						v = strconv.Itoa(n - 1)
					}
				} else {
					continue
				}
			}
			if ids := index[v]; len(ids) > 0 && (mode >= 2 || len(ids) == 1) {
				set(i, ids[0], why)
				index[v] = ids[1:]
			}
		}
	}
	j := 0
	for i := range items {
		if slots[i] != nil {
			continue
		}
		for j < len(rows) && used[j] {
			j++
		}
		if j < len(rows) {
			set(i, j, "列表顺序")
		} else {
			set(i, -1, "未配对")
		}
	}
	for j := range rows {
		if !used[j] {
			slots = append(slots, nil)
			set(len(slots)-1, j, "多余曲目")
		}
	}
	return slots
}
