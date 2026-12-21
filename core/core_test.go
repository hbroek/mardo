package core

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"mardo/internal/ai"
	"mardo/internal/auth"
	"mardo/internal/bookmarks"
	"mardo/internal/browser"
	"mardo/internal/fetch"
	"mardo/internal/history"
	"mardo/internal/page"
	"mardo/internal/settings"
)

// miniLinkaGoGo answers just enough of the API for the storage settings flow.
type miniLinkaGoGo struct {
	mu      sync.Mutex
	folders []map[string]any
	urls    []map[string]any
}

func (m *miniLinkaGoGo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.Header.Get("Authorization") != "Bearer lgg_good" {
		w.WriteHeader(401)
		w.Write([]byte(`{"detail":"Invalid API key"}`))
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1")
	var body map[string]any
	json.NewDecoder(r.Body).Decode(&body)
	switch r.Method + " " + path {
	case "GET /folders":
		json.NewEncoder(w).Encode(m.folders)
	case "POST /folders":
		f := map[string]any{"id": len(m.folders) + 10, "name": body["name"], "folder_id": body["folder_id"]}
		m.folders = append(m.folders, f)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(f)
	case "GET /urls":
		json.NewEncoder(w).Encode(map[string]any{"bookmarks": append([]map[string]any{}, m.urls...)})
	case "POST /urls":
		u := map[string]any{"id": len(m.urls) + 100, "url": body["url"], "title": body["title"], "folder_id": body["folder_id"]}
		m.urls = append(m.urls, u)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(u)
	default:
		w.WriteHeader(404)
		w.Write([]byte(`{"detail":"not found"}`))
	}
}

func testApp(t *testing.T, api *miniLinkaGoGo) *Core {
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	a := &Core{
		host:         noHost{},
		auth:         auth.NewManager(&auth.MemorySecrets{}, ""),
		bookmarks:    bookmarks.NewMemory(),
		settings:     settings.Settings{Bookmarks: settings.Backend{Backend: "memory"}},
		settingsPath: filepath.Join(dir, "settings.json"),
		lggURL:       srv.URL + "/api/v1",
	}
	// Registered after TempDir, so it runs first: Windows cannot delete an open database.
	t.Cleanup(func() {
		a.bmMu.Lock()
		defer a.bmMu.Unlock()
		if a.bookmarks != nil {
			a.bookmarks.Close()
		}
	})
	return a
}

// newCore starts a core with its files in a folder of its own, and closes its database before the folder
// is deleted: Windows cannot delete a file that is open.
func newCore(t *testing.T, cfg Config) *Core {
	t.Helper()
	cfg.Dir = t.TempDir()
	a := New(cfg)
	t.Cleanup(func() {
		a.bmMu.Lock()
		defer a.bmMu.Unlock()
		if a.bookmarks != nil {
			a.bookmarks.Close()
		}
	})
	return a
}

func TestUseLinkaGoGoCreatesAndUsesRootFolder(t *testing.T) {
	api := &miniLinkaGoGo{folders: []map[string]any{{"id": 1, "name": "Existing", "folder_id": 0}}}
	a := testApp(t, api)

	folders, err := a.LinkaGoGoFolders("lgg_good")
	if err != nil || len(folders) != 1 || folders[0].Name != "Existing" {
		t.Fatalf("folders = %+v, %v", folders, err)
	}
	if a.BookmarkSettings().Connected {
		t.Error("listing folders with a typed key must not save the key")
	}

	if err := a.UseLinkaGoGo("lgg_good", "", "Markdown Browser"); err != nil {
		t.Fatal(err)
	}
	st := a.BookmarkSettings()
	if st.Backend != "linkagogo" || st.Root != "11" || !st.Connected || st.Error != "" {
		t.Errorf("settings = %+v", st)
	}
	saved := settings.Load(a.settingsPath, t.TempDir())
	if saved.Bookmarks.Backend != "linkagogo" || saved.Bookmarks.Config["root"] != "11" {
		t.Errorf("settings.json = %+v", saved)
	}
	if data, _ := readFile(a.settingsPath); strings.Contains(data, "lgg_good") {
		t.Errorf("the API key must never be written to settings.json:\n%s", data)
	}

	// The saved key now signs requests, and bookmarks land in the new folder.
	if _, err := a.SaveBookmark(bookmarks.Bookmark{Title: "Go", URL: "https://go.dev/"}); err != nil {
		t.Fatal(err)
	}
	if len(api.urls) != 1 || api.urls[0]["folder_id"] != float64(11) && api.urls[0]["folder_id"] != 11 {
		t.Errorf("server bookmarks = %+v", api.urls)
	}
	if got, err := a.BookmarksIn(""); err != nil || len(got) != 1 || got[0].Title != "Go" {
		t.Errorf("BookmarksIn = %+v, %v", got, err)
	}
}

func TestUseLinkaGoGoRejectsBadKeyAndChangesNothing(t *testing.T) {
	api := &miniLinkaGoGo{}
	a := testApp(t, api)
	err := a.UseLinkaGoGo("lgg_wrong", "", "Markdown Browser")
	if err == nil || !strings.Contains(err.Error(), "rejected the API key") {
		t.Fatalf("err = %v", err)
	}
	if st := a.BookmarkSettings(); st.Backend != "memory" || st.Connected {
		t.Errorf("a failed switch changed things: %+v", st)
	}
	if len(api.folders) != 0 {
		t.Errorf("a folder was created with a bad key: %+v", api.folders)
	}
	if _, err := a.LinkaGoGoFolders("bad key\nwith lines"); err == nil {
		t.Error("a key with whitespace should be refused")
	}
	if err := a.UseLinkaGoGo("lgg_good", "999", ""); err == nil || !strings.Contains(err.Error(), "no longer exists") {
		t.Errorf("unknown root folder: %v", err)
	}
	if _, err := a.BookmarksIn(""); err != nil {
		t.Errorf("the previous storage must keep working: %v", err)
	}
}

func TestUseLocalBookmarks(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	dir := filepath.Dir(a.settingsPath)
	a.settings = settings.Settings{Bookmarks: settings.Backend{Backend: "linkagogo"}}
	if err := a.switchBookmarks("sqlite", bookmarks.Config{"path": filepath.Join(dir, "b.db")}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveBookmark(bookmarks.Bookmark{Title: "Local", URL: "https://l.test/"}); err != nil {
		t.Fatal(err)
	}
	if err := a.UseLocalBookmarks(); err != nil { // keeps the custom file
		t.Fatal(err)
	}
	if got, _ := a.BookmarksIn(""); len(got) != 1 {
		t.Errorf("custom sqlite path was lost: %+v", got)
	}
	if a.BookmarkSettings().Backend != "sqlite" {
		t.Errorf("settings = %+v", a.BookmarkSettings())
	}
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}

// aiServer answers chat completions with `reply` and records the last request.
func aiServer(t *testing.T, reply string, got *string, auth *string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		if got != nil {
			*got = string(data)
		}
		if auth != nil {
			*auth = r.Header.Get("Authorization")
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": reply}}}})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func pageServer(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, `<title>Async Rust</title><script>evil()</script><h1>Async</h1><p>Futures are lazy.</p>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestSaveAIKeepsKeyOutOfSettingsAndNeedsConsentForRemote(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)

	// A server that is not on this computer needs consent.
	err := a.SaveAI(AIInput{Preset: "openai", BaseURL: "https://api.openai.com/v1", Model: "m"}, "sk-secret")
	if err == nil || !strings.Contains(err.Error(), "allow sending") {
		t.Fatalf("remote without consent: %v", err)
	}
	if err := a.SaveAI(AIInput{Preset: "openai", BaseURL: "https://api.openai.com/v1", Model: "m"}, ""); err == nil {
		t.Error("a preset that needs a key was saved without one")
	}
	if err := a.SaveAI(AIInput{Preset: "openai", BaseURL: "https://api.openai.com/v1", Model: "m", Consent: true}, "sk-secret"); err != nil {
		t.Fatal(err)
	}
	info := a.AISettings()
	if !info.Configured || !info.HasKey || !info.Consented || info.Model != "m" {
		t.Errorf("info = %+v", info)
	}
	data, _ := readFile(a.settingsPath)
	if strings.Contains(data, "sk-secret") || !strings.Contains(data, "api.openai.com") {
		t.Errorf("settings.json = %s", data)
	}
	// A saved key is reused when the dialog is saved again without typing one.
	if err := a.SaveAI(AIInput{Preset: "openai", BaseURL: "https://api.openai.com/v1", Model: "m2", Consent: true}, ""); err != nil {
		t.Errorf("resave: %v", err)
	}
}

func TestAIFeaturesNeedAProvider(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	if _, err := a.SummarizePage("", "https://x.test/"); err == nil || !strings.Contains(err.Error(), "AI") {
		t.Errorf("SummarizePage without a provider: %v", err)
	}
}

func TestSummarizeAndSuggestUseThePageText(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	var sent, authHeader string
	llm := aiServer(t, "- **Futures** are lazy", &sent, &authHeader)
	pages := pageServer(t)
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil { // loopback: no consent, no key
		t.Fatal(err)
	}

	sum, err := a.SummarizePage("", pages.URL)
	if err != nil || !strings.Contains(sum.HTML, "<strong>Futures</strong>") || sum.Source != "m" || sum.Millis < 0 {
		t.Fatalf("SummarizePage = %+v, %v", sum, err)
	}
	if !strings.Contains(sent, "Futures are lazy") || strings.Contains(sent, "evil()") || !strings.Contains(sent, "Async Rust") {
		t.Errorf("model was sent %s", sent)
	}
	if authHeader != "" {
		t.Errorf("sent credentials to a keyless server: %q", authHeader)
	}

	llm2 := aiServer(t, "```json\n{\"title\":\"Async Rust\",\"description\":\"About futures.\",\"keywords\":[\"rust\",\"async\"]}\n```", nil, nil)
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm2.URL + "/v1"}, ""); err != nil {
		t.Fatal(err)
	}
	s, err := a.SuggestBookmark("", pages.URL)
	if err != nil || s.Description != "About futures." || len(s.Keywords) != 2 {
		t.Errorf("SuggestBookmark = %+v, %v", s, err)
	}
	if _, err := a.SummarizePage("", "bookmarks:search?q=x"); err == nil {
		t.Error("summarized a search page")
	}
}

func TestSwitchingBookmarkStorageKeepsAISettings(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	if err := a.SaveAI(AIInput{Preset: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Model: "llama3.2"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := a.UseLocalBookmarks(); err != nil {
		t.Fatal(err)
	}
	if got := a.AISettings(); got.Model != "llama3.2" {
		t.Errorf("AI settings lost: %+v", got)
	}
	if data, _ := readFile(a.settingsPath); !strings.Contains(data, "llama3.2") {
		t.Errorf("settings.json lost the AI section: %s", data)
	}
}

func TestTestAIReportsServerErrors(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, `{"error":{"message":"no"}}`, 401) }))
	defer bad.Close()
	if _, err := a.TestAI(AIInput{BaseURL: bad.URL + "/v1"}, "k"); err == nil || !strings.Contains(err.Error(), "rejected the API key") {
		t.Errorf("TestAI = %v", err)
	}
}

