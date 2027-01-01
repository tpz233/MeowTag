package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var sources = []string{"网易云", "QQ 音乐", "酷狗", "酷我", "MusicBrainz", "iTunes"}

type result struct {
	Source, Title, Artist, Album, Cover, ID, Date, Hash, Numeric string
	Sec                                                          int
	Score                                                        int
}
type obj = map[string]any

func get(x any, path string) any {
	for _, k := range strings.Split(path, ".") {
		if a, ok := x.([]any); ok {
			if len(a) == 0 {
				return nil
			}
			x = a[0]
		} else {
			m, _ := x.(obj)
			x = m[k]
		}
	}
	return x
}
func str(x any, path string) string {
	v := get(x, path)
	if v == nil {
		return ""
	}
	return html.UnescapeString(strings.TrimSpace(fmt.Sprint(v)))
}
func list(x any, path string) []any { a, _ := get(x, path).([]any); return a }
func names(a []any, k string) string {
	var r []string
	for _, x := range a {
		r = append(r, str(x, k))
	}
	return strings.Join(r, " / ")
}

var client = &http.Client{Timeout: 14 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) > 5 || r.URL.Scheme != "https" {
		return fmt.Errorf("重定向受限")
	}
	return nil
}}
var mbMu sync.Mutex
var nextMB time.Time

