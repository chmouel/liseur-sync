package webui

import (
	"net/url"
	"slices"
	"strings"

	"github.com/chmouel/liseur-sync/internal/store"
)

func childrenOf(items []store.Collection, parent string) []store.Collection {
	var children []store.Collection
	for _, c := range items {
		if c.Parent == parent {
			children = append(children, c)
		}
	}
	return children
}

// A sibling order replaces just those slots in the flat sync snapshot.
func reorderChildren(items []store.Collection, parent string, names []string) error {
	byName := map[string]store.Collection{}
	for _, c := range items {
		if c.Parent == parent {
			byName[c.Name] = c
		}
	}
	if len(names) != len(byName) {
		return store.ErrInvalidCollection
	}
	for i, c := range items {
		if c.Parent != parent {
			continue
		}
		first := names[0]
		next, ok := byName[first]
		if !ok {
			return store.ErrInvalidCollection
		}
		items[i] = next
		delete(byName, first)
		names = names[1:]
	}
	return nil
}

func reparent(items []store.Collection, from, to string) {
	for j, c := range items {
		if c.Parent == from {
			items[j].Parent = to
		}
	}
}

func appendWorks(dst *store.Collection, ids []string) {
	seen := map[string]bool{}
	for _, id := range dst.WorkIDs {
		seen[id] = true
	}
	for _, id := range ids {
		if !seen[id] {
			dst.WorkIDs = append(dst.WorkIDs, id)
			seen[id] = true
		}
	}
}

func editCollection(data *store.Collections, i int, f url.Values) (string, error) {
	source := data.Items[i]
	target := f.Get("destination")
	fresh := strings.TrimSpace(f.Get("new"))
	dest := collectionURL(source.Name) + "&notice=saved"
	switch f.Get("operation") {
	case "rename":
		data.Items[i].Name = fresh
		reparent(data.Items, source.Name, fresh)
		dest = collectionURL(fresh) + "&notice=saved"
	case "duplicate":
		data.Items = append(data.Items, store.Collection{Name: fresh, Parent: source.Parent, WorkIDs: slices.Clone(source.WorkIDs)})
		dest = collectionURL(fresh) + "&notice=duplicated"
	case "parent":
		if !f.Has("destination") {
			return "", store.ErrInvalidCollection
		}
		data.Items[i].Parent = target
	case "merge":
		j := collectionIndex(data.Items, target)
		if j < 0 || j == i || f.Get("confirm") != "yes" {
			return "", store.ErrInvalidCollection
		}
		survivor := &data.Items[j]
		appendWorks(survivor, source.WorkIDs)
		reparent(data.Items, source.Name, survivor.Name)
		dest = collectionURL(survivor.Name) + "&notice=merged"
		data.Items = slices.Delete(data.Items, i, i+1)
	case "delete":
		reparent(data.Items, source.Name, source.Parent)
		data.Items = slices.Delete(data.Items, i, i+1)
		dest = collectionNotice(source.Parent, "deleted")
	case "remove", "bulk":
		action := "remove"
		if f.Get("operation") == "bulk" {
			action = f.Get("change")
		}
		selected := map[string]bool{}
		for _, id := range f["work"] {
			selected[id] = true
		}
		var chosen []string
		for _, id := range source.WorkIDs {
			if selected[id] {
				chosen = append(chosen, id)
			}
		}
		if len(chosen) == 0 || len(chosen) != len(selected) {
			return "", store.ErrInvalidCollection
		}
		switch action {
		case "copy", "move":
			if fresh != "" {
				if target != "" {
					return "", store.ErrInvalidCollection
				}
				data.Items = append(data.Items, store.Collection{Name: fresh, WorkIDs: chosen})
			} else {
				j := collectionIndex(data.Items, target)
				if j < 0 || j == i {
					return "", store.ErrInvalidCollection
				}
				appendWorks(&data.Items[j], chosen)
			}
		case "remove":
			if f.Get("operation") == "bulk" && f.Get("confirm") != "yes" {
				return "", store.ErrInvalidCollection
			}
			action = "removed"
		default:
			return "", store.ErrInvalidCollection
		}
		if action != "copy" {
			data.Items[i].WorkIDs = slices.DeleteFunc(source.WorkIDs, func(id string) bool { return selected[id] })
		}
		dest = collectionNotice(source.Name, action)
	default:
		return "", store.ErrInvalidCollection
	}
	return dest, nil
}

func collectionNotice(name, notice string) string {
	q := url.Values{"notice": {notice}}
	if name != "" {
		q.Set("name", name)
	}
	return "collections?" + q.Encode()
}