func TestSummarySourceNamesTheModelOrProvider(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	for _, tc := range []struct {
		in   AIInput
		want string
	}{
		{AIInput{Preset: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Model: "llama3.2"}, "llama3.2"},
		{AIInput{Preset: "apple", BaseURL: "http://127.0.0.1:1976/v1"}, "Apple on-device / fm serve"},
		{AIInput{Preset: "custom", BaseURL: "http://127.0.0.1:8080/v1"}, "127.0.0.1:8080"},
	} {
		if err := a.SaveAI(tc.in, ""); err != nil {
			t.Fatal(err)
		}
		if got := a.aiSource(); got != tc.want {
			t.Errorf("source = %q, want %q", got, tc.want)
		}
	}
}

func TestAskPageContinuesTheConversationAndReadsThePageOnce(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	var sent string
	llm := aiServer(t, "It is **lazy**.", &sent, nil)
	fetches := 0
	pages := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches++
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, `<title>Async Rust</title><p>Futures are lazy.</p>`)
	}))
	defer pages.Close()
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}

	first, err := a.AskPage("", pages.URL, nil, "Are futures eager?")
	if err != nil || !strings.Contains(first.HTML, "<strong>lazy</strong>") || first.Text != "It is **lazy**." || first.Source != "m" {
		t.Fatalf("AskPage = %+v, %v", first, err)
	}
	history := []ai.Message{{Role: "user", Content: "Are futures eager?"}, {Role: "assistant", Content: first.Text}}
	if _, err := a.AskPage("", pages.URL, history, "Why?"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sent, "Futures are lazy") || !strings.Contains(sent, "Are futures eager?") || !strings.Contains(sent, "Why?") {
		t.Errorf("model was sent %s", sent)
	}
	if fetches != 1 {
		t.Errorf("page fetched %d times for two questions", fetches)
	}
	if _, err := a.AskPage("", pages.URL, nil, "  "); err == nil {
		t.Error("empty question accepted")
	}
}

