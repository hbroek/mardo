package browser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"mardo/internal/fetch"
	"mardo/internal/history"
)

func TestNavigatorURL(t *testing.T) {
	cfg := func(nav string) *SiteConfig {
		c := &SiteConfig{url: "https://x.test/.well-known/bonbon.json"}
		c.Mardo.Navigator = nav
		return c
	}
	for _, tc := range []struct {
		c    *SiteConfig
		want string
	}{
		{nil, ""},
		{cfg(""), ""},
		{cfg("/nav.md"), "https://x.test/nav.md"},
		{cfg("https://other.test/list.md"), ""},
		{cfg("http://x.test/list.md"), ""},
		{cfg("http://127.0.0.1:8080/"), ""},
		{cfg("javascript:alert(1)"), ""},
		{cfg("file:///etc/passwd"), ""},
	} {
		if got := tc.c.navigatorURL(); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.c, got, tc.want)
		}
	}
}

func TestPageOffersTheSitesNavigator(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/bonbon.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"mardo": {"navigator": "/nav.md"}}`))
	})
	mux.HandleFunc("/nav.md", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("- [Home](<https://x.test/>)\n")) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte("# A page\n"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	b := New(history.Open(""), fetch.NewFetcher(nil, nil))
	p := b.load(context.Background(), srv.URL+"/")
	if p.NavigatorURL != srv.URL+"/nav.md" {
		t.Fatalf("navigator: %q", p.NavigatorURL)
	}
	text, err := b.Navigator(context.Background(), p.NavigatorURL)
	if err != nil || text != "- [Home](<https://x.test/>)\n" {
		t.Fatalf("list: %q, %v", text, err)
	}
}

func TestWellKnownURLsOfAnAddressWithNoPath(t *testing.T) {
	for _, tc := range []struct{ page, want string }{
		{"https://x.test", "https://x.test/.well-known/bonbon.json"},
		{"https://x.test/", "https://x.test/.well-known/bonbon.json"},
	} {
		u, _ := url.Parse(tc.page)
		got := wellKnownURLs(u, "bonbon.json")
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s: %v, want [%s]", tc.page, got, tc.want)
		}
	}
}

func TestSignInChangesWhatTheSiteShows(t *testing.T) {
	signedIn := false
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/bonbon.json", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn {
			http.Error(w, "Sign in", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"mardo": {"navigator": "/nav.md"}}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte("# A page\n"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	b := New(history.Open(""), fetch.NewFetcher(nil, nil))
	if p := b.load(context.Background(), srv.URL+"/"); p.NavigatorURL != "" {
		t.Fatalf("before signing in: %q", p.NavigatorURL)
	}
	signedIn = true
	if p := b.load(context.Background(), srv.URL+"/"); p.NavigatorURL == "" {
		t.Error("a refusal was kept: the list is not found after signing in")
	}
	// and a kept "none" is dropped when a sign-in changes
	signedIn = false
	b.siteCfg.m = map[string]siteConfigItem{srv.URL + "/.well-known/bonbon.json": {nil, time.Now()}}
	signedIn = true
	b.ForgetSites()
	if p := b.load(context.Background(), srv.URL+"/"); p.NavigatorURL == "" {
		t.Error("ForgetSites did not make the next page look again")
	}
}

func TestAnOPMLAddressIsShownAsAListInBothModes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/x-opml; charset=utf-8")
		w.Write([]byte(`<?xml version="1.0"?><opml version="2.0"><head><title>My documents</title></head><body><outline text="home" type="link" url="https://x.test/home"/></body></opml>`))
	}))
	defer srv.Close()
	for _, bonbon := range []bool{false, true} {
		b := New(history.Open(""), fetch.NewFetcher(nil, nil))
		b.SetBonbon(bonbon)
		p := b.load(context.Background(), srv.URL+"/.well-known/toc.opml")
		if p.Kind != "markdown" || p.Title != "My documents" || !strings.Contains(p.HTML, `<a href="https://x.test/home"`) {
			t.Errorf("bonbon=%v: %s %q %s", bonbon, p.Kind, p.Title, p.HTML)
		}
	}
}
