package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, d := range []string{"Zeta", "alpha", ".hidden"} {
		if err := os.Mkdir(filepath.Join(home, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"b.md", "A.TXT", "c.markdown", "pic.png", "notes.docx", ".dot.md"} {
		if err := os.WriteFile(filepath.Join(home, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c := &Core{}
	list, err := c.ListFolder("")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range list.Entries {
		names = append(names, e.Name)
	}
	want := []string{"alpha", "Zeta", "A.TXT", "b.md", "c.markdown"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v, want %v", names, want)
		}
	}
	if !list.Entries[0].Folder || list.Entries[2].URL == "" {
		t.Errorf("folder/url flags wrong: %+v", list.Entries)
	}
	if _, err := c.ListFolder(filepath.Dir(home)); err == nil {
		t.Error("listing above home should fail")
	}
	if _, err := c.ListFolder(filepath.Join(home, "alpha", "..", "..")); err == nil {
		t.Error("a .. escape should fail")
	}
	if l, err := c.ListFolder(filepath.Join(home, "alpha")); err != nil || len(l.Entries) != 0 {
		t.Errorf("empty folder: %v %v", l, err)
	}
}

func TestRenamePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	os.Mkdir(filepath.Join(home, "dir"), 0o755)
	os.WriteFile(filepath.Join(home, "a.md"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(home, "b.md"), []byte("y"), 0o644)
	c := &Core{}

	got, err := c.RenamePath(filepath.Join(home, "a.md"), "notes")
	if err != nil || got != filepath.Join(home, "notes.md") {
		t.Fatalf("keep extension: %q %v", got, err)
	}
	if _, err := os.Stat(got); err != nil {
		t.Error("renamed file missing")
	}
	if got, err := c.RenamePath(filepath.Join(home, "dir"), "folder.d"); err != nil || got != filepath.Join(home, "folder.d") {
		t.Errorf("folder: %q %v", got, err)
	}
	for _, tc := range []struct{ path, name string }{
		{filepath.Join(home, "notes.md"), "b.md"},     // exists
		{filepath.Join(home, "notes.md"), "../x.md"},  // leaves the folder
		{filepath.Join(home, "notes.md"), "pic.png"},  // would vanish from the list
		{filepath.Join(home, "notes.md"), " "},        // empty
		{home, "other"},                               // the home folder itself
		{filepath.Join(filepath.Dir(home), "x"), "y"}, // outside
	} {
		if _, err := c.RenamePath(tc.path, tc.name); err == nil {
			t.Errorf("RenamePath(%q, %q) should fail", tc.path, tc.name)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(home, "b.md")); string(b) != "y" {
		t.Error("b.md was overwritten")
	}
}

func TestNewFolderAndNewFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	c := &Core{}
	dir, err := c.NewFolder("", "notes")
	if err != nil || dir != filepath.Join(home, "notes") {
		t.Fatalf("NewFolder = %q, %v", dir, err)
	}
	if _, err := c.NewFolder("", "notes"); err == nil {
		t.Error("an existing name should be refused")
	}
	u, err := c.NewFile(dir, "today")
	if err != nil || u == "" {
		t.Fatalf("NewFile = %q, %v", u, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "today.md")); err != nil {
		t.Error("the file was not made with .md")
	}
	for _, tc := range []struct{ dir, name string }{
		{dir, "today"}, {dir, "pic.png"}, {dir, "../x"}, {dir, ".hidden"}, {filepath.Dir(home), "x"}, {dir, ""},
	} {
		if _, err := c.NewFile(tc.dir, tc.name); err == nil {
			t.Errorf("NewFile(%q, %q) should fail", tc.dir, tc.name)
		}
	}
	if _, err := c.NewFolder(filepath.Dir(home), "x"); err == nil {
		t.Error("a folder outside home should be refused")
	}
}

func TestDeletePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	c := &Core{}
	mk := func(rel, text string) string {
		p := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	note, png, full := mk("a.md", "x"), mk("p.png", "x"), mk("full/in.md", "x")
	empty := filepath.Join(home, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	mk("empty/.DS_Store", "")
	if err := c.DeletePath(note); err != nil {
		t.Errorf("a markdown file: %v", err)
	}
	if err := c.DeletePath(empty); err != nil {
		t.Errorf("an empty folder: %v", err)
	}
	for _, p := range []string{png, filepath.Dir(full), home, filepath.Dir(home), "relative.md"} {
		if err := c.DeletePath(p); err == nil {
			t.Errorf("DeletePath(%q) should fail", p)
		}
	}
	if _, err := os.Stat(full); err != nil {
		t.Error("what was in a folder that was refused is gone")
	}
}
