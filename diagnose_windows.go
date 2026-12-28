package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

type cursorInfo struct {
	size, flags uint32
	handle      uintptr
	x, y        int32
}
type cursorSample struct {
	over, wait, starting, total int
	delay                       time.Duration
}

func (s cursorSample) String() string {
	return fmt.Sprintf("窗口内采样 %d/%d 次 · 等待 %d 次 · 启动忙碌 %d 次 · 最大响应延迟 %d ms", s.over, s.total, s.wait, s.starting, s.delay.Milliseconds())
}

// Read only the cursor shape above this process. Never retain pointer positions.
func cursorReader() func(*cursorSample) {
	user := syscall.NewLazyDLL("user32.dll")
	load := user.NewProc("LoadCursorW")
	get := user.NewProc("GetCursorInfo")
	from := user.NewProc("WindowFromPoint")
	owner := user.NewProc("GetWindowThreadProcessId")
	wait, _, _ := load.Call(0, 32514)
	starting, _, _ := load.Call(0, 32650)
	return func(s *cursorSample) {
		var c cursorInfo
		c.size = uint32(unsafe.Sizeof(c))
		ok, _, _ := get.Call(uintptr(unsafe.Pointer(&c)))
		if ok == 0 || c.flags&1 == 0 {
			return
		}
		s.total++
		h, _, _ := from.Call(uintptr(uint32(c.x)) | uintptr(uint32(c.y))<<32)
		var pid uint32
		owner.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid != uint32(os.Getpid()) {
			return
		}
		s.over++
		if c.handle != 0 && c.handle == wait {
			s.wait++
		}
		if c.handle != 0 && c.handle == starting {
			s.starting++
		}
	}
}

func (a *app) diagnose() { a.diagnoseFor(30 * time.Second) }
func (a *app) diagnoseFor(duration time.Duration) {
	if a.diagnosing {
		return
	}
	a.diagnosing = true
	a.diagnosis.Set("诊断中，请正常使用软件，30 秒后在“指南”查看结果。")
	a.msg("%s", a.diagnosis.Peek())
	go func() {
		read := cursorReader()
		var sample cursorSample
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		end := time.Now().Add(duration)
		// Only one UI callback outstanding, even when a modal stalls the event loop.
		ack := make(chan time.Time, 1)
		var sent time.Time
		for now := range tick.C {
			select {
			case got := <-ack:
				sample.delay = max(sample.delay, got.Sub(sent))
				sent = time.Time{}
			default:
			}
			if !now.Before(end) {
				break
			}
			read(&sample)
			if sent.IsZero() {
				sent = time.Now()
				a.ctx.Post(func() { ack <- time.Now() })
			}
		}
		a.ctx.Post(func() {
			if !sent.IsZero() {
				select {
				case got := <-ack:
					sample.delay = max(sample.delay, got.Sub(sent))
				default:
					sample.delay = max(sample.delay, time.Since(sent))
				}
			}
			a.diagnosing = false
			a.diagnosis.Set(sample.String())
			a.msg("%s", sample.String())
		})
	}()
}
