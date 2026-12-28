package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestLive(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip()
	}
	for i, n := range sources {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			a, e := search(context.Background(), i, "Yellow")
			if e != nil {
				t.Error(e)
				return
			}
			r := a[0]
			t.Log(len(a), r.Title, r.Artist, r.Album)
			if r.Cover != "" {
				b, e := fetch(context.Background(), r.Cover)
				if e == nil {
					_, e = picture(b)
				}
				t.Log("image", len(b), e)
			}
		})
	}
}

type fakeHTTP func(*http.Request) (*http.Response, error)

func (f fakeHTTP) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestSearchFixture(t *testing.T) {
	old := client
	defer func() { client = old }()
	client = &http.Client{Transport: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		body := `{"recordings":[{"title":"测试","artist-credit":[{"name":"甲"}],"releases":[{"title":"乙","id":"abc"}]}]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	x, e := search(context.Background(), 4, "测试")
	if e != nil || len(x) != 1 || x[0].Album != "乙" || x[0].Artist != "甲" || x[0].Cover != "https://coverartarchive.org/release/abc/front" {
		t.Fatal(e, x)
	}
}
func TestThree(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip()
	}
	for i := 1; i <= 3; i++ {
		t.Run(sources[i], func(t *testing.T) {
			t.Parallel()
			for _, q := range []string{"Yellow Coldplay", "晴天 周杰伦"} {
				a, e := search(context.Background(), i, q)
				if e != nil {
					t.Error(q, e)
					continue
				}
				r := a[0]
				if i == 3 {
					for _, candidate := range a {
						if candidate.Cover != "" && candidate.Album != "" {
							r = candidate
							break
						}
					}
				}
				b, e := fetch(context.Background(), r.Cover)
				if e == nil {
					_, e = picture(b)
				}
				l, le := lyrics(context.Background(), r)
				if i == 3 && len(l) == 0 {
					t.Log("该版本无歌词，单独检查其他候选歌词接口")
					for _, other := range a[:min(5, len(a))] {
						l, le = lyrics(context.Background(), other)
						if len(l) > 0 {
							t.Log("歌词接口样本", other.Title, other.Artist)
							break
						}
					}
				}
				t.Log(q, r.Title, r.Artist, r.Album, r.Sec, "封面", len(b), e, "歌词字节", len(l), le)
				if e != nil || le != nil || len(l) == 0 || r.Sec == 0 || r.Album == "" {
					t.Fail()
				}
			}
		})
	}
}
