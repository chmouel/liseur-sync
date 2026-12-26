package narrate

import (
	"context"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"io"
	"net/http"
	"os"
)

type Backend interface {
	Submit(context.Context, *os.File, io.Reader) (Job, error)
	SubmitTracks(context.Context, *os.File, []Track) (Job, error)
	Translate(context.Context, io.Reader, string, string) (Job, error)
	Status(context.Context, string) (Job, error)
	Control(context.Context, string, string) error
	Result(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}
type Server struct {
	Backend
	URL                     string
	Multilingual, Alignment bool
}

var ErrGone = jobs.ErrNotFound

type Job struct {
	ID         string
	State      string
	Stage      string
	WaitReason string   `json:"wait_reason"`
	Progress   *float64 `json:"progress_percent"`
	Position   int      `json:"queue_position"`
	ETA        *int     `json:"eta_seconds"`
	ExpiresAt  float64  `json:"expires_at"`
}

const MaxTracks = 1000

// Track opens one file at a time, even when streaming a whole book from Audiobookshelf.
// Path is set only for files verified on a local mount.
type Track struct {
	Path string
	Ext  string
	Open func(context.Context) (io.ReadCloser, error)
}

var WorkerClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
