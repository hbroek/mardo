package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ImageTypes are the pictures that can be added to a page, by media type.
var ImageTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

const (
	// uploadTimeout is longer than a page's: a picture can be 15 MB on a slow line.
	uploadTimeout = 2 * time.Minute
	// maxRetryWait is the longest Retry-After Mardo sits through before it tries once more.
	maxRetryWait = 30 * time.Second
)

// ImageCollection is where pictures for a page can be added: the Link rel="collection" address of its response that
// says it takes pictures (type="image/png, image/jpeg, …"), resolved against the page and on the page's own server.
// It is "" when the page offers none. The server only sends it to someone who may add.
func ImageCollection(res *Result) string {
	if res == nil || res.Status >= 400 || res.Header == nil {
		return ""
	}
	base, err := url.Parse(res.URL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") {
		return ""
	}
	for _, v := range res.Header.Values("Link") {
		for _, l := range parseLinks(v) {
			if !hasRel(l.rel, "collection") || !takesImages(l.typ) {
				continue
			}
			target, err := base.Parse(l.href)
			if err == nil && target.Scheme == base.Scheme && target.Host == base.Host {
				return target.String()
			}
		}
	}
	return ""
}

// takesImages says whether a type parameter ("image/png, image/jpeg") names a picture type Mardo adds.
func takesImages(typ string) bool {
	for _, t := range strings.Split(typ, ",") {
		t = strings.ToLower(strings.TrimSpace(t))
		for _, ok := range ImageTypes {
			if t == ok {
				return true
			}
		}
	}
	return false
}

// retryWait waits d, or until ctx is done. It is a variable so a test need not sit through a Retry-After.
var retryWait = func(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// UploadImage adds a picture to the collection at rawURL with POST (RFC 5023 §9: the picture as the body, its media
// type, a Slug for the name wanted), with the saved credentials, and returns the picture's address from Location,
// resolved against rawURL, which must be on the same server. contentType is one of ImageTypes. A server that is busy
// (503 with Retry-After) is asked once more after the wait it names.
func (f *Fetcher) UploadImage(ctx context.Context, rawURL, name, contentType string, data []byte) (string, error) {
	u, err := Normalize(rawURL)
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("pictures can only be added to http and https pages")
	}
	ctx, cancel := context.WithTimeout(ctx, uploadTimeout)
	defer cancel()
	for attempt := 0; ; attempt++ {
		resp, answer, err := f.postImage(ctx, u, name, contentType, data)
		if err != nil {
			return "", err
		}
		if resp.StatusCode == http.StatusServiceUnavailable && attempt == 0 {
			if wait, ok := retryAfter(resp.Header.Get("Retry-After")); ok {
				if err := retryWait(ctx, wait); err != nil {
					return "", err
				}
				continue
			}
		}
		if err := redirected(resp, "the picture"); err != nil {
			return "", err
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return "", uploadRefusal(resp.StatusCode, answer)
		}
		where := resp.Header.Get("Location")
		if where == "" {
			return "", errors.New("the server stored the picture but did not say where it is")
		}
		target, err := u.Parse(where)
		if err != nil || target.Host != u.Host || target.Scheme != u.Scheme {
			return "", errors.New("the server stored the picture but named an address on another site, which is not used")
		}
		return target.String(), nil
	}
}

func (f *Fetcher) postImage(ctx context.Context, u *url.URL, name, contentType string, data []byte) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Slug", url.PathEscape(name)) // the name wanted, percent-encoded as RFC 5023 asks
	req.Header.Set("User-Agent", userAgent)
	if f.auth != nil {
		f.auth.Apply(req)
	}
	resp, err := f.writeClient().Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return resp, answer, nil
}

// retryAfter reads a Retry-After of seconds (the form a busy server sends). It says no for anything else or a wait
// longer than Mardo would sit through.
func retryAfter(v string) (time.Duration, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 || time.Duration(n)*time.Second > maxRetryWait {
		return 0, false
	}
	return time.Duration(n) * time.Second, true
}

// uploadRefusal is the error for a picture the server did not take. A problem document (RFC 9457) is shown as the
// server wrote it, its title and detail, since that is where a plan limit or a size is said in words.
func uploadRefusal(status int, body []byte) error {
	var p struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	if json.Unmarshal(body, &p) == nil && (p.Title != "" || p.Detail != "") {
		switch {
		case p.Title == "":
			return errors.New(p.Detail)
		case p.Detail == "" || p.Detail == p.Title:
			return errors.New(p.Title)
		}
		return fmt.Errorf("%s: %s", p.Title, p.Detail)
	}
	if status == http.StatusServiceUnavailable {
		return errors.New("the server is busy with other pictures; try again in a moment")
	}
	return refusal("add the picture", status, body)
}
