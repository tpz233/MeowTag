package main

/*
#cgo CXXFLAGS: -std=c++17 -DTAGLIB_STATIC -I${SRCDIR}/native/include/taglib
#cgo LDFLAGS: -L${SRCDIR}/native/lib -ltag -lz -lstdc++ -lwindowscodecs -lole32 -static
#include <stdlib.h>
int mt_preview(unsigned char*,unsigned,unsigned char*,unsigned,unsigned);
typedef struct Media Media;
Media* mt_open(const wchar_t*,int*);
void mt_close(Media*);
const char *mt_text(Media*,unsigned);
const char *mt_pic(Media*,unsigned,int*);
int mt_change(Media*,const char*,const char*,int);
int mt_save(Media*,const char*,int);
*/
import "C"
import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

type media struct {
	p              *C.Media
	tags           map[string]string
	sec, rate, bit int
}

func openMedia(path string) (*media, error) {
	w, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	var v [3]C.int
	p := C.mt_open((*C.wchar_t)(unsafe.Pointer(w)), &v[0])
	if p == nil {
		return nil, errors.New("TagLib 无法读取此文件")
	}
	m := &media{p, map[string]string{}, int(v[0]), int(v[1]), int(v[2])}
	for i := C.uint(0); ; i += 2 {
		key := C.mt_text(p, i)
		if key == nil {
			break
		}
		m.tags[C.GoString(key)] = C.GoString(C.mt_text(p, i+1))
	}
	return m, nil
}
func (m *media) close() { C.mt_close(m.p) }
func (m *media) pic(i int) []byte {
	var n C.int
	b := C.mt_pic(m.p, C.uint(i), &n)
	if b == nil || n <= 0 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(b), n)
}
func embedded(path string) string {
	m, e := openMedia(path)
	if e != nil {
		return ""
	}
	defer m.close()
	return base64.StdEncoding.EncodeToString(m.pic(0))
}
func (m *media) signatures() []string {
	var a []string
	for i := 0; ; i++ {
		b := m.pic(i)
		if len(b) == 0 {
			break
		}
		a = append(a, fmt.Sprintf("%x", sha256.Sum256(b)))
	}
	return a
}
func (m *media) set(k, v string) error {
	if strings.ContainsRune(k+v, 0) {
		return errors.New("无效字符")
	}
	key := C.CString(k)
	defer C.free(unsafe.Pointer(key))
	vals := strings.Split(v, " | ")
	if k == "LYRICS" {
		vals = []string{v}
	}
	for i, x := range vals {
		var val *C.char
		if v != "" {
			val = C.CString(x)
		}
		ok := C.mt_change(m.p, key, val, C.int(i))
		C.free(unsafe.Pointer(val))
		if ok == 0 {
			return fmt.Errorf("无法设置 %s", k)
		}
	}
	if v == "" {
		delete(m.tags, k)
	} else {
		m.tags[k] = v
	}
	return nil
}
func stamp(p string) string {
	f, e := os.Open(p)
	if e != nil {
		return ""
	}
	defer f.Close()
	var info syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &info) != nil {
		return ""
	}
	return fmt.Sprint(info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow, info.FileSizeHigh, info.FileSizeLow, info.LastWriteTime.Nanoseconds())
}
func readSong(p string) (song, error) {
	s := song{Path: p, Format: strings.ToUpper(strings.TrimPrefix(filepath.Ext(p), ".")), Stamp: stamp(p)}
	m, e := openMedia(p)
	if e != nil {
		return s, e
	}
	defer m.close()
	st, e := os.Stat(p)
	if e != nil {
		return s, e
	}
	s.Modified = st.ModTime().Format("2006-01-02 15:04")
	s.Sec = m.sec
	s.Rate = m.rate
	s.Bit = m.bit
	for i, k := range keys {
		s.Values[i] = m.tags[k]
		delete(m.tags, k)
	}
	var lines []string
	for k, v := range m.tags {
		lines = append(lines, k+"="+v)
	}
	sort.Strings(lines)
	s.Values[11] = strings.Join(lines, "\n")
	s.Original = s.Values
	if s.Stamp == "" || stamp(p) != s.Stamp {
		return s, errors.New("读取时文件变化")
	}
	return s, nil
}
func custom(v string) (map[string]string, error) {
	out := map[string]string{}
	for _, l := range strings.Split(v, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		k, x, ok := strings.Cut(l, "=")
		k = strings.ToUpper(strings.TrimSpace(k))
		_, dup := out[k]
		if !ok || dup || k == "" || slices.Contains(keys, k) {
			return nil, fmt.Errorf("自定义标签格式错误 %s", k)
		}
		out[k] = x
	}
	return out, nil
}

var number = regexp.MustCompile("^[0-9]+(/[0-9]+)?$")

