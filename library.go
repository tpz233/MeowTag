package main

import (
	"bytes"

	"encoding/base64"

	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
	"image"
	"image/png"

	"os"

	"path/filepath"
	"strings"
)

type fields [12]string
type song struct {
	Path, Stamp, Format, Modified, Note, Pic, NewName string
	Sec, Bit, Rate                                    int
	Values, Original                                  fields
}

func (t *song) dirty() bool { return t.Values != t.Original || t.Pic != "" }
func scan(paths []string) (a []*song, n int) {
	seen := map[string]bool{}
	for _, root := range paths {
		filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				n++
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(p)) {
			case ".mp3", ".flac", ".m4a", ".mp4", ".ogg", ".opus", ".wav", ".aiff", ".aif":
			default:
				return nil
			}
			p, _ = filepath.Abs(p)
			k := strings.ToLower(p)
			if !seen[k] {
				a = append(a, &song{Path: p})
				seen[k] = true
			}
			return nil
		})
	}
	if len(a) == 0 {
		return
	}
	var out []*song
	if e := call("read", a, "", &out); e != nil {
		for _, t := range a {
			t.Note = e.Error()
		}
		return a, len(a)
	}
	for _, t := range out {
		t.Original = t.Values
		if t.Note != "" {
			n++
		}
	}
	return out, n
}
func picture(b []byte) (string, error) {
	c, f, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || len(b) > 16<<20 || c.Height <= 0 || c.Width > 36000000/c.Height || f != "jpeg" && f != "png" && f != "webp" && f != "bmp" {
		return "", errors.New("需有效 PNG/JPEG/WebP/BMP，最大 16 MB、3600 万像素")
	}
	im, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		return "", e
	}
	if f == "webp" || f == "bmp" {
		var buf bytes.Buffer
		if e = png.Encode(&buf, im); e != nil {
			return "", e
		}
		b = buf.Bytes()
		if len(b) > 16<<20 {
			return "", errors.New("转换为 PNG 后超过 16 MB")
		}
	}
	return base64.StdEncoding.EncodeToString(b), nil
}
func local(path string) string {
	for _, n := range []string{"cover", "folder", "front", "album"} {
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp", ".bmp"} {
			if b, e := os.ReadFile(filepath.Join(filepath.Dir(path), n+ext)); e == nil {
				if x, e := picture(b); e == nil {
					return x
				}
			}
		}
	}
	return ""
}
func bitmap(x string) *ui.Bitmap {
	b, _ := base64.StdEncoding.DecodeString(x)
	return bitmapBytes(b)
}
func bitmapBytes(b []byte) *ui.Bitmap {
	c, format, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || c.Height <= 0 || c.Width > 36000000/c.Height {
		return nil
	}
	// Keep oriented JPEGs on MyGo's EXIF-aware path.
	if side := max(c.Width, c.Height); format == "jpeg" && side > 840 && !bytes.Contains(b, []byte("Exif\x00\x00")) {
		w, h := max(1, c.Width*420/side), max(1, c.Height*420/side)
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		if jpegPreview(b, im.Pix, w, h) {
			return ui.NewBitmap(im)
		}
	}
	bm, _ := ui.DecodeBitmapScaled(b, 420)
	return bm
}
func unique(dir, name, ext string, b []byte) error {
	for i := 0; i < 10000; i++ {
		n := name
		if i > 0 {
			n += fmt.Sprintf(" (%d)", i)
		}
		f, e := os.OpenFile(filepath.Join(dir, n+ext), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		_, e = f.Write(b)
		err := f.Close()
		if e != nil {
			return e
		}
		return err
	}
	return errors.New("重名过多")
}