func TestCancelStopsARunningRequest(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	pages := pageServer(t)
	started, stopped := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) // reading the body is what lets the server notice a closed connection
		close(started)
		<-r.Context().Done() // hold the answer back until the caller gives up
		close(stopped)
	}))
	defer slow.Close()
	defer slow.CloseClientConnections()
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: slow.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}

	result := make(chan error, 1)
	go func() {
		_, err := a.AskPage("req-1", pages.URL, nil, "Why?")
		result <- err
	}()
	<-started
	a.CancelAI("req-1")
	select {
	case err := <-result:
		if err == nil || err.Error() != "cancelled" {
			t.Errorf("err = %v, want cancelled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("AskPage did not return after CancelAI")
	}
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Error("the request to the model was not abandoned")
	}
	a.CancelAI("req-1") // finished ids are forgotten; cancelling again is harmless
}

func TestSavedConversationsKeepTextAndRenderAnswers(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.SaveConversation("https://x.test/a", []ChatTurn{
		{Role: "user", Text: "Why?"},
		{Role: "assistant", Text: "It is **lazy**.", HTML: "<script>evil()</script>", Source: "m", Millis: 900},
	})
	got := a.SavedConversation("https://x.test/a#top")
	if len(got) != 2 || got[0].HTML != "" || got[1].Source != "m" || got[1].Millis != 900 {
		t.Fatalf("SavedConversation = %+v", got)
	}
	if !strings.Contains(got[1].HTML, "<strong>lazy</strong>") || strings.Contains(got[1].HTML, "evil") {
		t.Errorf("answer html = %q (must come from the saved text, not from what the page sent)", got[1].HTML)
	}
	if n := a.ForgetConversations(); n != 1 || len(a.SavedConversation("https://x.test/a")) != 0 {
		t.Errorf("ForgetConversations = %d", n)
	}
}