func writeCopy(t *song, q string) error {
	m, e := openMedia(q)
	if e != nil {
		return e
	}
	defer func() {
		if m != nil {
			m.close()
		}
	}()
	for i, k := range keys {
		v := t.Values[i]
		if v == t.Original[i] {
			continue
		}
		if (i == 5 || i == 6) && v != "" && !number.MatchString(v) {
			return errors.New("编号需为数字或 数字/总数")
		}
		if e = m.set(k, v); e != nil {
			return e
		}
	}
	if t.Values[11] != t.Original[11] {
		old, e := custom(t.Original[11])
		if e != nil {
			return e
		}
		next, e := custom(t.Values[11])
		if e != nil {
			return e
		}
		for k := range old {
			if _, ok := next[k]; !ok {
				next[k] = ""
			}
		}
		for k, v := range next {
			if v != old[k] {
				if e = m.set(k, v); e != nil {
					return e
				}
			}
		}
	}
	expected := m.signatures()
	n := -1
	var ptr unsafe.Pointer
	if t.Pic != "" {
		n = 0
		if len(expected) > 0 {
			expected = expected[1:]
		}
		if t.Pic != "-" {
			b, e := base64.StdEncoding.DecodeString(t.Pic)
			if e != nil || len(b) == 0 {
				return errors.New("无效封面")
			}
			n = len(b)
			ptr = C.CBytes(b)
			defer C.free(ptr)
			expected = append(expected, fmt.Sprintf("%x", sha256.Sum256(b)))
		}
	}
	if C.mt_save(m.p, (*C.char)(ptr), C.int(n)) == 0 {
		return errors.New("TagLib 保存失败或格式不支持")
	}
	tags := m.tags
	m.close()
	m = nil
	check, e := openMedia(q)
	if e != nil {
		return e
	}
	defer check.close()
	if !maps.Equal(tags, check.tags) {
		return errors.New("文字标签回读不一致")
	}
	actual := check.signatures()
	sort.Strings(expected)
	sort.Strings(actual)
	if !slices.Equal(actual, expected) {
		return errors.New("封面回读不一致")
	}
	return nil
}
func storeSong(t *song, rename bool) (song, error) {
	p := t.Path
	fail := func(e error) (song, error) { return song{Path: p}, e }
	changed := errors.New("文件已变化或读取失败，请重新加载")
	if t.Stamp == "" || stamp(p) != t.Stamp {
		return fail(changed)
	}
	st, e := os.Lstat(p)
	if e != nil {
		return fail(e)
	}
	if !st.Mode().IsRegular() {
		return fail(errors.New("跳过链接或特殊文件"))
	}
	if rename {
		if !filepath.IsLocal(t.NewName) || filepath.Base(t.NewName) != t.NewName {
			return fail(errors.New("无效名称"))
		}
		dst := filepath.Join(filepath.Dir(p), t.NewName)
		srcW, _ := syscall.UTF16PtrFromString(p)
		dstW, e := syscall.UTF16PtrFromString(dst)
		if e != nil {
			return fail(e)
		}
		if e = syscall.MoveFile(srcW, dstW); e != nil {
			return fail(e)
		}
		return song{Path: dst, Stamp: stamp(dst)}, nil
	}
	f, e := os.Open(p)
	if e != nil {
		return fail(e)
	}
	tmp, e := os.CreateTemp(filepath.Dir(p), ".meow-*"+filepath.Ext(p))
	if e != nil {
		f.Close()
		return fail(e)
	}
	q := tmp.Name()
	defer os.Remove(q)
	_, e = io.Copy(tmp, f)
	f.Close()
	ce := tmp.Close()
	if e != nil {
		return fail(e)
	}
	if ce != nil {
		return fail(ce)
	}
	if e = writeCopy(t, q); e != nil {
		return fail(e)
	}
	if e = os.Chtimes(q, st.ModTime(), st.ModTime()); e != nil {
		return fail(e)
	}
	out, e := readSong(q)
	if e != nil {
		return fail(e)
	}
	if stamp(p) != t.Stamp {
		return fail(changed)
	}
	if e = os.Rename(q, p); e != nil {
		return fail(e)
	}
	out.Path = p
	return out, nil
}
func call(op string, a []*song, text string, out any) error {
	switch op {
	case "parse":
		*out.(*[][]any) = parseTracks(a, text)
	case "convert":
		v, e := convertLyrics(text)
		if e != nil {
			return e
		}
		*out.(*string) = v
	case "read", "save", "rename":
		r := make([]song, len(a))
		for i, t := range a {
			var e error
			if op == "read" {
				r[i], e = readSong(t.Path)
			} else {
				r[i], e = storeSong(t, op == "rename")
			}
			if e != nil {
				r[i].Note = e.Error()
				r[i].Stamp = ""
			}
		}
		switch v := out.(type) {
		case *[]song:
			*v = r
		case *[]*song:
			*v = make([]*song, len(r))
			for i := range r {
				(*v)[i] = &r[i]
			}
		}
	default:
		return errors.New("无效操作")
	}
	return nil
}

func jpegPreview(data, pix []byte, w, h int) bool {
	return C.mt_preview((*C.uchar)(&data[0]), C.uint(len(data)), (*C.uchar)(&pix[0]), C.uint(w), C.uint(h)) != 0
}
