package core

import (
	"net/url"
	"path/filepath"
	"strings"

	"mardo/internal/fetch"
	"mardo/internal/openlink"
)

// Files the system asked the app to open (a double click in the file manager, an argument on the
// command line) wait here until the page takes them: it may not be up yet when the request comes.

// QueueOpen asks the page to open path. It is a function rather than a method so that the frontend cannot call it.
func QueueOpen(a *Core, path string) {
	a.openMu.Lock()
	a.opens = append(a.opens, path)
	a.openMu.Unlock()
	a.host.Emit("open-requests", nil)
}

// TakeOpenRequests returns the files the system asked to open since the last call.
func (a *Core) TakeOpenRequests() []string {
	a.openMu.Lock()
	defer a.openMu.Unlock()
	out := append([]string{}, a.opens...)
	a.opens = nil
	return out
}

// OpenablePath says whether a command-line argument names something the app can open, and what it is: a document
// (workDir is where the other instance was started, for relative names), a web address a mardo: link names, or a
// file:// address a file manager passes.
func OpenablePath(workDir, arg string) (string, bool) {
	if address, ok := OpenLink(arg); ok {
		return address, true
	}
	if rest, ok := strings.CutPrefix(arg, "file://"); ok {
		u, err := url.Parse("file://" + rest)
		if err != nil || (u.Host != "" && u.Host != "localhost") {
			return "", false
		}
		arg = fetch.FilePath(u) // /C:/x on Windows is C:\x
	}
	switch filepath.Ext(arg) {
	case ".md", ".markdown", ".mdown", ".txt":
	default:
		return "", false
	}
	if !filepath.IsAbs(arg) && workDir != "" {
		arg = filepath.Join(workDir, arg)
	}
	return arg, true
}

// OpenLink reads a link that asks Mardo to open a page: mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md (see package
// openlink). It says whether arg is one, and the address it names.
func OpenLink(arg string) (string, bool) { return openlink.Parse(arg) }
