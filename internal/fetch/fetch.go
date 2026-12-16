// Package fetch loads documents over http, https and file.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"mardo/internal/about"
	"mardo/internal/auth"
)

const (
	// Accept asks servers for markdown first.
	Accept = "text/markdown, text/x-markdown;q=0.9, application/rss+xml;q=0.5, application/atom+xml;q=0.5, text/plain;q=0.3, */*;q=0.1"

	// AcceptBonbon is what a Bonbon browser sends with every request for a page (see Fetcher.SetBonbon).
	AcceptBonbon = "text/markdown, text/x-opml"

	// AcceptHTML asks for the web page, for a site that has the same address answer with markdown or with HTML.
	AcceptHTML = "text/html, application/xhtml+xml;q=0.9, */*;q=0.1"

	MaxBody = 10 << 20
	Timeout = 15 * time.Second
)

// userAgent names Mardo and its release, and says it is a markdown browser, so a site owner can tell who is asking.
// It has no address: Mardo fetches what a person asks for, as a browser does, and a URL here marks a crawler.
var userAgent = "Mardo/" + about.Version + " (Markdown Browser)"

// Result is a fetched document.
type Result struct {
	URL         string // final URL after redirects
	Status      int
	ContentType string
	Body        []byte
	Header      http.Header // response headers (http only)

	WWWAuthenticate string // challenge sent with a 401, if any
}

// Authorizer attaches saved credentials to a request.
type Authorizer interface {
	Apply(req *http.Request)
}

// Fetcher loads documents, sending saved credentials and cookies.
type Fetcher struct {
	// Log records every exchange for the console.
	Log *Log

	client *http.Client
	auth   Authorizer
	bonbon atomic.Bool
}

// SetBonbon makes Get ask the way Bonbon does, for markdown and OPML only, so a server that answers one address
// with markdown or with HTML sends markdown.
func (f *Fetcher) SetBonbon(on bool) { f.bonbon.Store(on) }

// NewFetcher returns a Fetcher. auth and jar may be nil.
func NewFetcher(auth Authorizer, jar http.CookieJar) *Fetcher {
	f := &Fetcher{auth: auth, Log: NewLog()}
	f.client = &http.Client{
		Jar:       jar,
		Transport: &loggingTransport{base: http.DefaultTransport, log: f.Log},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			// Credentials belong to one origin: drop them, then add whatever
			// is saved for the redirect target.
			req.Header.Del("Authorization")
			req.Header.Del("Cookie")
			if auth != nil {
				auth.Apply(req)
			}
			return nil
		},
	}
	return f
}

var defaultFetcher = NewFetcher(nil, nil)

// Normalize turns address bar input into an absolute http, https, file or data URL.
func Normalize(input string) (*url.URL, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return nil, errors.New("empty address")
	}
	if strings.HasPrefix(s, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		s = filepath.Join(home, s[2:])
	}
	if filepath.IsAbs(s) || strings.HasPrefix(s, "/") {
		return fileURL(s), nil
	}
	if IsData(s) {
		return &url.URL{Scheme: "data", Opaque: s[5:]}, nil
	}
	if !strings.Contains(s, "://") {
		scheme := "https://"
		if h, err := url.Parse("//" + s); err == nil && auth.IsLoopbackHost(h.Hostname()) {
			scheme = "http://" // local servers rarely have TLS
		}
		s = scheme + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, err
	}
	switch u.Scheme {
	case "http", "https":
		if u.Host == "" {
			return nil, fmt.Errorf("missing host in %q", input)
		}
	case "file", "data":
	default:
		return nil, fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	return u, nil
}

// FileURL is the file address of a local path.
func FileURL(path string) string { return fileURL(path).String() }

func fileURL(path string) *url.URL {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") { // Windows drive path: C:/x -> /C:/x
		p = "/" + p
	}
	return &url.URL{Scheme: "file", Path: p}
}

// FilePath returns the local filesystem path for a file URL.
func FilePath(u *url.URL) string {
	return filePathFor(runtime.GOOS, u)
}

