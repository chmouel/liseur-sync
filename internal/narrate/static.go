//go:build !cgo

package narrate

import (
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
)

func acoustic(config.NarrateConfig, string) (jobs.EngineProvider, func()) { return nil, func() {} }