func fetch(ctx context.Context, u string) ([]byte, error) {
	if !strings.HasPrefix(u, "https://") {
		return nil, fmt.Errorf("仅允许 HTTPS")
	}
	if strings.HasPrefix(u, "https://musicbrainz.org/") {
		mbMu.Lock()
		select {
		case <-ctx.Done():
			mbMu.Unlock()
			return nil, ctx.Err()
		case <-time.After(time.Until(nextMB)):
		}
		nextMB = time.Now().Add(1150 * time.Millisecond)
		mbMu.Unlock()
	}
	req, e := http.NewRequestWithContext(ctx, "GET", u, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "MeowTag/1.6.1 (https://github.com/tpz233/MeowTag)")
	r, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	// MusicBrainz announces transient global throttling through Retry-After.
	// Honor it once, without issuing an unbounded series of requests.
	if strings.HasPrefix(u, "https://musicbrainz.org/") && r.StatusCode == 503 {
		n, err := strconv.Atoi(r.Header.Get("Retry-After"))
		if err == nil && n >= 0 && n <= 10 {
			r.Body.Close()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(max(1150*time.Millisecond, time.Duration(n)*time.Second)):
			}
			r, e = client.Do(req)
			if e != nil {
				return nil, e
			}
		}
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, (16<<20)+1))
	if len(b) > 16<<20 {
		return nil, fmt.Errorf("响应过大")
	}
	return b, e
}
func api(ctx context.Context, u string) (obj, error) {
	b, e := fetch(ctx, u)
	if e != nil {
		return nil, e
	}
	var x obj
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.UseNumber()
	if d.Decode(&x) != nil {
		return nil, fmt.Errorf("服务未返回有效 JSON")
	}
	return x, nil
}
func search(ctx context.Context, i int, q string) (out []result, err error) {
	s := url.QueryEscape(q)
	urls := []string{
		"https://music.163.com/api/cloudsearch/pc?s=" + s + "&type=1&limit=5",
		"https://c.y.qq.com/splcloud/fcgi-bin/smartbox_new.fcg?key=" + s + "&format=json",
		"https://mobiles.kugou.com/api/v3/search/song?keyword=" + s + "&page=1&pagesize=5",
		"https://search.kuwo.cn/r.s?all=" + s + "&ft=music&pn=0&rn=20&rformat=json&encoding=utf8&client=kt&itemset=web_2013&ver=1&show_copyright_off=1&pcjson=1",
		"https://musicbrainz.org/ws/2/recording/?query=" + s + "&fmt=json&limit=5",
		"https://itunes.apple.com/search?term=" + s + "&entity=song&limit=8",
	}
	x, e := api(ctx, urls[i])
	if e != nil {
		return nil, e
	}
	path := []string{"result.songs", "data.song.itemlist", "data.info", "abslist", "recordings", "results"}[i]
	for _, v := range list(x, path) {
		f := func(k string) string { return str(v, k) }
		r := result{Source: sources[i]}
		r.Sec, _ = strconv.Atoi(f([]string{"dt", "interval", "duration", "DURATION", "length", "trackTimeMillis"}[i]))
		if i == 0 || i >= 4 {
			r.Sec /= 1000
		}
		if i == 0 {
			if n, _ := strconv.ParseInt(f("publishTime"), 10, 64); n > 0 {
				r.Date = time.UnixMilli(n).Format("2006-01-02")
			}
		}
		switch i {
		case 0:
			r.Title = f("name")
			r.Artist = names(list(v, "ar"), "name")
			r.Album = f("al.name")
			r.Cover = f("al.picUrl")
			r.ID = f("id")
		case 1:
			r.Title = f("name")
			r.Artist = f("singer")
			r.ID = f("mid")
			r.Numeric = f("id")
		case 2:
			r.Title = f("songname")
			r.Artist = f("singername")
			r.Album = f("album_name")
			r.Cover = strings.ReplaceAll(f("trans_param.union_cover"), "{size}", "720")
			r.ID = f("album_audio_id")
			r.Hash = f("hash")
		case 3:
			r.Title = f("NAME")
			r.Artist = f("ARTIST")
			r.Album = f("ALBUM")
			r.ID = strings.TrimPrefix(f("MUSICRID"), "MUSIC_")
			if p := f("web_albumpic_short"); p != "" {
				r.Cover = "https://img4.kuwo.cn/star/albumcover/" + strings.Replace(p, "120/", "500/", 1)
			}
		case 4:
			r.Title = f("title")
			r.Artist = names(list(v, "artist-credit"), "name")
			r.Album = f("releases.0.title")
			r.Date = f("first-release-date")
			r.ID = f("releases.0.id")
			if r.ID != "" {
				r.Cover = "https://coverartarchive.org/release/" + r.ID + "/front"
			}
		case 5:
			r.Title = f("trackName")
			r.Artist = f("artistName")
			r.Album = f("collectionName")
			r.Cover = strings.ReplaceAll(f("artworkUrl100"), "100x100bb", "1200x1200bb")
			r.ID = f("collectionId")
			r.Date = strings.Split(f("releaseDate"), "T")[0]
		}
		r.Cover = strings.Replace(r.Cover, "http://", "https://", 1)
		if r.Title != "" {
			out = append(out, r)
		}
	}
	if i == 1 {
		for j := range out {

			r := &out[j]
			body, _ := json.Marshal(obj{"req": obj{"module": "music.pf_song_detail_svr", "method": "get_song_detail_yqq", "param": obj{"song_mid": r.ID}}})
			d, e := api(ctx, "https://u.y.qq.com/cgi-bin/musicu.fcg?data="+url.QueryEscape(string(body)))
			if e != nil {
				continue
			}
			m := get(d, "req.data.track_info.album")
			r.Album = str(m, "name")
			track := get(d, "req.data.track_info")
			r.Date = str(track, "time_public")
			r.Sec, _ = strconv.Atoi(str(track, "interval"))
			if id := str(track, "id"); id != "" {
				r.Numeric = id
			}
			if id := str(m, "mid"); id != "" {
				r.Cover = "https://y.gtimg.cn/music/photo_new/T002R800x800M000" + id + ".jpg"
			}
		}
	}
	if len(out) == 0 && len(strings.Fields(q)) > 1 && i >= 1 && i <= 3 {
		parts := strings.Fields(q)
		return search(ctx, i, strings.Join(parts[:max(1, len(parts)/2)], " "))
	}
	if len(out) == 0 {
		err = fmt.Errorf("无结果或接口受限 %s", str(x, "code"))
	}
	return
}
func rank(a []result, v fields) {
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "")) }
	for i := range a {
		r := &a[i]
		for j, x := range []string{r.Title, r.Artist, r.Album} {
			p, q := norm(x), norm(v[j])
			if p == "" || q == "" {
				continue
			}
			n := []int{60, 30, 10}[j]
			if p == q {
				r.Score += n
			} else if strings.Contains(p, q) || strings.Contains(q, p) {
				r.Score += n / 2
			}
		}
	}
	sort.SliceStable(a, func(i, j int) bool { return a[i].Score > a[j].Score })
}
func lyrics(ctx context.Context, r result) (string, error) {
	switch r.Source {
	case "网易云":
		x, e := api(ctx, "https://music.163.com/api/song/lyric?lv=1&kv=-1&tv=-1&id="+url.QueryEscape(r.ID))
		return str(x, "lrc.lyric"), e
	case "QQ 音乐":
		n, _ := strconv.ParseInt(r.Numeric, 10, 64)
		body, _ := json.Marshal(obj{"req": obj{"module": "music.musichallSong.PlayLyricInfo", "method": "GetPlayLyricInfo", "param": obj{"songID": n, "songMid": r.ID, "trans": 0, "roma": 0, "qrc": 0}}})
		x, e := api(ctx, "https://u.y.qq.com/cgi-bin/musicu.fcg?data="+url.QueryEscape(string(body)))
		if e != nil {
			return "", e
		}
		b, e := base64.StdEncoding.DecodeString(str(x, "req.data.lyric"))
		if e != nil || len(b) == 0 || !utf8.Valid(b) {
			return "", fmt.Errorf("QQ 歌词不可用 %s", str(x, "req.code"))
		}
		return string(b), nil
	case "酷狗":
		x, e := api(ctx, "https://lyrics.kugou.com/search?ver=1&man=yes&client=pc&keyword="+url.QueryEscape(r.Title)+"&duration="+strconv.Itoa(r.Sec*1000)+"&hash="+url.QueryEscape(r.Hash))
		if e != nil {
			return "", e
		}
		for _, c := range list(x, "candidates") {
			if !strings.EqualFold(str(c, "hash"), r.Hash) && normalized(str(c, "song")) != normalized(r.Title) {
				continue
			}
			y, e := api(ctx, "https://lyrics.kugou.com/download?ver=1&client=pc&id="+url.QueryEscape(str(c, "id"))+"&accesskey="+url.QueryEscape(str(c, "accesskey"))+"&fmt=lrc&charset=utf8")
			if e != nil {
				return "", e
			}
			b, e := base64.StdEncoding.DecodeString(str(y, "content"))
			if e == nil && len(b) > 0 && utf8.Valid(b) {
				return string(b), nil
			}
			break
		}
		return "", fmt.Errorf("酷狗未返回可用歌词")
	case "酷我":
		x, e := api(ctx, "https://m.kuwo.cn/newh5/singles/songinfoandlrc?musicId="+url.QueryEscape(r.ID))
		var b strings.Builder
		for _, l := range list(x, "data.lrclist") {
			sec, _ := strconv.ParseFloat(str(l, "time"), 64)
			fmt.Fprintf(&b, "[%02d:%05.2f]%s\n", int(sec)/60, sec-float64(int(sec)/60*60), str(l, "lineLyric"))
		}
		if e == nil && b.Len() == 0 {
			e = fmt.Errorf("此版本无歌词")
		}
		return b.String(), e
	}
	return "", fmt.Errorf("此来源暂不提供歌词")
}
