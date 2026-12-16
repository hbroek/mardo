package fetch

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func linked(url string, links ...string) *Result {
	h := http.Header{}
	for _, l := range links {
		h.Add("Link", l)
	}
	return &Result{URL: url, Status: 200, Header: h}
}

func TestImageCollection(t *testing.T) {
	const types = `type="image/png, image/jpeg, image/gif, image/webp"`
	for name, c := range map[string]struct {
		res  *Result
		want string
	}{
		"relative, beside the edit link": {linked("https://x.test/u/me/trip/a", `</api/v1/files/7>; rel="edit", </u/me/trip/>; rel="collection"; `+types), "https://x.test/u/me/trip/"},
		"its own header":                 {linked("https://x.test/a", `<https://x.test/pics/>; rel="collection"; `+types), "https://x.test/pics/"},
		"a collection of pages":          {linked("https://x.test/a", `</docs/>; rel="collection"; type="text/markdown"`), ""},
		"no type":                        {linked("https://x.test/a", `</docs/>; rel="collection"`), ""},
		"another site":                   {linked("https://x.test/a", `<https://evil.test/p/>; rel="collection"; `+types), ""},
		"none":                           {linked("https://x.test/a", `</next>; rel=next`), ""},
		"a failed page":                  {&Result{URL: "https://x.test/a", Status: 404, Header: http.Header{"Link": {`</p/>; rel="collection"; ` + types}}}, ""},
		"a local file":                   {linked("file:///a.md", `</p/>; rel="collection"; `+types), ""},
	} {
		if got := ImageCollection(c.res); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestUploadImageSendsThePictureAndReadsWhereItWent(t *testing.T) {
	var gotType, gotSlug string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotType, gotSlug = r.Header.Get("Content-Type"), r.Header.Get("Slug")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Location", "/u/me/trip/beach-2.png") // relative, with the name it got
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	f := NewFetcher(nil, nil)
	where, err := f.UploadImage(context.Background(), srv.URL+"/u/me/trip/", "Strand é.png", "image/png", []byte("PNGDATA"))
	if err != nil || where != srv.URL+"/u/me/trip/beach-2.png" {
		t.Fatalf("got %q, %v", where, err)
	}
	if gotType != "image/png" || string(gotBody) != "PNGDATA" || gotSlug != "Strand%20%C3%A9.png" {
		t.Fatalf("sent %q %q %q", gotType, gotSlug, gotBody)
	}
}

func TestUploadImageTriesOnceMoreWhenBusy(t *testing.T) {
	defer func(old func(context.Context, time.Duration) error) { retryWait = old }(retryWait)
	var waited time.Duration
	retryWait = func(_ context.Context, d time.Duration) error { waited = d; return nil }
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Location", "a.png")
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	if _, err := NewFetcher(nil, nil).UploadImage(context.Background(), srv.URL+"/d/", "a.png", "image/png", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || waited != 5*time.Second {
		t.Fatalf("calls %d, waited %v", calls.Load(), waited)
	}
}

func TestUploadImageReportsBusyAfterTheSecondTry(t *testing.T) {
	defer func(old func(context.Context, time.Duration) error) { retryWait = old }(retryWait)
	retryWait = func(context.Context, time.Duration) error { return nil }
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	_, err := NewFetcher(nil, nil).UploadImage(context.Background(), srv.URL+"/d/", "a.png", "image/png", []byte("x"))
	if err == nil || !strings.Contains(err.Error(), "busy") || calls.Load() != 2 {
		t.Fatalf("%v after %d calls", err, calls.Load())
	}
}

func TestUploadImageShowsTheServersWords(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		io.WriteString(w, `{"type":"about:blank","title":"Picture too large","status":413,"detail":"Your plan allows pictures up to 1 MB.","code":"image_size","max":1048576}`)
	}))
	defer srv.Close()
	_, err := NewFetcher(nil, nil).UploadImage(context.Background(), srv.URL+"/d/", "a.png", "image/png", []byte("x"))
	if err == nil || err.Error() != "Picture too large: Your plan allows pictures up to 1 MB." {
		t.Fatalf("got %v", err)
	}
}

func TestUploadImageDoesNotFollowRedirectsOrOtherSites(t *testing.T) {
	var hit atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit.Store(true) }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect/" {
			http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
			return
		}
		w.Header().Set("Location", other.URL+"/a.png")
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	f := NewFetcher(nil, nil)
	if _, err := f.UploadImage(context.Background(), srv.URL+"/redirect/", "a.png", "image/png", []byte("x")); err == nil || hit.Load() {
		t.Fatalf("a redirect was followed or not reported: %v", err)
	}
	if _, err := f.UploadImage(context.Background(), srv.URL+"/d/", "a.png", "image/png", []byte("x")); err == nil {
		t.Fatal("a Location on another site was accepted")
	}
}