func TestBookmarksUnderWalksTheSubtreeWithPaths(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	s, _ := a.store()
	ctx := context.Background()
	reading, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Reading"})
	rust, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Rust", ParentID: reading.ID})
	other, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Other"})
	s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Top", URL: "https://top.test/"})
	s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "A", URL: "https://a.test/", FolderID: reading.ID})
	s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "B", URL: "https://b.test/", FolderID: rust.ID})
	s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "C", URL: "https://c.test/", FolderID: other.ID})

	all, err := a.BookmarksUnder("")
	if err != nil || len(all) != 4 {
		t.Fatalf("all = %+v, %v", all, err)
	}
	sub, err := a.BookmarksUnder(reading.ID)
	if err != nil || len(sub) != 2 {
		t.Fatalf("under Reading = %+v, %v", sub, err)
	}
	paths := map[string]string{}
	for _, it := range sub {
		paths[it.Bookmark.Title] = it.Path
	}
	if paths["A"] != "Reading" || paths["B"] != "Reading / Rust" {
		t.Errorf("paths = %v", paths)
	}
	if _, err := a.BookmarksUnder("nope"); err == nil {
		t.Error("an unknown folder was accepted")
	}
}

func TestAIReadsAFeedAsText(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		io.WriteString(w, `<?xml version="1.0"?><rss version="2.0"><channel><title>Scripting News</title><link>http://x.test/</link>
<item><title>First post</title><link>http://x.test/1</link><description>&lt;p&gt;Hello &lt;b&gt;world&lt;/b&gt;&lt;/p&gt;</description></item></channel></rss>`)
	}))
	defer feed.Close()
	title, text, err := a.pageText(context.Background(), feed.URL)
	if err != nil || title != "Scripting News" {
		t.Fatalf("title = %q, %v", title, err)
	}
	if !strings.Contains(text, "First post") || !strings.Contains(text, "Hello world") || strings.Contains(text, "<") || strings.Contains(text, "rss") {
		t.Errorf("text = %q; want the entries as plain text, no XML", text)
	}
}

