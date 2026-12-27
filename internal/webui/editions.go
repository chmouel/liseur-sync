package webui

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

type editionService interface {
	BookEdition(context.Context, string, string, bool) (narrate.Edition, bool, error)
	ChangeEdition(context.Context, string, string, narrate.EditionChange) (string, int, error)
	ServeEditionDownload(http.ResponseWriter, *http.Request, string, string)
}

type editionView struct {
	narrate.Edition
	ID                       string
	Completed, Paragraphs    int
	Available, Open, Upgrade bool
}

func (s *Server) editionView(id string, e narrate.Edition) editionView {
	v := editionView{Edition: e, ID: id}
	if e.Job != "" && s.productions != nil {
		if j, err := s.productions.engine.Get(e.Job); err == nil && j.Translation != nil {
			v.Completed, v.Paragraphs = j.Translation.Completed, j.Translation.Paragraphs
			v.Progress = j.ProgressPercent
			if e.State == "queued" && j.State == "running" {
				v.State = j.State
			}
		}
	}
	return v
}

func (v editionView) active() bool { return v.Job != "" || v.State == "submitting" }

func (v editionView) paused() bool { return v.State == "failed" || v.State == "cancelled" }

func (v editionView) progress() string {
	if v.Progress == nil {
		return ""
	}
	return jobPercent(*v.Progress)
}

func jobPercent(percent float64) string {
	if percent > 0 && percent < 1 {
		return fmt.Sprint(percent)
	}
	return fmt.Sprintf("%.0f", percent)
}

func (v editionView) status() string {
	switch v.State {
	case "cancelling":
		return "Cancelling " + languageName(v.Target)
	case "queued":
		return "Queued " + languageName(v.Target)
	default:
		return "Adding " + languageName(v.Target)
	}
}

func languageName(code string) string {
	switch code {
	case "":
		return "Original"
	case "tw":
		return "Twi"
	case "no":
		return "Norwegian"
	}
	if name := display.English.Tags().Name(language.Make(code)); name != "" {
		return name
	}
	return code
}

func (v editionView) summary() string {
	if v.Revision == "" {
		return "Original only"
	}
	var labels []string
	for _, l := range v.Languages {
		labels = append(labels, languageName(l))
	}
	return strings.Join(labels, ", ")
}

type editionLanguage struct{ Code, Name string }

var editionLanguages = func() []editionLanguage {
	first := []string{"en", "fr", "es", "de", "it", "pt-PT", "nl", "pl", "ru", "uk"}
	var choices []editionLanguage
	for _, code := range first {
		choices = append(choices, editionLanguage{code, languageName(code)})
	}
	for _, base := range language.Supported.BaseLanguages() {
		code := base.String()
		if len(code) != 2 || language.Make(code).String() != code || code == "zh" || code == "pt" || slices.Contains(first, code) {
			continue
		}
		choices = append(choices, editionLanguage{code, languageName(code)})
	}
	for _, code := range []string{"pt-BR", "zh-Hans", "zh-Hant"} {
		choices = append(choices, editionLanguage{code, languageName(code)})
	}
	slices.SortFunc(choices[len(first):], func(a, b editionLanguage) int { return strings.Compare(a.Name, b.Name) })
	return choices
}()

func (v editionView) choices() []editionLanguage {
	used := map[string]bool{}
	for _, code := range v.Languages {
		tag := language.Make(code)
		used[tag.String()] = true
		base, _ := tag.Base()
		used[base.String()] = true
	}
	for _, q := range v.Queue {
		used[q.Language] = true
	}
	if v.active() {
		used[v.Target] = true
	}
	var choices []editionLanguage
	for _, l := range editionLanguages {
		if !used[l.Code] {
			choices = append(choices, l)
		}
	}
	return choices
}

