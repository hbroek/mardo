package core

import (
	"strings"
	"testing"

	"mardo/internal/bookmarks"
)

func TestNavItems(t *testing.T) {
	root, err := bookmarks.ParseMarkdown(strings.NewReader("# Site\n\n- **Docs**\n  - [Intro](<https://x.test/intro>) — Start here\n  - [Mail](<mailto:a@x.test>)\n- [Home](<https://x.test/>)\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := navItems(root)
	if len(got) != 2 || got[0].Name != "Docs" || got[0].URL != "" || got[1].URL != "https://x.test/" {
		t.Fatalf("top level: %+v", got)
	}
	if len(got[0].Items) != 1 || got[0].Items[0].Name != "Intro" || got[0].Items[0].Description != "Start here" {
		t.Fatalf("Docs: %+v", got[0].Items)
	}
}