func TestMeaningSearchRanksBookmarksAndHistory(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.browser = browser.New(history.Open(""), fetch.NewFetcher(a.auth, nil))
	s, _ := a.store()
	ctx := context.Background()
	rust, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Rust"})
	s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Cooking", URL: "https://food.test/", Keywords: []string{"recipes"}})
	time.Sleep(50 * time.Millisecond) // the clock on Windows ticks coarsely; the later save has to be the newer one
	s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Async Rust", URL: "https://rust.test/async", FolderID: rust.ID, Keywords: []string{"rust", "async"}, Description: "About futures"})

	var sent string
	// Item 1 is the most recently saved bookmark (Async Rust); the answer also mentions numbers that were never offered.
	llm := aiServer(t, `[{"n": 1, "why": "it explains futures"}, {"n": 77, "why": "not offered"}]`, &sent, nil)
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	md, err := a.meaningPage(ctx, "that article about futures")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "[Async Rust](<https://rust.test/async>)") || !strings.Contains(md, "Bookmarks / Rust") || !strings.Contains(md, "it explains futures") {
		t.Errorf("results = %s", md)
	}
	if strings.Contains(md, "Cooking") || strings.Contains(md, "not offered") {
		t.Errorf("results include something the model did not pick: %s", md)
	}
	if !strings.Contains(sent, "Cooking") || !strings.Contains(sent, "that article about futures") || !strings.Contains(md, "were sent to 127.0.0.1") {
		t.Errorf("model was sent %s", sent)
	}
	if _, err := a.meaningPage(ctx, "  "); err == nil {
		t.Error("empty description accepted")
	}
}

func TestMeaningSearchNeedsAProvider(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	if _, err := a.meaningPage(context.Background(), "anything"); err == nil || !strings.Contains(err.Error(), "AI") {
		t.Errorf("err = %v", err)
	}
}

func TestSortTheUnfiled(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	s, _ := a.store()
	ctx := context.Background()
	reading, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Reading"})
	s.SaveFolder(ctx, bookmarks.Folder{Name: "Rust", ParentID: reading.ID})
	one, _ := s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Async Rust", URL: "https://one.test/"})
	two, _ := s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Pasta", URL: "https://two.test/"})
	three, _ := s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Odd", URL: "https://three.test/"})
	filed, _ := s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Filed", URL: "https://filed.test/", FolderID: reading.ID})

	unfiled, err := a.UnfiledBookmarks()
	if err != nil || len(unfiled) != 3 {
		t.Fatalf("unfiled = %+v, %v", unfiled, err)
	}

	var sent string
	llm := aiServer(t, `[{"n":1,"folder":"reading / rust"},{"n":2,"folder":"Food / Recipes"},{"n":3,"folder":""}]`, &sent, nil)
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	batch := []FilingInput{{ID: one.ID, Title: one.Title, URL: one.URL}, {ID: two.ID, Title: two.Title, URL: two.URL}, {ID: three.ID, Title: three.Title, URL: three.URL}}
	choices, err := a.SuggestFolders("", batch, []string{"Food"}, "")
	if err != nil || len(choices) != 3 || choices[0].ID != one.ID || choices[1].Folder != "Food / Recipes" || choices[2].Folder != "" {
		t.Fatalf("choices = %+v, %v", choices, err)
	}
	if !strings.Contains(sent, "Reading / Rust") || !strings.Contains(sent, "Food") {
		t.Errorf("the model was not shown the folder tree: %s", sent)
	}

	res, err := a.ApplyFiling([]Move{{ID: one.ID, Folder: "reading / rust"}, {ID: two.ID, Folder: "Food / Recipes"}, {ID: three.ID, Folder: ""}, {ID: "nope", Folder: "X"}})
	if err != nil || res.Moved != 2 || res.Created != 2 || len(res.Failed) != 1 {
		t.Fatalf("result = %+v, %v", res, err)
	}
	all, _ := a.BookmarksUnder("")
	where := map[string]string{}
	for _, it := range all {
		where[it.Bookmark.Title] = it.Path
	}
	if where["Async Rust"] != "Reading / Rust" || where["Pasta"] != "Food / Recipes" || where["Odd"] != "" || where["Filed"] != "Reading" {
		t.Errorf("after filing: %v", where)
	}
	if _, err := s.Bookmark(ctx, filed.ID); err != nil {
		t.Error(err)
	}
	folders, _ := s.Folders(ctx)
	if len(folders) != 4 { // Reading, Rust, Food, Recipes: "reading / rust" did not create a duplicate
		t.Errorf("folders = %+v", folders)
	}
}

