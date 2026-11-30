package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConsoleKeepsTextBodiesAndHidesSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/img" {
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("\x89PNG not text"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"hello": "world", "access_token": "s3cret"}`))
	}))
	defer srv.Close()
	f := NewFetcher(nil, nil)
	if _, err := f.Get(context.Background(), srv.URL+"/x"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Get(context.Background(), srv.URL+"/img"); err != nil {
		t.Fatal(err)
	}
	var got []Entry
	for _, e := range f.Log.Entries() {
		got = append(got, e)
	}
	if len(got) < 2 {
		t.Fatalf("entries: %+v", got)
	}
	if b := got[0].RespBody; !strings.Contains(b, `"hello": "world"`) || strings.Contains(b, "s3cret") || !strings.Contains(b, "[redacted]") {
		t.Errorf("text body: %q", b)
	}
	if got[1].RespBody != "" {
		t.Errorf("a picture is not shown: %q", got[1].RespBody)
	}
}

func TestHideSecretsInAForm(t *testing.T) {
	got := hideSecrets("grant_type=authorization_code&code=abc&code_verifier=xyz&client_id=mardo")
	if strings.Contains(got, "abc") || strings.Contains(got, "xyz") || !strings.Contains(got, "client_id=mardo") || !strings.Contains(got, "grant_type=authorization_code") {
		t.Errorf("%q", got)
	}
}
