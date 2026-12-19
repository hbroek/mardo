package render

import (
	"net/url"
	"strings"
	"testing"

	"mardo/internal/fetch"
	"mardo/internal/localfile"
	"mardo/internal/page"
)

func mustURL(s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}

func TestMarkdownBasics(t *testing.T) {
	src := "# Hello *World*\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n- [x] done\n\n~~gone~~\n"
	out, title, err := Markdown([]byte(src), mustURL("https://example.com/"))
	if err != nil {
		t.Fatal(err)
	}
	if title != "Hello World" {
		t.Errorf("title = %q", title)
	}
	for _, want := range []string{"<table>", "<del>gone</del>", `type="checkbox"`, `id="hello-world"`} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestMarkdownStripsBOMAndUsesFirstH1(t *testing.T) {
	_, title, _ := Markdown([]byte("\xef\xbb\xbf# One\n\n# Two\n"), mustURL("https://example.com/"))
	if title != "One" {
		t.Errorf("title = %q", title)
	}
}

func TestMarkdownSanitizes(t *testing.T) {
	bad := []string{
		"<script>alert(1)</script>",
		`<img src=x onerror="alert(1)">`,
		`<a href="javascript:alert(1)" onclick="x()">x</a>`,
		"[x](javascript:alert(1))",
		"[x](data:text/html;base64,PHNjcmlwdD4=)",
		`<iframe src="https://evil.example"></iframe>`,
		`<style>body{display:none}</style>`,
	}
	for _, src := range bad {
		out, _, err := Markdown([]byte(src), mustURL("https://example.com/"))
		if err != nil {
			t.Fatal(err)
		}
		low := strings.ToLower(out)
		for _, needle := range []string{"<script", "onerror", "onclick", "javascript:", "data:", "<iframe", "<style"} {
			if strings.Contains(low, needle) {
				t.Errorf("source %q leaked %q: %s", src, needle, out)
			}
		}
	}
}

func TestMarkdownResolvesLinks(t *testing.T) {
	src := "[rel](../b.md) [abs](https://other.example/x) [frag](#sec) ![img](pic.png) ![file](file:///etc/passwd)"
	out, _, err := Markdown([]byte(src), mustURL("https://example.com/docs/a.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`href="https://example.com/b.md"`,
		`href="https://other.example/x"`,
		`href="#sec"`,
		`src="https://example.com/docs/pic.png"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "passwd") {
		t.Errorf("file image src not removed: %s", out)
	}
}

func TestMarkdownRelativeLinksFromFile(t *testing.T) {
	out, _, _ := Markdown([]byte("[n](notes.md)"), mustURL("file:///home/u/docs/index.md"))
	if !strings.Contains(out, `href="file:///home/u/docs/notes.md"`) {
		t.Errorf("got %s", out)
	}
}

func TestFallback(t *testing.T) {
	doc := `<html><head><title>
	  My   Page </title></head><body>
	<a href="/a">First</a>
	<a href="/a#frag">Dup</a>
	<a href="https://other.example/b"><b>Bold</b> link</a>
	<a href="#top">skip</a>
	<a href="mailto:x@y.z">skip</a>
	<a href="javascript:void(0)">skip</a>
	<a href="c.html"><img src="x.png"></a>
	<a>no href</a>
	</body></html>`
	title, links := Fallback([]byte(doc), "text/html; charset=utf-8", mustURL("https://example.com/dir/page"))
	if title != "My Page" {
		t.Errorf("title = %q", title)
	}
	want := []page.Link{
		{Text: "First", Href: "https://example.com/a"},
		{Text: "Bold link", Href: "https://other.example/b"},
		{Text: "https://example.com/dir/c.html", Href: "https://example.com/dir/c.html"},
	}
	if len(links) != len(want) {
		t.Fatalf("links = %+v", links)
	}
	for i := range want {
		if links[i] != want[i] {
			t.Errorf("links[%d] = %+v, want %+v", i, links[i], want[i])
		}
	}
}

func TestFallbackLatin1(t *testing.T) {
	title, _ := Fallback([]byte("<title>caf\xe9</title>"), "text/html; charset=iso-8859-1", mustURL("https://example.com/"))
	if title != "café" {
		t.Errorf("title = %q", title)
	}
}

func TestMarkdownLocalImages(t *testing.T) {
	out, _, _ := Markdown([]byte("![a](img/a.png) ![b](https://example.com/b.png)"), mustURL("file:///home/u/docs/index.md"))
	want := localfile.URL(fetch.FilePath(mustURL("file:///home/u/docs/img/a.png"))) // OS-specific path form
	if !strings.Contains(out, `src="`+want+`"`) {
		t.Errorf("local image not routed: %s", out)
	}
	if !strings.Contains(out, `src="https://example.com/b.png"`) {
		t.Errorf("remote image lost: %s", out)
	}
	// A remote page must not reach local files.
	out, _, _ = Markdown([]byte("![x](file:///home/u/secret.png)"), mustURL("https://example.com/"))
	if strings.Contains(out, "secret") {
		t.Errorf("remote page referenced a local file: %s", out)
	}
}

func TestText(t *testing.T) {
	title, text := Text([]byte(`<html><head><title> My  page </title><style>p{}</style></head>
<body><script>var x=1</script><h1>Head</h1><p>Hello <b>big</b> world</p><div hidden>secret</div><ul><li>one</li><li>two</li></ul></body></html>`), "text/html")
	if title != "My page" {
		t.Errorf("title = %q", title)
	}
	if want := "Head\nHello big world\none\ntwo"; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
}

func TestImagesTheWebviewCannotLoadGoThroughTheProxy(t *testing.T) {
	out, _, _ := Markdown([]byte("![a](http://henry.localhost:8080/media/a.jpg) ![b](https://example.com/b.png) ![c](/media/c.png)"), mustURL("http://henry.localhost:8080/timeline"))
	if !strings.Contains(out, `src="/_img?url=http%3A%2F%2Fhenry.localhost%3A8080%2Fmedia%2Fa.jpg"`) ||
		!strings.Contains(out, `src="/_img?url=http%3A%2F%2Fhenry.localhost%3A8080%2Fmedia%2Fc.png"`) {
		t.Errorf("local and plain http images were not proxied: %s", out)
	}
	if !strings.Contains(out, `src="https://example.com/b.png"`) {
		t.Errorf("a remote https image should load directly: %s", out)
	}
}

func TestFrontMatterIsLeftOutAndTitlesThePage(t *testing.T) {
	src := "---\ndescription: Connect, protect.\ntitle: \"Cloudflare Docs\"\nimage: https://x.test/og.png\n---\n\nSome text.\n"
	html, title, err := Markdown([]byte(src), mustURL("https://x.test/"))
	if err != nil || title != "Cloudflare Docs" || strings.Contains(html, "description") || strings.Contains(html, "<hr") || !strings.Contains(html, "Some text.") {
		t.Fatalf("html = %q, title = %q, err = %v", html, title, err)
	}
	// The front matter's title names the page, ahead of a heading, and a plain title adds no header.
	html, title, _ = Markdown([]byte("---\ntitle: Meta\n---\n# Heading\n"), mustURL("https://x.test/"))
	if title != "Meta" || strings.Contains(html, "bonbon") {
		t.Errorf("title = %q, html = %q", title, html)
	}
	// Two horizontal rules around text are not front matter.
	html, _, _ = Markdown([]byte("---\nJust a line\n---\n"), mustURL("https://x.test/"))
	if !strings.Contains(html, "Just a line") {
		t.Errorf("a rule-delimited paragraph was taken for front matter: %q", html)
	}
}

func TestRawHTMLInMarkdownIsKeptButCleaned(t *testing.T) {
	src := `[Nov 02<h3>Local flags</h3>Read more](https://x.test/p) <script>alert(1)</script><img src="/a.png" onerror="alert(2)">` + "\n"
	html, _, err := Markdown([]byte(src), mustURL("https://x.test/"))
	if err != nil || !strings.Contains(html, "Local flags</a></h3>") /* the heading keeps its link */ || strings.Contains(html, "script") || strings.Contains(html, "onerror") {
		t.Fatalf("html = %q, err = %v", html, err)
	}
}

func TestBonbonFrontMatterAddsArrowsAndAMarginPicture(t *testing.T) {
	src := "---\ntitle: Hello <b>\ndescription: A short one.\nauthor: Ann\npubDate: Fri, 23 Oct 2026 15:19:45 GMT\nlink: /posts/hello\nurlPrev: /posts/before\nurlNext: /posts/after\nrightMarginImage: /me.png\n---\nText.\n"
	html, title, err := Markdown([]byte(src), mustURL("https://x.test/blog/"))
	if err != nil || title != "Hello <b>" {
		t.Fatalf("title = %q, err = %v", title, err)
	}
	for _, want := range []string{
		`class="bonbon-prev" href="https://x.test/posts/before"`,
		`class="bonbon-next" href="https://x.test/posts/after"`,
		`class="bonbon-margin" src="https://x.test/me.png"`, "Text.",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	// The page draws its own title and byline, with macros: nothing is added for it, and unsafe addresses are dropped.
	for _, not := range []string{"bonbon-title", "bonbon-byline", "Ann", "Hello", "A short one"} {
		if strings.Contains(html, not) {
			t.Errorf("%q should not be drawn: %s", not, html)
		}
	}
	html, _, _ = Markdown([]byte("---\ntitle: T\nurlNext: javascript:alert(1)\nauthor: A\n---\n# Own\n"), mustURL("https://x.test/"))
	if strings.Contains(html, "bonbon") || strings.Contains(html, "javascript") {
		t.Errorf("html = %s", html)
	}
}

func TestTitleMacroIsALinkWhenThePageHasALink(t *testing.T) {
	src := "---\ntitle: \"A [post]\"\nlink: https://x.test/posts/a b\n---\n# {{page.title}}\n"
	html, _, err := Markdown([]byte(src), mustURL("https://x.test/"))
	if err != nil || !strings.Contains(html, `<a href="https://x.test/posts/a%20b" rel="nofollow">A [post]</a>`) {
		t.Fatalf("html = %q, err = %v", html, err)
	}
}

func TestBonbonModeIsMarkdownOnly(t *testing.T) {
	Bonbon.Store(true)
	defer Bonbon.Store(false)
	base := mustURL("https://x.test/")
	src := "Text <b>bold</b> and <script>x</script>.\n\n<div>layout</div>\n\n![A logo](/logo.svg)\n\n![Emily](/e.png)\n\n![Emily at her desk](/emily.png) The paragraph goes on.\n"
	html, _, err := Markdown([]byte(src), base)
	if err != nil {
		t.Fatal(err)
	}
	for _, not := range []string{"<b>", "<div", "<script", "<img src=\"https://x.test/logo.svg"} {
		if strings.Contains(html, not) {
			t.Errorf("%q should be gone: %s", not, html)
		}
	}
	if !strings.Contains(html, `<p class="bonbon-figure" data-caption="Emily"><img src="https://x.test/e.png" alt="Emily"/></p>`) {
		t.Errorf("a picture alone is a figure with a caption: %s", html)
	}
	if !strings.Contains(html, `class="bonbon-right"`) || !strings.Contains(html, "The paragraph goes on.") {
		t.Errorf("a picture at the head of a paragraph floats right: %s", html)
	}
	if !strings.Contains(html, `<p><a href="https://x.test/logo.svg">A logo</a></p>`) {
		t.Errorf("an SVG is a link: %s", html)
	}
	// Outside Bonbon mode the same text keeps its HTML and its pictures.
	Bonbon.Store(false)
	html, _, _ = Markdown([]byte(src), base)
	if !strings.Contains(html, "<b>bold</b>") || strings.Contains(html, "bonbon-figure") {
		t.Errorf("html = %s", html)
	}
}

func TestPageMacrosTakeFrontMatterValues(t *testing.T) {
	src := "---\ntitle: \"Scripting News\"\nauthor: Dave\n---\n\n# {{page.title}}\n\nBy {{ page.author }}. {{page.missing}}\n"
	html, title, err := Markdown([]byte(src), mustURL("https://x.test/"))
	if err != nil || title != "Scripting News" || !strings.Contains(html, ">Scripting News</h1>") || !strings.Contains(html, "By Dave.") || !strings.Contains(html, "{{page.missing}}") {
		t.Fatalf("html = %q, title = %q, err = %v", html, title, err)
	}
}

// Front matter can nest: a key without a value, then indented keys under it, named source.url and so on.
func TestNestedFrontMatter(t *testing.T) {
	src := "---\ntitle: \"Testing BonBon feature\"\nauthor: \"Dave Winer\"\nsource:\n  url: \"http://scripting.com/rss.xml\"\n  title: \"Scripting News\"\n  owner:\n    name: Dave\ngenerator: \"opmlToMarkdown v0.5.26\"\nurlPrev: \"../12/a151841.md\"\n---\n\nFrom {{page.source.title}} ({{page.source.url}}) by {{page.source.owner.name}}, {{page.generator}}.\n"
	meta, body := frontMatter([]byte(src))
	for k, want := range map[string]string{
		"title": "Testing BonBon feature", "source.url": "http://scripting.com/rss.xml", "source.title": "Scripting News",
		"source.owner.name": "Dave", "generator": "opmlToMarkdown v0.5.26", "urlprev": "../12/a151841.md",
	} {
		if meta[k] != want {
			t.Errorf("meta[%q] = %q, want %q", k, meta[k], want)
		}
	}
	if !strings.HasPrefix(string(body), "\nFrom {{") {
		t.Errorf("body = %q", body)
	}
	html, title, err := Markdown([]byte(src), nil)
	if err != nil || title != "Testing BonBon feature" || !strings.Contains(html, "From Scripting News (") || !strings.Contains(html, ">http://scripting.com/rss.xml</a>) by Dave, opmlToMarkdown v0.5.26.") {
		t.Errorf("title %q html %q err %v", title, html, err)
	}
}

func TestAnchorsInBonbonAndNormalMode(t *testing.T) {
	defer Bonbon.Store(false)
	u, _ := url.Parse("https://a.com/p")
	src := []byte("# Top\n\n[go](#note)\n\n<a id=\"note\"></a>\n## Note\n\nText<a name=\"n2\"></a> <b>bold</b>\n")
	Bonbon.Store(false)
	h, _, _ := Markdown(src, u)
	for _, want := range []string{`<a id="note"></a>`, `<a name="n2"></a>`, `<h2 id="note">`} {
		if !strings.Contains(h, want) {
			t.Errorf("normal mode lacks %q in\n%s", want, h)
		}
	}
	// Bonbon is markdown only: the HTML anchors go, the headings' own addresses stay.
	Bonbon.Store(true)
	h, _, _ = Markdown(src, u)
	if strings.Contains(h, `<a id=`) || strings.Contains(h, `<a name=`) || strings.Contains(h, "<b>") {
		t.Errorf("Bonbon mode kept HTML:\n%s", h)
	}
	if !strings.Contains(h, `<h2 id="note">`) {
		t.Errorf("Bonbon mode lost the heading address:\n%s", h)
	}
}

func TestPagesCannotNameTheAppsGlobals(t *testing.T) {
	u, _ := url.Parse("https://a.com/p")
	h, _, _ := Markdown([]byte("<a id=\"mardoDocuments\"></a><a name=\"MardoAndroid\"></a><a id=\"webkit\"></a><a id=\"fine\"></a>\n\n## Mardo docs\n"), u)
	for _, bad := range []string{`id="mardoDocuments"`, `name="MardoAndroid"`, `id="webkit"`} {
		if strings.Contains(h, bad) {
			t.Errorf("kept %s in %s", bad, h)
		}
	}
	if !strings.Contains(h, `id="fine"`) || !strings.Contains(h, `<h2 id="mardo-docs">`) {
		t.Errorf("an ordinary anchor, or the heading, was lost: %s", h)
	}
}

func TestHeadingAddresses(t *testing.T) {
	u, _ := url.Parse("https://a.com/p")
	h, _, _ := Markdown([]byte("# Henry's Dashboard\n\n## [Recent](/app/recent)\n\n## Top *Rated* `x`\n\n## Same\n\n## Same\n\n## Same\n\n## 100% ünï\n"), u)
	for _, want := range []string{`id="henrys-dashboard"`, `id="recent"`, `id="top-rated-x"`, `id="same"`, `id="same-1"`, `id="same-2"`, `id="100-ünï"`} {
		if !strings.Contains(h, want) {
			t.Errorf("lacks %s in\n%s", want, h)
		}
	}
	if strings.Contains(h, `id="recentapp`) {
		t.Errorf("a link's address got into a heading's: %s", h)
	}
}

func TestALinkThatOpensAPageInMardoIsKept(t *testing.T) {
	src := "[a](mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md) [b](mardo://open?url=file%3A%2F%2F%2Fetc%2Fpasswd) [c](mardo://other) ![d](mardo://open?url=https%3A%2F%2Fexample.com%2Fp.png)\n"
	out, _, err := Markdown([]byte(src), mustURL("https://example.com/"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	if !strings.Contains(h, `href="mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md"`) {
		t.Errorf("a link that opens a page was dropped: %s", h)
	}
	if strings.Contains(h, "etc") || strings.Contains(h, "mardo://other") {
		t.Errorf("a link that is not for a page was kept: %s", h)
	}
}
