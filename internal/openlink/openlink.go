// Package openlink reads the links that ask Mardo to open a page: mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md.
package openlink

import (
	"net/url"
	"strings"
)

// Longest bounds a link.
const Longest = 8192

// Parse reads such a link. The address is its url parameter and must be a web address (http or https): a link cannot
// make Mardo open a file or do anything but show a page, as if the address had been typed. The same link works
// as mardo:open?url=… ok is false for anything else.
func Parse(arg string) (address string, ok bool) {
	if len(arg) > Longest || !strings.HasPrefix(strings.ToLower(arg), "mardo:") {
		return "", false
	}
	u, err := url.Parse(arg)
	if err != nil || !strings.EqualFold(u.Scheme, "mardo") {
		return "", false
	}
	action := u.Host
	if action == "" {
		action = strings.Trim(u.Opaque+u.Path, "/")
	}
	if !strings.EqualFold(action, "open") || (u.Host != "" && u.Path != "" && u.Path != "/") {
		return "", false
	}
	target, err := url.Parse(u.Query().Get("url"))
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return "", false
	}
	return target.String(), true
}

// Resolve is the address a link names, or arg itself when it is not such a link.
func Resolve(arg string) string {
	if address, ok := Parse(arg); ok {
		return address
	}
	return arg
}
