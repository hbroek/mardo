package core

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mardo/internal/fetch"
)

// png is the smallest picture that sniffs as a PNG.
var png = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 32)...)

func TestAddImageCopiesIntoThePagesFolder(t *testing.T) {
	dir := t.TempDir()
	page := fetch.FileURL(filepath.Join(dir, "trip.md"))
	src := filepath.Join(t.TempDir(), "My Beach.PNG")
	os.WriteFile(src, png, 0o644)
	a := &Core{}
	got, err := a.AddImage(page, "", src)
	if err != nil || got != "my-beach.png" {
		t.Fatalf("got %q, %v", got, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "my-beach.png")); !bytes.Equal(b, png) {
		t.Fatal("the picture was not copied")
	}
	again, err := a.AddImage(page, "", src) // the same name keeps both
	if err != nil || again != "my-beach-2.png" {
		t.Fatalf("second: %q, %v", again, err)
	}
}

func TestAddImageNeverReplaces(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.png"), []byte("mine"), 0o644)
	if _, err := (&Core{}).addImage(fetch.FileURL(filepath.Join(dir, "p.md")), "", "a.png", png); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.png")); string(b) != "mine" {
		t.Fatalf("the existing picture was changed: %q", b)
	}
}

func TestAddImageJudgesTheBytesNotTheName(t *testing.T) {
	page := fetch.FileURL(filepath.Join(t.TempDir(), "p.md"))
	if _, err := (&Core{}).addImage(page, "", "fake.png", []byte("<script>alert(1)</script>")); err == nil {
		t.Fatal("a text file named .png was accepted")
	}
	got, err := (&Core{}).addImage(page, "", "x.gif", png) // the ending follows what it is
	if err != nil || got != "x.png" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := (&Core{}).addImage(page, "", "big.png", append(png, make([]byte, maxImageBytes)...)); err == nil {
		t.Fatal("an oversize picture was accepted")
	}
}

func TestAddImageNeedsTheAddressTheWebPageNamed(t *testing.T) {
	if _, err := (&Core{}).addImage("https://example.com/a.md", "", "a.png", png); err == nil {
		t.Fatal("a web page with no address for pictures was accepted")
	}
	if _, err := (&Core{}).addImage("https://example.com/a.md", "https://evil.test/p/", "a.png", png); err == nil {
		t.Fatal("an address on another site was accepted")
	}
	if _, err := (&Core{}).addImage("ftp://example.com/a.md", "ftp://example.com/p/", "a.png", png); err == nil {
		t.Fatal("another kind of address was accepted")
	}
}

func TestAddImageToAWebPage(t *testing.T) {
	var gotSlug, gotType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSlug, gotType = r.Header.Get("Slug"), r.Header.Get("Content-Type")
		w.Header().Set("Location", "/u/me/trip/beach-2.png")
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	a := &Core{ctx: context.Background(), fetcher: fetch.NewFetcher(nil, nil)}
	got, err := a.AddImageData(srv.URL+"/u/me/trip/notes", srv.URL+"/u/me/trip/", "beach.png", base64.StdEncoding.EncodeToString(png))
	if err != nil || got != "beach-2.png" || gotSlug != "beach.png" || gotType != "image/png" {
		t.Fatalf("got %q, %v (slug %q, type %q)", got, err, gotSlug, gotType)
	}
}

func TestRelativeTo(t *testing.T) {
	page, _ := url.Parse("https://x.test/u/me/trip/notes")
	for stored, want := range map[string]string{
		"https://x.test/u/me/trip/beach.png":     "beach.png",
		"https://x.test/u/me/trip/sub/a%20b.png": "sub/a%20b.png",
		"https://x.test/u/me/other/beach.png":    "https://x.test/u/me/other/beach.png",
		"https://other.test/u/me/trip/beach.png": "https://other.test/u/me/trip/beach.png",
	} {
		if got := relativeTo(page, stored); got != want {
			t.Errorf("%s: got %q, want %q", stored, got, want)
		}
	}
}

func TestAddImageDataFromTheClipboard(t *testing.T) {
	dir := t.TempDir()
	got, err := (&Core{}).AddImageData(fetch.FileURL(filepath.Join(dir, "p.md")), "", "image.png", base64.StdEncoding.EncodeToString(png))
	if err != nil || got != "image.png" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := (&Core{}).AddImageData("file:///x/p.md", "", "a.png", "!!not base64"); err == nil {
		t.Fatal("bad data was accepted")
	}
}

func TestImageStem(t *testing.T) {
	for in, want := range map[string]string{
		"Beach Day.JPG": "beach-day", "../../etc/passwd": "passwd", "a b  c.png": "a-b-c", "  .png": "picture", "über_cool!.webp": "über-cool", `C:\x\y z.gif`: "y-z",
	} {
		if got := imageStem(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if strings.ContainsAny(imageStem("a/b\\c"), "/\\") {
		t.Error("a separator is left")
	}
}
