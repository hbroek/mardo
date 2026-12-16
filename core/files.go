package core

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mardo/internal/fetch"
)

// FileEntry is one row of the file browser: a folder, or a markdown or text file.
type FileEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	URL    string `json:"url"` // the file address of a file; empty for a folder
	Folder bool   `json:"folder"`
}

// FolderList is what ListFolder returns: the folder that was listed and what it holds.
type FolderList struct {
	Path    string      `json:"path"`
	Home    string      `json:"home"` // the user's home folder
	Entries []FileEntry `json:"entries"`
}

// browsable reports whether the file browser shows a file with this name.
func browsable(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".txt":
		return true
	}
	return false
}

// within reports whether path is root or lies inside it.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ListFolder lists the folders and the .md, .markdown and .txt files in dir, folders first.
// An empty dir means the user's home folder, which is also as far up as it goes. Names that
// start with a dot are left out.
func (a *Core) ListFolder(dir string) (*FolderList, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	if dir == "" {
		dir = home
	}
	dir = filepath.Clean(dir)
	if !filepath.IsAbs(dir) || !within(home, dir) {
		return nil, errors.New("only the home folder can be browsed")
	}
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	list := &FolderList{Path: dir, Home: home, Entries: []FileEntry{}}
	for _, it := range items {
		name := it.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		p := filepath.Join(dir, name)
		isDir := it.IsDir()
		if it.Type()&os.ModeSymlink != 0 { // a link counts as what it points to
			if st, err := os.Stat(p); err == nil {
				isDir = st.IsDir()
			}
		}
		switch {
		case isDir:
			list.Entries = append(list.Entries, FileEntry{Name: name, Path: p, Folder: true})
		case browsable(name):
			list.Entries = append(list.Entries, FileEntry{Name: name, Path: p, URL: fetch.FileURL(p)})
		}
	}
	sort.SliceStable(list.Entries, func(i, j int) bool {
		a, b := list.Entries[i], list.Entries[j]
		if a.Folder != b.Folder {
			return a.Folder
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return list, nil
}

// RenamePath gives the file or folder at path a new name, in the same folder, and returns its new
// path. Only things inside the home folder can be renamed, and nothing that already exists is
// overwritten. A file keeps its kind: a name with no extension gets the old one, and a name that
// would make the file disappear from the file browser is refused.
func (a *Core) RenamePath(path, name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) || path == home || !within(home, path) {
		return "", errors.New("only things inside the home folder can be renamed")
	}
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\:`) || strings.ContainsRune(name, 0) {
		return "", errors.New("that is not a usable name")
	}
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !st.IsDir() {
		if filepath.Ext(name) == "" {
			name += filepath.Ext(path)
		}
		if !browsable(name) {
			return "", errors.New("a file here must end in .md, .markdown or .txt")
		}
	}
	dest := filepath.Join(filepath.Dir(path), name)
	if dest == path {
		return path, nil
	}
	if _, err := os.Lstat(dest); err == nil && !strings.EqualFold(dest, path) {
		return "", errors.New("there is already something with that name")
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err := os.Rename(path, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// usableName is a name for something made in a folder: one part, nothing that moves out of the folder.
func usableName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\:`) || strings.ContainsRune(name, 0) {
		return "", errors.New("that is not a usable name")
	}
	return name, nil
}

// inHome checks that dir is a folder inside (or is) the home folder, and returns it cleaned.
func inHome(dir string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if dir == "" {
		dir = home
	}
	dir = filepath.Clean(dir)
	if !filepath.IsAbs(dir) || !within(home, dir) {
		return "", errors.New("only things inside the home folder can be made")
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", errors.New("that is not a folder")
	}
	return dir, nil
}

// NewFolder makes a folder called name in dir (the home folder for "") and returns its path. Nothing is overwritten.
func (a *Core) NewFolder(dir, name string) (string, error) {
	dir, err := inHome(dir)
	if err != nil {
		return "", err
	}
	if name, err = usableName(name); err != nil {
		return "", err
	}
	p := filepath.Join(dir, name)
	if _, err := os.Lstat(p); err == nil {
		return "", errors.New("there is already something with that name")
	}
	return p, os.Mkdir(p, 0o755)
}

// NewFile makes an empty markdown file called name in dir (the home folder for "") and returns its address. A name
// with no extension gets .md. Nothing is overwritten.
func (a *Core) NewFile(dir, name string) (string, error) {
	dir, err := inHome(dir)
	if err != nil {
		return "", err
	}
	if name, err = usableName(name); err != nil {
		return "", err
	}
	if filepath.Ext(name) == "" {
		name += ".md"
	}
	if !browsable(name) {
		return "", errors.New("a file here must end in .md, .markdown or .txt")
	}
	p := filepath.Join(dir, name)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return "", errors.New("there is already something with that name")
		}
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return fetch.FileURL(p), nil
}

// DeletePath removes the file or the empty folder at path, for good. Only things inside the home folder (not the home
// folder itself) go, and a folder must hold nothing (a .DS_Store does not count).
func (a *Core) DeletePath(path string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) || path == home || !within(home, path) {
		return errors.New("only things inside the home folder can be deleted")
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if st.IsDir() {
		items, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, it := range items {
			if it.Name() != ".DS_Store" {
				return errors.New("the folder is not empty: delete what is in it first")
			}
		}
		_ = os.Remove(filepath.Join(path, ".DS_Store"))
	} else if !browsable(path) {
		return errors.New("only .md, .markdown and .txt files can be deleted here")
	}
	return os.Remove(path)
}
