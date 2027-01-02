package webui

import (
	"cmp"
	"net/url"
	"slices"
	"strings"

	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

func collectionPickerURL(id, back string) string {
	return "collections?" + url.Values{"mode": {"book"}, "book": {id}, "back": {back}}.Encode()
}

func collectionBack(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.User != nil || u.Fragment != "" {
		return ""
	}
	path := u.Path
	if path != "library" {
		parts := strings.Split(path, "/")
		if len(parts) != 3 || parts[0] != "folders" || parts[2] != "search" || parts[1] == "" || parts[1] == "." || parts[1] == ".." || strings.ContainsAny(parts[1], "\\%\x00") {
			return ""
		}
		path = "folders/" + url.PathEscape(parts[1]) + "/search"
	}
	if q := u.Query().Encode(); q != "" {
		path += "?" + q
	}
	return path
}

func (v *collectionView) hierarchy() {
	v.Children = childrenOf(v.Items, v.Name)
	v.Counts = map[string]int{}
	v.Parents = map[string]string{}
	for _, c := range v.Items {
		v.Counts[c.Parent]++
		v.Parents[c.Name] = c.Parent
	}
	for parent := v.Current.Parent; parent != ""; parent = v.Parents[parent] {
		v.Ancestors = append(v.Ancestors, parent)
	}
	slices.Reverse(v.Ancestors)
	if v.Mode == "merge" || v.Mode == "parent" {
		for _, c := range v.Items {
			if v.Mode == "parent" && c.Name == v.Current.Parent {
				continue
			}
			eligible := true
			for p := c.Name; p != ""; p = v.Parents[p] {
				if p == v.Name {
					eligible = false
					break
				}
			}
			if eligible {
				v.Targets = append(v.Targets, c)
			}
		}
	}
}

func (v collectionView) label(name string) string {
	if name == "" {
		return "Top level"
	}
	path := []string{name}
	for p := v.Parents[name]; p != ""; p = v.Parents[p] {
		path = append(path, p)
	}
	slices.Reverse(path)
	return strings.Join(path, " / ")
}

func collectionSort(s string) string {
	switch s {
	case "title", "author", "added", "progress":
		return s
	}
	return ""
}

func (v *collectionView) readingList(states map[string]store.WorkReading, catalog []store.CollectionBook) {
	var readable []SeriesVolume
	for _, b := range v.Books {
		rd := states[b.WorkID]
		vol := SeriesVolume{BookID: b.ID, WorkID: b.WorkID, Title: b.Title, Author: b.Author, CanRead: b.ID != "" && isEPUB(b.MediaType)}
		if b.ID != "" {
			vol.Status = rd.Resolve()
			if rd.HasPosition && vol.Status != reading.StatusUnread {
				vol.Progression = &rd.Progression
			}
			if vol.Finished() {
				v.Finished++
			}
			if vol.CanRead {
				readable = append(readable, vol)
			}
		}
		v.Volumes = append(v.Volumes, vol)
	}
	v.Next = nextUpVolume(readable)
	if v.Sort == "" {
		return
	}
	rank := map[string]int{}
	if v.Sort == "added" {
		for i, b := range catalog {
			rank[b.ID] = i
		}
	}
	progress := func(b SeriesVolume) float64 {
		if b.Finished() {
			return 2
		}
		if b.Progression != nil {
			return *b.Progression
		}
		return 0
	}
	slices.SortStableFunc(v.Volumes, func(a, b SeriesVolume) int {
		if a.BookID == "" || b.BookID == "" {
			return cmp.Compare(len(b.BookID), len(a.BookID))
		}
		switch v.Sort {
		case "added":
			return cmp.Compare(rank[a.BookID], rank[b.BookID])
		case "progress":
			return cmp.Compare(progress(b), progress(a))
		case "author":
			return strings.Compare(store.FoldForSearch(a.Author), store.FoldForSearch(b.Author))
		default:
			return strings.Compare(store.FoldForSearch(a.Title), store.FoldForSearch(b.Title))
		}
	})
}