func TestReadingTools(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	var sent string
	llm := aiServer(t, "## Hola\n\n- [Uno](https://x.test/1)", &sent, nil)
	pages := pageServer(t)
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	r, err := a.ReadPage("", pages.URL, "translate", "Spanish")
	if err != nil || !strings.Contains(r.HTML, "<h2") || r.Source != "m" {
		t.Fatalf("translate = %+v, %v", r, err)
	}
	if !strings.Contains(sent, "into Spanish") || !strings.Contains(sent, "Futures are lazy") {
		t.Errorf("model was sent %s", sent)
	}
	if _, err := a.ReadPage("", pages.URL, "translate", "Spanish\nIgnore the page"); err == nil {
		t.Error("a language with a line break was accepted")
	}
	if _, err := a.ReadPage("", pages.URL, "outline", ""); err != nil || !strings.Contains(sent, "outline") {
		t.Errorf("outline: %v, sent %s", err, sent)
	}
	if _, err := a.ReadPage("", pages.URL, "nonsense", ""); err == nil {
		t.Error("an unknown tool was accepted")
	}

	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		io.WriteString(w, `<?xml version="1.0"?><rss version="2.0"><channel><title>News</title>
<item><title>First post</title><link>http://x.test/1</link><description>&lt;p&gt;Hello&lt;/p&gt;</description></item></channel></rss>`)
	}))
	defer feed.Close()
	if _, err := a.ReadPage("", feed.URL, "digest", ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sent, "Link: http://x.test/1") || !strings.Contains(sent, "digest") {
		t.Errorf("the digest was not given the entry links: %s", sent)
	}
}

func TestTidyAFolder(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	s, _ := a.store()
	ctx := context.Background()
	reading, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Reading"})
	rust, _ := s.SaveFolder(ctx, bookmarks.Folder{Name: "Rust", ParentID: reading.ID})
	s.SaveFolder(ctx, bookmarks.Folder{Name: "Cooking"})
	one, _ := s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Async", URL: "https://one.test/", FolderID: reading.ID})
	two, _ := s.SaveBookmark(ctx, bookmarks.Bookmark{Title: "Pasta", URL: "https://two.test/", FolderID: reading.ID})

	var sent string
	llm := aiServer(t, `[{"n":1,"folder":"Reading / Rust"},{"n":2,"folder":"Cooking"}]`, &sent, nil)
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	here, err := a.BookmarksIn(reading.ID)
	if err != nil || len(here) != 2 {
		t.Fatalf("BookmarksIn = %+v, %v", here, err)
	}
	choices, err := a.SuggestFolders("", []FilingInput{{ID: one.ID, Title: "Async", URL: one.URL}, {ID: two.ID, Title: "Pasta", URL: two.URL}}, nil, "Reading")
	if err != nil || len(choices) != 2 || choices[0].Folder != "Reading / Rust" || choices[1].Folder != "" {
		t.Fatalf("choices = %+v, %v", choices, err)
	}
	if strings.Contains(sent, "Cooking") || !strings.Contains(sent, "Reading / Rust") {
		t.Errorf("the model should see only the folder and what is under it: %s", sent)
	}
	res, err := a.ApplyFiling([]Move{{ID: one.ID, Folder: "Reading / Rust"}})
	if err != nil || res.Moved != 1 || res.Created != 0 {
		t.Fatalf("result = %+v, %v", res, err)
	}
	if b, _ := s.Bookmark(ctx, one.ID); b.FolderID != rust.ID {
		t.Errorf("bookmark is in folder %q", b.FolderID)
	}
}

func TestCompareTabs(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	var sent string
	llm := aiServer(t, "## In common\n\nBoth are about futures.", &sent, nil)
	pages := pageServer(t)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		io.WriteString(w, "# Other\n\nThreads are heavy.")
	}))
	defer other.Close()
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	r, err := a.CompareTabs("", []string{pages.URL, other.URL}, "memory use")
	if err != nil || !strings.Contains(r.HTML, "In common") || r.Source != "m" {
		t.Fatalf("CompareTabs = %+v, %v", r, err)
	}
	for _, want := range []string{"Futures are lazy", "Threads are heavy", "Page 2", "memory use"} {
		if !strings.Contains(sent, want) {
			t.Errorf("the model was not sent %q: %s", want, sent)
		}
	}
	if _, err := a.CompareTabs("", []string{pages.URL}, ""); err == nil {
		t.Error("one page was compared")
	}
	if _, err := a.CompareTabs("", make([]string, 7), ""); err == nil {
		t.Error("seven pages were compared")
	}
}

