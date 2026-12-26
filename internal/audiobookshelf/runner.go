package audiobookshelf

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
)

type Status struct {
	Enabled     bool
	Version     string
	LastAttempt *time.Time
	LastSuccess *time.Time
	LastError   string
	Consecutive int
	Errors      int
	LastReport  Report
}

type Runner struct {
	Service *Service
	Log     *slog.Logger
	mu      sync.Mutex
	status  Status
	cancel  context.CancelFunc
}

func (r *Runner) Status() Status { r.mu.Lock(); defer r.mu.Unlock(); return r.status }

func (r *Runner) Current() *Service {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Service
}

// Configure publishes a complete client and account together. The same
// polling loop finishes its cancelled pass before it starts another.
func (r *Runner) Configure(cfg config.AudiobookshelfConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Service.Cfg == cfg {
		return
	}
	next := NewService(r.Service.Store, cfg)
	next.gate = r.Service.gate
	r.Service = next
	r.status = Status{Enabled: cfg.Enabled}
	if r.cancel != nil {
		r.cancel()
	}
}

func (r *Runner) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		r.mu.Lock()
		service := r.Service
		passCtx, cancel := context.WithCancel(ctx)
		r.cancel = cancel
		r.mu.Unlock()
		if service != nil && service.Cfg.Enabled {
			r.poll(passCtx, service)
		} else {
			<-passCtx.Done()
		}
		cancel()
	}
	return nil
}

func (r *Runner) poll(ctx context.Context, service *Service) {
	log := r.Log
	if log == nil {
		log = slog.Default()
	}
	cfg := service.Cfg
	poll := cfg.PollInterval.Duration()
	if poll <= 0 {
		poll = 30 * time.Second
	}
	r.mu.Lock()
	if ctx.Err() != nil {
		r.mu.Unlock()
		return
	}
	r.status.Enabled = true
	r.mu.Unlock()
	if version, err := service.Client.Version(ctx); err == nil {
		version = strings.ReplaceAll(version, cfg.APIKey, "[redacted]")
		if len(version) > 100 {
			version = version[:100]
		}
		r.mu.Lock()
		if ctx.Err() != nil {
			r.mu.Unlock()
			return
		}
		r.status.Version = version
		r.mu.Unlock()
		log.Info("audiobookshelf server", "version", version)
	}
	var previous Report
	wait := time.Duration(0)
	for {
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		at := time.Now().UTC()
		r.mu.Lock()
		if ctx.Err() != nil {
			r.mu.Unlock()
			return
		}
		r.status.LastAttempt = &at
		r.mu.Unlock()
		passCtx, cancel := context.WithTimeout(ctx, max(time.Minute, 12*cfg.Timeout.Duration()))
		report, err := service.Pass(passCtx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		bad := report.firstMalformed
		if report.Malformed > 0 && (report.Malformed != previous.Malformed || bad != previous.firstMalformed) {
			scrub := service.Client.scrub
			log.Warn("audiobookshelf skipped malformed records", "count", report.Malformed,
				"record", bad.kind, "item_id", scrub(bad.itemID), "session_id", scrub(bad.sessionID),
				"reason", scrub(bad.reason))
		}
		// A partial pass cannot tell us a previous rejection cleared.
		if report.Malformed > 0 || (err == nil && report.Failed == 0) {
			previous = report
		}
		r.mu.Lock()
		if ctx.Err() != nil {
			r.mu.Unlock()
			return
		}
		r.status.LastReport = report
		// Only a failure of the pass itself should slow unrelated books.
		if err != nil {
			r.status.LastError = strings.ReplaceAll(err.Error(), cfg.APIKey, "[redacted]")
			r.status.Consecutive++
			r.status.Errors += max(1, report.Failed)
			wait = poll
			for i := 1; i < r.status.Consecutive && wait < 30*time.Minute; i++ {
				wait *= 2
			}
			wait = min(wait, 30*time.Minute)
			log.Warn("audiobookshelf pass failed", "error", r.status.LastError, "retry_in", wait.String())
		} else {
			done := time.Now().UTC()
			r.status.LastSuccess, r.status.LastError, r.status.Consecutive = &done, "", 0
			if report.FirstError != nil {
				r.status.Errors += report.Failed
				r.status.LastError = strings.ReplaceAll(report.FirstError.Error(), cfg.APIKey, "[redacted]")
				log.Warn("audiobookshelf item failed", "item_id", report.FirstFailedItem, "errors", report.Failed, "error", r.status.LastError)
			}
			wait = poll
		}
		r.mu.Unlock()
	}
}
