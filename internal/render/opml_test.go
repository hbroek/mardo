package render

import (
	"net/url"
	"strings"
	"testing"
)

func TestOPMLMarkdown(t *testing.T) {
	src := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0"><head><title>My documents</title></head><body>
<outline text="home" type="link" url="https://x.test/home"/>
<outline text="Blog [2026]" >
  <outline text="first *post*" url="/blog/first"/>
  <outline text="evil" url="javascript:alert(1)"/>
</outline>
<outline text="A feed" type="rss" xmlUrl="https://x.test/feed.xml" htmlUrl="https://x.test/"/>
</body></opml>`
	base, _ := url.Parse("https://x.test/.well-known/toc.opml")
	if !IsOPML([]byte(src)) {
		t.Fatal("not seen as OPML")
	}
	md, title, ok := OPMLMarkdown([]byte(src), base)
	if !ok || title != "My documents" {
		t.Fatalf("%v %q", ok, title)
	}
	for _, want := range []string{
		"# My documents\n",
		"- [home](<https://x.test/home>)\n",
		"- Blog \\[2026\\]\n",
		"  - [first \\*post\\*](<https://x.test/blog/first>)\n",
		"  - evil\n",
		"- [A feed](<https://x.test/>)\n",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in\n%s", want, md)
		}
	}
	if strings.Contains(md, "javascript") {
		t.Errorf("an unsafe address is kept:\n%s", md)
	}
}