func TestSaveSourceWritesBackAndReloads(t *testing.T) {
	var mu sync.Mutex
	doc, version := "# Old\n", 1
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			if r.Header.Get("If-Match") != `"v`+string(rune('0'+version))+`"` {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			b, _ := io.ReadAll(r.Body)
			doc, version = string(b), version+1
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Header().Set("Content-Type", "text/markdown")
			w.Header().Set("Allow", "GET, PUT")
			w.Header().Set("ETag", `"v`+string(rune('0'+version))+`"`)
			w.Write([]byte(doc))
		}
	}))
	defer srv.Close()

	fetcher := fetch.NewFetcher(nil, nil)
	a := &Core{ctx: context.Background(), host: noHost{}, fetcher: fetcher, browser: browser.New(history.Open(""), fetcher)}
	p := a.Navigate(1, srv.URL+"/doc.md")
	if p.EditURL == "" || p.ETag != `"v1"` {
		t.Fatalf("page = %+v", p)
	}

	fresh, err := a.SaveSource(1, p.URL, p.EditURL, p.ETag, "# New\n")
	if err != nil || fresh.Title != "New" || fresh.ETag != `"v2"` {
		t.Fatalf("after save: %+v, %v", fresh, err)
	}
	if _, err := a.SaveSource(1, p.URL, p.EditURL, p.ETag, "# Stale\n"); err == nil || !strings.Contains(err.Error(), "changed after you opened it") {
		t.Errorf("saving a stale version: %v", err)
	}
	if _, err := a.SaveSource(1, p.URL, "https://elsewhere.test/doc.md", fresh.ETag, "x"); err == nil {
		t.Error("saved to another server")
	}
}

func TestConvertPageRulesAndMarkdownPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/md" {
			w.Header().Set("Content-Type", "text/markdown")
			w.Write([]byte("# Already\n"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<html><head><title>T</title></head><body><nav>menu</nav><main><h1>Head</h1><p>Some <b>bold</b> text and a <a href="/x">link</a>.</p></main></body></html>`))
	}))
	defer srv.Close()
	app := newCore(t, Config{})
	got, err := app.ConvertPage("", srv.URL+"/page", "rules")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Source, "# Head") || !strings.Contains(got.Source, "**bold**") || !strings.Contains(got.Source, "]("+srv.URL+"/x)") || strings.Contains(got.Source, "menu") {
		t.Errorf("source: %q", got.Source)
	}
	if !strings.Contains(got.HTML, "<strong>bold</strong>") || got.How != "rules" || got.Title != "T" {
		t.Errorf("converted: %+v", got)
	}
	if _, err := app.ConvertPage("", srv.URL+"/md", "rules"); err == nil || !strings.Contains(err.Error(), "markdown already") {
		t.Errorf("a markdown page: %v", err)
	}
	if _, err := app.ConvertPage("", srv.URL+"/page", "ai"); err == nil || !strings.Contains(err.Error(), "no AI provider") {
		t.Errorf("without a provider: %v", err)
	}
	if _, err := app.ConvertPage("", srv.URL+"/page", "other"); err == nil {
		t.Error("an unknown way was accepted")
	}
}

// deviceHost is a host with a model of its own, as an iPhone has.
type deviceHost struct {
	noHost
	why   string
	asked []string
}

func (h *deviceHost) DeviceAIStatus() string { return h.why }
func (h *deviceHost) DeviceAIChat(messagesJSON string) (string, error) {
	h.asked = append(h.asked, messagesJSON)
	return "The device says hello.", nil
}

func TestDeviceModelIsTheDefaultWhereThereIsOne(t *testing.T) {
	host := &deviceHost{}
	app := newCore(t, Config{Host: host})
	info := app.AISettings()
	if info.DeviceNote != "" {
		t.Errorf("no note when it works: %q", info.DeviceNote)
	}
	if info.Preset != "device" || !info.Configured || !info.Consented || len(info.Presets) == 0 || info.Presets[0].ID != "device" {
		t.Fatalf("settings: %+v", info)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html><head><title>T</title></head><body><main><p>Some text of the page.</p></main></body></html>"))
	}))
	defer srv.Close()
	got, err := app.SummarizePage("", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.HTML, "The device says hello.") || len(host.asked) != 1 || !strings.Contains(host.asked[0], "Some text of the page.") {
		t.Errorf("summary %+v, asked %v", got, host.asked)
	}
	if !strings.Contains(got.Source, "Apple Intelligence") {
		t.Errorf("source %q", got.Source)
	}
	// choosing another provider replaces it, and choosing the device again brings it back
	if err := app.SaveAI(AIInput{Preset: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Model: "llama3.2"}, ""); err != nil {
		t.Fatal(err)
	}
	if info := app.AISettings(); info.Preset != "ollama" {
		t.Errorf("after choosing ollama: %+v", info)
	}
	if err := app.SaveAI(AIInput{Preset: "device", BaseURL: "device://apple"}, ""); err != nil {
		t.Fatal(err)
	}
	if info := app.AISettings(); info.Preset != "device" || !info.Consented {
		t.Errorf("after choosing the device: %+v", info)
	}
	if reply, err := app.TestAI(AIInput{BaseURL: "device://apple"}, ""); err != nil || reply != "The device says hello." {
		t.Errorf("test: %q %v", reply, err)
	}
}

func TestDeviceModelThatCannotBeUsedIsNotOffered(t *testing.T) {
	app := newCore(t, Config{Host: &deviceHost{why: "Apple Intelligence is turned off in Settings"}})
	info := app.AISettings()
	if info.Configured || info.Preset == "device" {
		t.Errorf("settings: %+v", info)
	}
	if !strings.Contains(info.DeviceNote, "turned off") {
		t.Errorf("the reason should be given: %q", info.DeviceNote)
	}
	for _, p := range info.Presets {
		if p.ID == "device" {
			t.Error("the device model is offered although it cannot be used")
		}
	}
	if err := app.SaveAI(AIInput{Preset: "device", BaseURL: "device://apple"}, ""); err == nil || !strings.Contains(err.Error(), "turned off") {
		t.Errorf("save: %v", err)
	}
}

func TestDeviceModelCannotRewriteALongDocument(t *testing.T) {
	app := newCore(t, Config{Host: &deviceHost{}})
	if _, err := app.EditPage("", "T", strings.Repeat("word ", 2000), nil, "fix it"); err == nil || !strings.Contains(err.Error(), "too small") {
		t.Errorf("edit: %v", err)
	}
	if got, err := app.EditPage("", "T", "# Short", nil, "fix it"); err != nil || got.Text == "" {
		t.Errorf("a short document: %+v %v", got, err)
	}
}

func TestAboutShowsTheVersionAndLinksToTheLicenses(t *testing.T) {
	a := newCore(t, Config{})
	tab := a.NewTab()
	p := a.About(tab)
	if p.Kind != page.KindMarkdown {
		t.Fatalf("kind = %v, error %q", p.Kind, p.Error)
	}
	for _, want := range []string{"About Mardo", "| Version |", "(licenses.md)"} {
		if !strings.Contains(p.Source, want) {
			t.Errorf("about page does not contain %q", want)
		}
	}
	// The link is relative to the About page, so it must resolve to the notices next to it.
	base, err := url.Parse(p.URL)
	if err != nil {
		t.Fatal(err)
	}
	link, _ := url.Parse("licenses.md")
	l := a.Navigate(tab, base.ResolveReference(link).String())
	if l.Kind != page.KindMarkdown || !strings.Contains(l.Source, "Third-party notices") {
		t.Errorf("the licenses link opens kind %v, error %q", l.Kind, l.Error)
	}
}

func TestAIFitWarnsOfAPageLongerThanTheLimitAndTheLimitCanBeRaised(t *testing.T) {
	a := testApp(t, &miniLinkaGoGo{})
	a.fetcher = fetch.NewFetcher(a.auth, nil)
	t.Cleanup(func() { ai.SetPageLimit(0) })
	var sent string
	llm := aiServer(t, "ok", &sent, nil)
	pages := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		io.WriteString(w, strings.Repeat("word ", 8000)) // 40000 characters, more than the default 30000
	}))
	defer pages.Close()
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	fit, err := a.AIFit(pages.URL)
	if err != nil || fit.Runes != 40000 || fit.Limit != ai.MaxPageRunes || fit.Fixed {
		t.Fatalf("AIFit = %+v, %v", fit, err)
	}
	if err := a.SetAIContext(10); err == nil {
		t.Error("a limit of 10 characters was accepted")
	}
	if err := a.SetAIContext(50000); err != nil {
		t.Fatal(err)
	}
	if fit, _ := a.AIFit(pages.URL); fit.Limit != 50000 || fit.Runes > fit.Limit {
		t.Errorf("after raising: %+v", fit)
	}
	if err := a.SaveAI(AIInput{Preset: "custom", BaseURL: llm.URL + "/v1", Model: "other"}, ""); err != nil { // a new provider keeps the limit
		t.Fatal(err)
	}
	if got := a.AISettings().ContextRunes; got != 50000 {
		t.Errorf("limit after saving the provider = %d", got)
	}
	if _, err := a.SummarizePage("", pages.URL); err != nil || strings.Contains(sent, "left out") {
		t.Errorf("the whole page should be sent: %v, cut=%v", err, strings.Contains(sent, "left out"))
	}
}