func (s *Server) languages(r *http.Request, u *store.User, book store.CatalogBook) *editionView {
	id := book.ID
	svc, ok := s.Downloads.(editionService)
	if !ok {
		return nil
	}
	ctx := r.Context()
	e, available, err := svc.BookEdition(ctx, u.ID, id, true)
	if err != nil {
		return nil
	}
	v := s.editionView(id, e)
	v.Available = available
	if v.Revision == "" && !available && !v.active() && !v.paused() {
		return nil
	}
	if available && v.Revision == "" && !v.active() {
		if f, size, err := content.NewFiles(s.St).OpenBook(ctx, book); err == nil {
			version, _ := epub.PackageVersion(ctx, f, size, s.Cfg.EPUBLimits())
			_ = f.Close()
			v.Upgrade = version == "2.0"
		}
	}
	if len(e.Languages) == 0 {
		if rel, err := s.St.CatalogBookRelationsForBooks(ctx, u.ID, []string{id}); err == nil && len(rel.Languages[id]) > 0 {
			v.Languages = rel.Languages[id][:1]
		}
	}
	v.Open = v.active() || v.paused() || r.URL.Query().Get("tab") == "languages"
	return &v
}

func (s *Server) handleLanguages(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	svc, ok := s.Downloads.(editionService)
	if !ok {
		http.NotFound(w, r)
		return
	}
	id := r.PathValue("id")
	w.Header().Set("Cache-Control", "private, no-store")
	if strings.HasSuffix(r.URL.Path, "/download") {
		svc.ServeEditionDownload(w, r, u.ID, id)
		return
	}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		if r.ParseForm() != nil || !checkCSRFValue(r.PostForm.Get("csrf"), a) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		form := r.PostForm
		c := narrate.EditionChange{
			Action: form.Get("operation"), Job: form.Get("job"),
			Version: form.Get("version"), Source: form.Get("source"),
			Languages: form["language"], Quality: form.Get("quality"),
		}
		switch c.Action {
		case "add", "retry":
			if form.Get("consent") != "yes" {
				http.Error(w, "Confirm the translation charges first.", http.StatusBadRequest)
				return
			}
		case "read", "cancel", "remove", "clear", "skip":
		default:
			http.Error(w, "Unknown translation action.", http.StatusBadRequest)
			return
		}
		back := "../" + url.PathEscape(id) + "?tab=languages#languages"
		_, code, err := svc.ChangeEdition(r.Context(), u.ID, id, c)
		if err != nil {
			if code == http.StatusNotFound && c.Action == "cancel" {
				if _, _, lookup := svc.BookEdition(r.Context(), u.ID, id, false); lookup == nil {
					s.uploadDone(w, r, back, "", "The translation has changed. Check its current status.")
					return
				}
			}
			if code == http.StatusNotFound || code == http.StatusForbidden {
				http.NotFound(w, r)
				return
			}
			s.uploadDone(w, r, back, "", "Could not update languages because "+err.Error()+".")
			return
		}
		if c.Action == "read" {
			back = "../" + url.PathEscape(id)
		}
		redirectRel(w, back, http.StatusSeeOther)
		return
	}
	prefix := bookPagePrefix(id)
	fragmentHTML(w)
	e, _, err := svc.BookEdition(r.Context(), u.ID, id, false)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v := s.editionView(id, e)
	if v.active() && v.Version == r.URL.Query().Get("version") {
		_ = editionProgress(prefix, v).Render(r.Context(), w)
		_ = editionStatusLink(v, true).Render(r.Context(), w)
		return
	}
	book, err := s.St.CatalogBookByID(r.Context(), u.ID, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	current := s.languages(r, u, book)
	if current == nil {
		w.Header().Set("HX-Refresh", "true")
		return
	}
	v = *current
	v.Open = true
	w.Header().Set("HX-Retarget", "#languages")
	_ = languagesCard(prefix, csrfFor(a), v).Render(r.Context(), w)
	_ = bookDownload(prefix, id, current, true).Render(r.Context(), w)
	_ = editionLink(prefix, csrfFor(a), v, true).Render(r.Context(), w)
}

func qualityName(q string) string {
	switch q {
	case "fast":
		return "Fast"
	case "standard":
		return "Standard"
	default:
		return "Literary"
	}
}

func (v editionView) defaultQuality() string {
	if v.paused() && v.Quality != "" {
		return v.Quality
	}
	return "literary"
}
