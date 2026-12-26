package jobs

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CPUGate throttles scheduling when system-wide CPU usage exceeds limitPercent.
// A limitPercent of 0 disables throttling.
type CPUGate struct {
	limitPercent int
	onChange     func(reason string)

	mu        sync.Mutex
	prevTotal uint64
	prevIdle  uint64
	hasPrev   bool
	reason    string
}

// NewCPUGate creates a CPU load gate.
func NewCPUGate(limitPercent int, onChange func(reason string)) *CPUGate {
	return &CPUGate{
		limitPercent: limitPercent,
		onChange:     onChange,
	}
}

// WaitReason returns the current temporary wait reason, or "" if not throttled.
func (g *CPUGate) WaitReason() string {
	if g == nil {
		return ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.reason
}

// Wait blocks while system CPU usage exceeds limitPercent, checking every second.
func (g *CPUGate) Wait(ctx context.Context) error {
	if g == nil || g.limitPercent <= 0 || g.limitPercent >= 100 {
		return ctx.Err()
	}
	for {
		if ctx.Err() != nil {
			g.setReason("")
			return ctx.Err()
		}
		pct, ok := g.sampleCPU()
		if !ok || pct < float64(g.limitPercent) {
			g.setReason("")
			return nil
		}
		g.setReason("Waiting for CPU load to drop")
		select {
		case <-ctx.Done():
			g.setReason("")
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func (g *CPUGate) setReason(r string) {
	g.mu.Lock()
	changed := g.reason != r
	g.reason = r
	g.mu.Unlock()
	if changed && g.onChange != nil {
		g.onChange(r)
	}
}

func (g *CPUGate) sampleCPU() (float64, bool) {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, false
	}
	firstLine, _, _ := strings.Cut(string(raw), "\n")
	fields := strings.Fields(firstLine)
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, false
	}
	var total, idle uint64
	for i := 1; i < len(fields); i++ {
		v, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return 0, false
		}
		total += v
		if i == 4 || i == 5 { // idle + iowait
			idle += v
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.hasPrev || total <= g.prevTotal {
		g.prevTotal = total
		g.prevIdle = idle
		g.hasPrev = true
		return 0, false
	}
	dt := float64(total - g.prevTotal)
	di := float64(idle - g.prevIdle)
	g.prevTotal = total
	g.prevIdle = idle
	busy := (dt - di) / dt * 100.0
	if busy < 0 {
		busy = 0
	}
	return busy, true
}
