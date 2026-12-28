package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"
)

type timed struct {
	start, end int
	text, role string
	words      []timed
}

var stamps = rx("^\\[(\\d+:\\d+(?:[.:]\\d+)?)\\]")
var head = rx("^\\[(\\d+),(\\d+)\\]")
var syl = rx("\\((\\d+),(\\d+)(?:,\\d+)?\\)")
var enh = rx("<(\\d+:\\d+(?:[.:]\\d+)?)>")

func millis(x string) int {
	if strings.HasSuffix(x, "ms") {
		n, _ := strconv.Atoi(strings.TrimSuffix(x, "ms"))
		return n
	}
	v := 0.
	for _, s := range strings.Split(strings.TrimSuffix(x, "s"), ":") {
		n, _ := strconv.ParseFloat(s, 64)
		v = 60*v + n
	}
	return int(v*1000 + .5)
}
func timecode(x int) string { return fmt.Sprintf("%02d:%02d.%03d", x/60000, x/1000%60, x%1000) }
func parseXML(text string) ([]timed, error) {
	d := xml.NewDecoder(strings.NewReader(text))
	var rows []timed
	var p, w *timed
	for {
		t, e := d.Token()
		if e != nil {
			if e.Error() == "EOF" {
				break
			}
			return nil, e
		}
		switch x := t.(type) {
		case xml.StartElement:
			a := map[string]string{}
			for _, v := range x.Attr {
				a[v.Name.Local] = v.Value
			}
			l := &timed{start: millis(a["begin"]), end: millis(a["end"]), role: a["role"]}
			if l.end == 0 {
				l.end = l.start + millis(a["dur"])
			}
			if x.Name.Local == "p" {
				p = l
			} else if x.Name.Local == "span" && p != nil {
				w = l
			}
		case xml.CharData:
			if w != nil {
				w.text += string(x)
			} else if p != nil {
				p.text += string(x)
			}
		case xml.EndElement:
			if x.Name.Local == "span" && p != nil && w != nil {
				if w.role != "" {
					w.start = p.start
					w.end = p.end
					rows = append(rows, *w)
				} else {
					p.text += w.text
					if w.end > 0 {
						p.words = append(p.words, *w)
					}
				}
				w = nil
			}
			if x.Name.Local == "p" && p != nil {
				if p.start == 0 && len(p.words) > 0 {
					p.start = p.words[0].start
				}
				rows = append(rows, *p)
				p = nil
			}
		}
	}
	return rows, nil
}
func convertLyrics(input string) (string, error) {
	var data []json.RawMessage
	var mode, order int
	var text string
	err := errors.New("无法识别时间或格式")
	if json.Unmarshal([]byte(input), &data) != nil || len(data) != 3 {
		return "", err
	}
	json.Unmarshal(data[0], &mode)
	json.Unmarshal(data[1], &order)
	json.Unmarshal(data[2], &text)
	text = strings.TrimSpace(text)
	var rows []timed
	var out []string
	if strings.HasPrefix(text, "<") {
		var e error
		rows, e = parseXML(text)
		if e != nil {
			return "", e
		}
	} else {
		for _, line := range strings.Split(text, "\n") {
			l := strings.TrimSpace(line)
			if l == "" {
				continue
			}
			if rx("^\\[[A-Za-z]+:").MatchString(l) {
				if mode != 3 {
					out = append(out, l)
				}
				continue
			}
			var starts []int
			end := 0
			pat := enh
			if h := head.FindStringSubmatch(l); h != nil {
				t, _ := strconv.Atoi(h[1])
				d, _ := strconv.Atoi(h[2])
				starts = []int{t}
				end = t + d
				l = l[len(h[0]):]
				pat = syl
			} else {
				for {
					v := stamps.FindStringSubmatch(l)
					if v == nil {
						break
					}
					s := v[1]
					if strings.Count(s, ":") == 2 {
						x := strings.LastIndex(s, ":")
						s = s[:x] + "." + s[x+1:]
					}
					starts = append(starts, millis(s))
					l = l[len(v[0]):]
				}
			}
			if len(starts) == 0 {
				return "", err
			}
			r := timed{start: starts[0], end: end}
			for i, prefix := range []string{"译：", "音："} {
				if strings.HasPrefix(l, prefix) {
					r.role = []string{"x-translation", "x-roman"}[i]
					l = strings.TrimPrefix(l, prefix)
				}
			}
			marks := pat.FindAllStringSubmatchIndex(l, -1)
			if len(marks) == 0 {
				r.text = l
			} else {
				if marks[0][0] > 0 {
					r.words = append(r.words, timed{start: r.start, text: l[:marks[0][0]]})
				}
				for i, m := range marks {
					to := len(l)
					if i+1 < len(marks) {
						to = marks[i+1][0]
					}
					val := l[m[2]:m[3]]
					w := timed{text: l[m[1]:to], start: millis(val)}
					if pat == syl {
						w.start, _ = strconv.Atoi(val)
						dur, _ := strconv.Atoi(l[m[4]:m[5]])
						w.end = w.start + dur
					}
					if n := len(r.words); n > 0 && r.words[n-1].end == 0 {
						r.words[n-1].end = w.start
					}
					if w.text == "译：" || w.text == "音：" {
						r.role = "x-translation"
						if w.text == "音：" {
							r.role = "x-roman"
						}
					} else if w.text != "" {
						r.words = append(r.words, w)
					}
				}
				for _, w := range r.words {
					r.text += w.text
				}
			}
			for _, t := range starts {
				r.start = t
				rows = append(rows, r)
			}
		}
	}
	if len(rows) == 0 {
		return "", err
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].start == rows[j].start {
			return rows[i].role == "" && rows[j].role != ""
		}
		return rows[i].start < rows[j].start
	})
	if mode == 3 {
		out = append(out, `<tt xmlns="http://www.w3.org/ns/ttml" xmlns:ttm="http://www.w3.org/ns/ttml#metadata"><body><div>`)
	}
	previous, count := -1, 0
	next := map[int]int{}
	until := -1
	for i := len(rows) - 1; i >= 0; i-- {
		t := rows[i].start
		if t != until {
			next[t] = until
			until = t
		}
	}
	for _, r := range rows {
		t := r.start
		if previous == t {
			count++
		} else {
			count = 0
			previous = t
		}
		if r.role == "" && order > 0 && count > 0 && count < 3 {
			r.role = "x-roman"
			if count == order {
				r.role = "x-translation"
			}
		}
		prefix := ""
		if r.role == "x-translation" {
			prefix = "译："
		} else if r.role != "" {
			prefix = "音："
		}
		if r.end <= t {
			r.end = next[t]
			if r.end <= t {
				r.end = t + 4000
			}
			if n := len(r.words); n > 0 && r.words[n-1].end > t {
				r.end = r.words[n-1].end
			}
		}
		if len(r.words) == 0 && (mode == 1 || mode == 2) {
			chars := []rune(r.text)
			for j, c := range chars {
				r.words = append(r.words, timed{start: t + j*(r.end-t)/len(chars), end: t + (j+1)*(r.end-t)/len(chars), text: string(c)})
			}
		}
		var b strings.Builder
		switch mode {
		case 0:
			fmt.Fprintf(&b, "[%s]%s%s", timecode(t), prefix, r.text)
		case 1:
			fmt.Fprintf(&b, "[%d,%d]", t, r.end-t)
			if prefix != "" {
				fmt.Fprintf(&b, "(%d,0,0)%s", t, prefix)
			}
		case 2:
			fmt.Fprintf(&b, "[%s]%s", timecode(t), prefix)
		case 3:
			if r.role != "" && count > 0 && len(out) > 1 {
				last := len(out) - 1
				out[last] = strings.TrimSuffix(out[last], "</p>") + `<span ttm:role="` + html.EscapeString(r.role) + `">` + html.EscapeString(r.text) + "</span></p>"
				continue
			}
			fmt.Fprintf(&b, `<p begin="%dms" end="%dms">`, t, r.end)
			if len(r.words) == 0 {
				b.WriteString(html.EscapeString(r.text))
			}
		}
		for _, w := range r.words {
			if w.end <= w.start {
				w.end = max(r.end, w.start+1)
			}
			switch mode {
			case 1:
				fmt.Fprintf(&b, "(%d,%d,0)%s", w.start, w.end-w.start, w.text)
			case 2:
				fmt.Fprintf(&b, "<%s>%s", timecode(w.start), w.text)
			case 3:
				fmt.Fprintf(&b, `<span begin="%dms" end="%dms">%s</span>`, w.start, w.end, html.EscapeString(w.text))
			}
		}
		if mode == 2 {
			fmt.Fprintf(&b, "<%s>", timecode(r.end))
		}
		if mode == 3 {
			b.WriteString("</p>")
		}
		out = append(out, b.String())
	}
	if mode == 3 {
		out = append(out, "</div></body></tt>")
	}
	return strings.Join(out, "\n"), nil
}
