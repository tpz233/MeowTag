package main

import (
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
)

func configureMemory() {
	// Avoid loading the D3D device and vendor driver for a mostly static table.
	if _, set := os.LookupEnv("MYGO_GPU"); !set {
		os.Setenv("MYGO_GPU", "0")
	}
	// Limit per-worker raster scratch and GC overhead on many-core CPUs.
	if _, set := os.LookupEnv("GOMAXPROCS"); !set && runtime.GOMAXPROCS(0) > 8 {
		runtime.GOMAXPROCS(8)
	}
	if _, set := os.LookupEnv("GOGC"); !set {
		debug.SetGCPercent(22)
	}
	if _, set := os.LookupEnv("GOMEMLIMIT"); !set {
		debug.SetMemoryLimit(20 << 20)
	}
	var running atomic.Bool
	var last time.Time
	var baseline uint64
	samples := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/memory/classes/heap/free:bytes"}, {Name: "/gc/heap/live:bytes"}}
	ui.AfterFrameIdle = func() {
		if running.Load() || time.Since(last) < 2*time.Second {
			return
		}
		metrics.Read(samples)
		used := samples[0].Value.Uint64() + samples[1].Value.Uint64()
		// Ignore small hover repaints. Large frame copies and image decodes may
		// otherwise remain resident until the next burst of allocations.
		if used < baseline+(2<<20) {
			return
		}
		last = time.Now()
		running.Store(true)
		go func() {
			defer running.Store(false)
			debug.FreeOSMemory()
			metrics.Read(samples)
			baseline = samples[2].Value.Uint64()
		}()
	}
}
