package core

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"mardo/internal/fetch"
)

// maxImageBytes bounds a picture added to a page: the same ceiling the pictures of web services use.
const maxImageBytes = 15 << 20

// imageTypes are the pictures Mardo adds, by what their bytes are (not by their name), with the ending each gets.
var imageTypes = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}

// PickImage asks for a picture to add to the page and returns its path, or "" if the dialog is canceled.
func (a *Core) PickImage() (string, error) {
	return a.host.PickOpen("Add a picture", []Filter{{Name: "Pictures (*.png, *.jpg, *.gif, *.webp)", Pattern: "*.png;*.jpg;*.jpeg;*.gif;*.webp"}})
}

// AddImage adds the picture at path to the page pageURL and returns the address to write in the page: relative to it,
// as markdown wants it. A local page gets a copy in its own folder; a page on a server gets the picture sent to the
// address the page named for pictures, imagesURL (which must be on the same server). A picture of the same name is never replaced.
func (a *Core) AddImage(pageURL, imagesURL, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return "", err
	}
	return a.addImage(pageURL, imagesURL, filepath.Base(path), data)
}

// AddImageData is AddImage for a picture that has no file: one pasted from the clipboard. data is base64.
func (a *Core) AddImageData(pageURL, imagesURL, name, data string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", errors.New("the picture could not be read")
	}
	return a.addImage(pageURL, imagesURL, name, raw)
}

// addImage stores data as a picture for the page: beside a local page, or on the page's server.
func (a *Core) addImage(pageURL, imagesURL, name string, data []byte) (string, error) {
	u, err := url.Parse(pageURL)
	if err != nil {
		return "", err
	}
	if len(data) > maxImageBytes {
		return "", fmt.Errorf("the picture is larger than %d MB", maxImageBytes>>20)
	}
	kind := strings.SplitN(http.DetectContentType(data), ";", 2)[0]
	ending, ok := imageTypes[kind]
	if !ok {
		return "", errors.New("only PNG, JPEG, GIF and WebP pictures can be added")
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		return a.uploadImage(u, imagesURL, name, kind, data)
	}
	if u.Scheme != "file" {
		return "", errors.New("this page cannot keep pictures")
	}
	dir := filepath.Dir(fetch.FilePath(u)) // beside the page, as a picture on a web page goes in the page's own folder
	stem := imageStem(name)
	for n := 1; n < 1000; n++ {
		file := stem + ending
		if n > 1 {
			file = fmt.Sprintf("%s-%d%s", stem, n, ending)
		}
		out, err := os.OpenFile(filepath.Join(dir, file), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) // a taken name is skipped, never replaced
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, werr := out.Write(data)
		if cerr := out.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			os.Remove(out.Name())
			return "", werr
		}
		return url.PathEscape(file), nil
	}
	return "", errors.New("there are too many pictures with this name")
}

// imageStem is a picture's name made safe to store and link: lower case, letters and digits, with dashes between words,
// and no ending (the ending follows what the picture is).
func imageStem(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	base = strings.TrimSuffix(base, filepath.Ext(base))
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(base) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	if s := strings.TrimRight(b.String(), "-"); s != "" {
		return s
	}
	return "picture"
}

// uploadImage sends a picture to the server of the web page `page`, to the address the page named for pictures, and
// returns where it went as a link relative to the page (or its whole address when it is outside the page's folder).
func (a *Core) uploadImage(page *url.URL, imagesURL, name, kind string, data []byte) (string, error) {
	target, err := url.Parse(imagesURL)
	if err != nil || imagesURL == "" || target.Scheme != page.Scheme || target.Host != page.Host {
		return "", errors.New("this page cannot keep pictures")
	}
	stored, err := a.fetcher.UploadImage(a.ctx, target.String(), name, kind, data)
	if err != nil {
		return "", err
	}
	return relativeTo(page, stored), nil
}

// relativeTo is the address of `stored` as a link written in the page: its path below the page's folder, else the whole address.
func relativeTo(page *url.URL, stored string) string {
	s, err := url.Parse(stored)
	if err != nil || s.Host != page.Host || s.Scheme != page.Scheme {
		return stored
	}
	dir := page.Path[:strings.LastIndex(page.Path, "/")+1]
	if rest, ok := strings.CutPrefix(s.EscapedPath(), (&url.URL{Path: dir}).EscapedPath()); ok && rest != "" {
		return rest
	}
	return stored
}