func filePathFor(goos string, u *url.URL) string {
	p := u.Path
	if goos == "windows" && len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:] // /C:/x -> C:/x
	}
	if goos == "windows" {
		p = strings.ReplaceAll(p, "/", `\`)
	}
	return p
}

// Get fetches rawURL with no credentials or cookies.
func Get(ctx context.Context, rawURL string) (*Result, error) {
	return defaultFetcher.Get(ctx, rawURL)
}

// Get fetches rawURL. A non-2xx status is not an error; the caller decides.
func (f *Fetcher) Get(ctx context.Context, rawURL string) (*Result, error) {
	u, err := Normalize(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme == "file" {
		return f.getFile(u)
	}
	if u.Scheme == "data" {
		return f.getData(u)
	}
	if f.bonbon.Load() {
		return f.getHTTP(ctx, u, AcceptBonbon)
	}
	return f.getHTTP(ctx, u, Accept)
}

// GetHTML is Get for the web page itself: a server that answers one address with markdown or with HTML, by
// what is asked for, sends the HTML.
func (f *Fetcher) GetHTML(ctx context.Context, rawURL string) (*Result, error) {
	u, err := Normalize(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme == "file" {
		return f.getFile(u)
	}
	if u.Scheme == "data" {
		return f.getData(u)
	}
	return f.getHTTP(ctx, u, AcceptHTML)
}

// GetImage fetches an image the way a page would, with the saved credentials
// and cookies of its server. Only http and https addresses are fetched.
func (f *Fetcher) GetImage(ctx context.Context, rawURL string) (*Result, error) {
	u, err := Normalize(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	return f.getHTTP(ctx, u, "image/avif,image/webp,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5")
}

func (f *Fetcher) getHTTP(ctx context.Context, u *url.URL, accept string) (*Result, error) {
	return f.getHTTPLimit(ctx, u, accept, MaxBody, Timeout)
}

// MaxDownload is the largest file Download keeps.
const MaxDownload = 200 << 20

// Download fetches a file the reader asked to save, with the saved credentials and cookies of its server.
// It takes any type of file, up to MaxDownload, and waits longer than a page does.
func (f *Fetcher) Download(ctx context.Context, rawURL string) (*Result, error) {
	u, err := Normalize(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	return f.getHTTPLimit(ctx, u, "*/*", MaxDownload, 5*time.Minute)
}

func (f *Fetcher) getHTTPLimit(ctx context.Context, u *url.URL, accept string, limit int, timeout time.Duration) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", userAgent)
	if f.auth != nil {
		f.auth.Apply(req)
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := readCapped(resp.Body, limit)
	if err != nil {
		return nil, err
	}
	return &Result{
		URL:         resp.Request.URL.String(),
		Status:      resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		Body:        body,
		Header:      resp.Header,

		WWWAuthenticate: resp.Header.Get("Www-Authenticate"),
	}, nil
}

func (f *Fetcher) getFile(u *url.URL) (res *Result, err error) {
	start := time.Now()
	var size int64
	defer func() { f.Log.logFile(u.String(), size, start, err) }()

	file, err := os.Open(FilePath(u))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	body, err := readCapped(file, MaxBody)
	if err != nil {
		return nil, err
	}
	size = int64(len(body))
	ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(u.Path)))
	if isMarkdownExt(u.Path) {
		ct = "text/markdown; charset=utf-8"
	}
	h := http.Header{}
	if info, err := file.Stat(); err == nil {
		h.Set("ETag", fileTag(info))
	}
	return &Result{URL: u.String(), Status: http.StatusOK, ContentType: ct, Body: body, Header: h}, nil
}

func readCapped(r io.Reader, limit int) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(body) > limit {
		return nil, fmt.Errorf("page larger than %d MB", limit>>20)
	}
	return body, nil
}

// IsMarkdown reports whether a response should be rendered as markdown.
// text/plain counts, because many hosts (e.g. raw GitHub) serve .md that way.
func IsMarkdown(contentType string) bool {
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	switch mt {
	case "text/markdown", "text/x-markdown", "text/plain":
		return true
	}
	return false
}

// IsBonbonMarkdown is the stricter rule of Bonbon mode: a page is text/markdown, or a text/plain or generic
// binary answer for an address that ends in .md or .markdown. Nothing else is a page.
func IsBonbonMarkdown(contentType, urlPath string) bool {
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	switch mt {
	case "text/markdown", "text/x-markdown":
		return true
	case "text/plain", "application/octet-stream", "binary/octet-stream":
		return isMarkdownExt(urlPath)
	}
	return false
}

func isMarkdownExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return true
	}
	return false
}
