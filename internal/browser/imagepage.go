package browser

import (
	"fmt"
	"mime"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"mardo/internal/fetch"
	"mardo/internal/page"
	"mardo/internal/render"
)

// imageExtensions are what a file name says about a picture, for a file on this computer.
var imageExtensions = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp"}

// imagePage shows an address that is a picture (png, jpeg, gif or webp) as a page of its own: markdown that holds the
// picture, drawn the way any picture of a page is (so a private picture goes with the saved credentials, and a local
// one is read from disk). It says no for anything else.
func imagePage(p page.Page, res *fetch.Result, base *url.URL) (page.Page, bool) {
	kind, _, _ := mime.ParseMediaType(res.ContentType)
	if base.Scheme == "file" {
		kind = imageExtensions[strings.ToLower(filepath.Ext(base.Path))]
	}
	known := false
	for _, t := range fetch.ImageTypes {
		known = known || kind == t
	}
	if !known {
		return p, false
	}
	name := path.Base(base.Path)
	if n, err := url.PathUnescape(name); err == nil {
		name = n
	}
	if name == "" || name == "." || name == "/" {
		name = base.Host
	}
	src := fmt.Sprintf("![%s](<%s>)\n", pictureAlt(name), pictureAddress(base))
	html, _, err := render.MarkdownWith([]byte(src), base, nil)
	if err != nil {
		p.Kind, p.Error = page.KindError, err.Error()
		return p, true
	}
	p.Kind, p.HTML, p.Source, p.Title = page.KindMarkdown, html, src, name
	p.ContentType = kind
	return p, true
}

// pictureAlt is a file name made safe to sit between ![ and ]: nothing in it can be read as markdown.
func pictureAlt(name string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '[', ']', '\\', '`', '*', '_', '<', '>', '!', '(', ')', '&', '#', '|', '~':
			return -1
		case '\n', '\r', '\t':
			return ' '
		}
		return r
	}, name)
}

// pictureAddress is the address written between < and >: what could end it, or start something else, is percent-encoded,
// the query included (an address is the server's to choose, and a picture can be at one that holds a >).
func pictureAddress(u *url.URL) string {
	return strings.NewReplacer("<", "%3C", ">", "%3E", "\\", "%5C", " ", "%20", "(", "%28", ")", "%29", "\n", "%0A", "\r", "%0D", "\t", "%09", "`", "%60").Replace(u.String())
}
