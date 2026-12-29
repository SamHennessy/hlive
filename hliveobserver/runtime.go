package hliveobserver

// Based on github.com/jfyne/live/observer, see LICENSE-jfyne-live.txt

import (
	"context"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

const (
	historyLength = 60
	// Size of runtime.MemStats.PauseNs
	pauseHistory = 256
)

// runtimePoint is the runtime, and the app, at a point in time.
type runtimePoint struct {
	heapAlloc   uint64
	heapInuse   uint64
	heapIdle    uint64
	stackInuse  uint64
	sys         uint64
	totalAlloc  uint64
	heapObjects uint64
	goroutines  int
	numGC       uint32
	gcPause     time.Duration
	gcCPU       float64
	sessions    int
	perSecond   float64
}

// sampler keeps a history of the runtime.
type sampler struct {
	started time.Time
	// Counts from the app, to keep with the runtime ones
	app func() (sessions int, perSecond float64)

	mu      sync.RWMutex
	history ring[runtimePoint]
}

// newSampler takes a sample now, and then every interval until ctx is done.
func newSampler(ctx context.Context, interval time.Duration, app func() (int, float64)) *sampler {
	s := &sampler{started: time.Now(), app: app, history: newRing[runtimePoint](historyLength)}
	s.sample()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.sample()
			}
		}
	}()

	return s
}

func (s *sampler) sample() runtimePoint {
	var mem runtime.MemStats

	runtime.ReadMemStats(&mem)

	point := runtimePoint{
		heapAlloc:   mem.HeapAlloc,
		heapInuse:   mem.HeapInuse,
		heapIdle:    mem.HeapIdle,
		stackInuse:  mem.StackInuse,
		sys:         mem.Sys,
		totalAlloc:  mem.TotalAlloc,
		heapObjects: mem.HeapObjects,
		goroutines:  runtime.NumGoroutine(),
		numGC:       mem.NumGC,
		gcCPU:       mem.GCCPUFraction,
	}

	if mem.NumGC > 0 {
		point.gcPause = time.Duration(mem.PauseNs[(mem.NumGC+pauseHistory-1)%pauseHistory]) //nolint:gosec // it's not that long
	}

	point.sessions, point.perSecond = s.app()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.history.add(point)

	return point
}

// points returns the history, oldest first. There's always at least one.
func (s *sampler) points() []runtimePoint {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.history.list()
}

// buildInfo is what Go knows about how the program was made.
type buildInfo struct {
	goVersion string
	module    string
	version   string
	platform  string
	cpus      int
	maxProcs  int
	// Pairs of name and value
	deps     [][2]string
	settings [][2]string
}

func readBuildInfo() buildInfo {
	info := buildInfo{
		goVersion: runtime.Version(),
		platform:  runtime.GOOS + "/" + runtime.GOARCH,
		cpus:      runtime.NumCPU(),
		maxProcs:  runtime.GOMAXPROCS(0),
	}

	build, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}

	info.goVersion = build.GoVersion
	info.module = build.Main.Path
	info.version = build.Main.Version

	for _, dep := range build.Deps {
		version := dep.Version
		if dep.Replace != nil {
			version += " => " + strings.TrimSpace(dep.Replace.Path+" "+dep.Replace.Version)
		}

		info.deps = append(info.deps, [2]string{dep.Path, version})
	}

	for _, setting := range build.Settings {
		// Flags, like -ldflags, are sometimes used to put secrets into a program
		if !secretSetting(setting.Key) {
			info.settings = append(info.settings, [2]string{setting.Key, setting.Value})
		}
	}

	return info
}

func secretSetting(key string) bool {
	return strings.HasSuffix(strings.ToLower(key), "flags")
}
