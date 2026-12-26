//go:build cgo

package narrate

import (
	"context"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"os"
)

type provider struct{ *ctc.ModelManager }

func (p provider) Acquire(ctx context.Context, lang string) (jobs.EmissionEngine, error) {
	return p.ModelManager.Acquire(ctx, lang)
}
func acoustic(c config.NarrateConfig, dir string) (jobs.EngineProvider, func()) {
	if os.MkdirAll(dir, 0700) != nil {
		return nil, func() {}
	}
	if ctc.InitORT(c.ORTLib) != nil {
		return nil, func() {}
	}
	m := &ctc.ModelManager{CacheDir: dir, ModelDir: c.ModelDir, ORTLibPath: c.ORTLib, AllowDownload: c.AllowDownload, Threads: c.Threads}
	return provider{m}, func() { _ = m.Close() }
}
