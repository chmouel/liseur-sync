package spotify

import (
	"context"
	"fmt"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiomap"
)

func (a Audiobook) Description() string {
	var parts []string
	if a.Edition != "" {
		parts = append(parts, a.Edition)
	}
	if len(a.Narrators) > 0 {
		parts = append(parts, "Read by "+strings.Join(a.Narrators, ", "))
	}
	return strings.Join(append(parts, a.Languages...), " · ")
}

func (c *Client) saved(ctx context.Context, token, title string) ([]Audiobook, error) {
	var out []Audiobook
	key := audiomap.TitleKey(title)
	for offset := 0; offset < 2000; {
		var page struct {
			Items []struct {
				apiAudiobook
				Audiobook *apiAudiobook `json:"audiobook"`
			}
			Next *string
		}
		endpoint := fmt.Sprintf("%s/v1/me/audiobooks?limit=50&offset=%d", c.apiBase(), offset)
		if err := c.getJSON(ctx, token, endpoint, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			book := &item.apiAudiobook
			if item.Audiobook != nil {
				book = item.Audiobook
			}
			if book.ID != "" && key != "" && audiomap.TitleKey(book.Name) == key {
				matched := book.toModel()
				matched.Saved = true
				out = append(out, matched)
			}
		}
		if page.Next == nil || *page.Next == "" {
			return out, nil
		}
		if len(page.Items) == 0 {
			break
		}
		offset += len(page.Items)
	}
	return nil, ErrIncompletePagination
}
