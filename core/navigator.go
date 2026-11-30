package core

import (
	"strings"

	"mardo/internal/bookmarks"
)

// NavItem is one row of a site's navigator: a folder (Items, no URL) or a bookmark.
type NavItem struct {
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	Items       []NavItem `json:"items"`
}

// Navigator reads the bookmark list a site offers (open markdown bookmark format) at rawURL, for the side panel.
// Only web addresses are kept as bookmarks.
func (a *Core) Navigator(rawURL string) ([]NavItem, error) {
	text, err := a.browser.Navigator(a.ctx, rawURL)
	if err != nil {
		return nil, err
	}
	root, err := bookmarks.ParseMarkdown(strings.NewReader(text))
	if err != nil {
		return nil, err
	}
	return navItems(root), nil
}

func navItems(f *bookmarks.ImportFolder) []NavItem {
	out := []NavItem{}
	if f == nil {
		return out
	}
	for _, sub := range f.Folders {
		out = append(out, NavItem{Name: sub.Name, Items: navItems(sub)})
	}
	for _, b := range f.Bookmarks {
		if !strings.HasPrefix(b.URL, "http://") && !strings.HasPrefix(b.URL, "https://") {
			continue
		}
		name := b.Title
		if name == "" {
			name = b.URL
		}
		out = append(out, NavItem{Name: name, URL: b.URL, Description: b.Description, Items: []NavItem{}})
	}
	return out
}
