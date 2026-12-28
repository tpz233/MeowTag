package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestContainers(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip(err)
	}
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 16, 16)))
	pic := base64.StdEncoding.EncodeToString(b.Bytes())
	for _, ext := range []string{"mp3", "flac", "m4a", "mp4", "ogg", "opus", "wav", "aiff", "aif"} {
		t.Run(ext, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "临时."+ext)
			if x, e := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "anullsrc=r=44100:cl=stereo", "-t", "1", p).CombinedOutput(); e != nil {
				t.Fatal(string(x))
			}
			pcm := func() []byte {
				x, e := exec.Command("ffmpeg", "-loglevel", "error", "-i", p, "-map", "0:a", "-f", "s16le", "-").Output()
				if e != nil || len(x) == 0 {
					t.Fatal(e)
				}
				return x
			}
			old := pcm()
			a, n := scan([]string{p})
			if n != 0 || len(a) != 1 {
				t.Fatal(n)
			}
			v := a[0].Values
			v[0] = "标签测试"
			v[1] = "作者"
			v[10] = "[00:01]甲\n乙 | 丙"
			v[11] += "\nTESTKEY=中文"
			a[0].Values = v
			a[0].Pic = pic
			save := func() {
				var out []song
				if e := call("save", a, "", &out); e != nil || len(out) != 1 || out[0].Note != "" {
					t.Fatal(e, out)
				}
				a, n = scan([]string{p})
				if n != 0 || a[0].Values[10] != v[10] {
					t.Fatal(n)
				}
			}
			save()
			a[0].Values[0] = "二次修改"
			save()
			if embedded(p) != pic {
				t.Fatal("cover")
			}
			a[0].Pic = "-"
			save()
			if embedded(p) != "" || !bytes.Equal(old, pcm()) {
				t.Fatal("remove or PCM")
			}
			dst := filepath.Join(filepath.Dir(p), "冲突."+ext)
			os.WriteFile(dst, []byte("keep"), 0600)
			a[0].NewName = filepath.Base(dst)
			var out []song
			if e := call("rename", a, "", &out); e != nil || out[0].Note == "" {
				t.Fatal(e)
			}
		})
	}
}

func TestMultiplePictures(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip(e)
	}
	dir := t.TempDir()
	front, back, path := filepath.Join(dir, "front.png"), filepath.Join(dir, "back.png"), filepath.Join(dir, "multi.mp3")
	os.WriteFile(front, cat, 0600)
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 16, 16)))
	os.WriteFile(back, b.Bytes(), 0600)
	args := []string{"-loglevel", "error", "-f", "lavfi", "-i", "anullsrc=r=44100:cl=stereo", "-i", front, "-i", back, "-map", "0:a", "-map", "1:v", "-map", "2:v", "-t", "1", "-c:a", "libmp3lame", "-c:v", "copy", "-id3v2_version", "3", "-metadata:s:v:0", "title=Front", "-metadata:s:v:0", "comment=Cover (front)", "-metadata:s:v:1", "title=Back", "-metadata:s:v:1", "comment=Cover (back)", path}
	if out, e := exec.Command("ffmpeg", args...).CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	m, e := openMedia(path)
	if e != nil {
		t.Fatal(e)
	}
	pics := m.signatures()
	m.close()
	if len(pics) != 2 {
		t.Fatal("setup", len(pics))
	}
	songs, n := scan([]string{path})
	if n != 0 {
		t.Fatal(n)
	}
	songs[0].Values[0] = "保留双封面"
	if _, e = storeSong(songs[0], false); e != nil {
		t.Fatal(e)
	}
	m, e = openMedia(path)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(m.pic(0), cat) || !bytes.Equal(m.pic(1), b.Bytes()) {
		m.close()
		t.Fatal("tags changed pictures")
	}
	m.close()
	songs, _ = scan([]string{path})
	songs[0].Pic = base64.StdEncoding.EncodeToString(b.Bytes())
	if _, e = storeSong(songs[0], false); e != nil {
		t.Fatal(e)
	}
	m, e = openMedia(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(m.signatures()) != 2 || !bytes.Equal(m.pic(1), b.Bytes()) {
		m.close()
		t.Fatal("back picture lost")
	}
	m.close()
	songs, _ = scan([]string{path})
	songs[0].Pic = "-"
	if _, e = storeSong(songs[0], false); e != nil {
		t.Fatal(e)
	}
	m, e = openMedia(path)
	if e != nil {
		t.Fatal(e)
	}
	defer m.close()
	if len(m.signatures()) != 1 || !bytes.Equal(m.pic(0), b.Bytes()) {
		t.Fatal("remove affected back")
	}
}
