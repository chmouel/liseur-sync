package narrate

// Edition describes the languages and shared queue for a particular source EPUB.
type Edition struct {
	ReadingLanguage string        `json:"reading_language,omitempty"`
	Source          string        `json:"source"`
	Revision        string        `json:"revision,omitempty"`
	Languages       []string      `json:"languages,omitempty"`
	Job             string        `json:"job,omitempty"`
	Target          string        `json:"target,omitempty"`
	Quality         string        `json:"quality,omitempty"`
	State           string        `json:"state,omitempty"`
	Progress        *float64      `json:"progress,omitempty"`
	Queue           []Translation `json:"queue,omitempty"`
	Version         string        `json:"version,omitempty"`
}

type Translation struct {
	Language string `json:"language"`
	Quality  string `json:"quality"`
}

type EditionChange struct {
	Action, Source, Version, Job, Quality string
	Languages                             []string
}
