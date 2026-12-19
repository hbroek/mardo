package core

import (
	"path/filepath"
	"strings"
	"testing"

	"mardo/internal/fetch"
)

func TestOpenRequests(t *testing.T) {
	a := newCore(t, Config{})
	if got := a.TakeOpenRequests(); got == nil || len(got) != 0 {
		t.Fatalf("nothing queued: %#v", got)
	}
	QueueOpen(a, "/a/one.md")
	QueueOpen(a, "/a/two.md")
	if got := a.TakeOpenRequests(); len(got) != 2 || got[0] != "/a/one.md" {
		t.Errorf("queued = %v", got)
	}
	if got := a.TakeOpenRequests(); len(got) != 0 {
		t.Errorf("taken twice: %v", got)
	}
}

func TestOpenablePath(t *testing.T) {
	for arg, want := range map[string]bool{"notes.md": true, "/x/y.markdown": true, "/usr/bin/mardo": false, "--flag": false, "a.txt": true} {
		if _, ok := OpenablePath("/w", arg); ok != want {
			t.Errorf("OpenablePath(%q) = %v", arg, ok)
		}
	}
	if p, _ := OpenablePath("/w", "n.md"); p != filepath.Join("/w", "n.md") { // with backslashes on Windows
		t.Errorf("relative = %q", p)
	}
}

func TestOpenLink(t *testing.T) {
	for arg, want := range map[string]string{
		"mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md":       "https://example.com/a.md",
		"mardo://open/?url=https%3A%2F%2Fexample.com%2Fa%3Fx%3D1": "https://example.com/a?x=1",
		"MARDO://Open?url=http%3A%2F%2Flocalhost%3A8080%2F":       "http://localhost:8080/",
		"mardo:open?url=https%3A%2F%2Fexample.com%2F":             "https://example.com/",
		"mardo:///open?url=https%3A%2F%2Fexample.com%2F":          "https://example.com/",
		// not a page to show
		"mardo://open?url=file%3A%2F%2F%2Fetc%2Fpasswd":      "",
		"mardo://open?url=javascript%3Aalert(1)":             "",
		"mardo://open?url=mardo%3A%2F%2Fapp%2Findex.html":    "",
		"mardo://open?url=%2Fnotes.md":                       "",
		"mardo://open?url=https%3A%2F%2F":                    "",
		"mardo://open":                                       "",
		"mardo://delete?url=https%3A%2F%2Fexample.com%2F":    "",
		"mardo://open/more?url=https%3A%2F%2Fexample.com%2F": "",
		"https://example.com/":                               "",
		"notes.md":                                           "",
	} {
		got, ok := OpenLink(arg)
		if got != want || ok != (want != "") {
			t.Errorf("OpenLink(%q) = %q, %v; want %q", arg, got, ok, want)
		}
	}
	if _, ok := OpenLink("mardo://open?url=https%3A%2F%2Fexample.com%2F" + strings.Repeat("a", 9000)); ok {
		t.Error("a very long link was accepted")
	}
}

func TestOpenablePathTakesLinksAndFileAddresses(t *testing.T) {
	if p, ok := OpenablePath("/w", "mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md"); !ok || p != "https://example.com/a.md" {
		t.Errorf("link = %q, %v", p, ok)
	}
	doc := filepath.Join(t.TempDir(), "My Notes", "a.md")
	if p, ok := OpenablePath("/w", fetch.FileURL(doc)); !ok || p != doc {
		t.Errorf("file address = %q, %v; want %q", p, ok, doc)
	}
	if _, ok := OpenablePath("/w", "file://otherhost/a.md"); ok {
		t.Error("a file on another host was accepted")
	}
}
