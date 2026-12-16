package core

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"mardo/internal/bookmarks"
	"mardo/internal/fetch"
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

// DeleteSitePages deletes pages a site's list names, from the site's server, and returns how many went. Only pages on the
// same site as the list (navURL) are deleted, and the server decides whether each may be (Allow: DELETE and the reader's
// rights). It stops at the first page that is refused, so the count says how far it got.
func (a *Core) DeleteSitePages(navURL string, urls []string) (int, error) {
	nu, err := url.Parse(navURL)
	if err != nil || nu.Host == "" || (nu.Scheme != "http" && nu.Scheme != "https") {
		return 0, errors.New("the list is not a web address")
	}
	if len(urls) == 0 || len(urls) > 500 {
		return 0, errors.New("nothing to delete, or too many pages at once")
	}
	done := 0
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != nu.Scheme || u.Host != nu.Host {
			return done, fmt.Errorf("%s is not on the site of the list", raw)
		}
		res, err := a.fetcher.Get(a.ctx, u.String())
		if err != nil {
			return done, err
		}
		if res.Status == 404 || res.Status == 410 { // already gone
			continue
		}
		if !fetch.CanDelete(res) {
			allow := ""
			if res.Header != nil {
				allow = res.Header.Get("Allow")
			}
			if res.Status >= 400 {
				return done, fmt.Errorf("the site answered %d for %s, so it was not deleted (are you signed in to %s?)", res.Status, u.Path, u.Host)
			}
			return done, fmt.Errorf("the site does not let %s be deleted: it says Allow: %q, without DELETE", u.Path, allow)
		}
		etag := ""
		if res.Header != nil {
			etag = res.Header.Get("ETag")
		}
		if err := a.fetcher.Delete(a.ctx, u.String(), etag); err != nil {
			return done, err
		}
		a.pageMu.Lock()
		delete(a.pageCache, u.String())
		a.pageMu.Unlock()
		done++
	}
	return done, nil
}
