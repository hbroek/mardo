package render

import (
	"bytes"
	"encoding/xml"
	"net/url"
	"strings"

	"golang.org/x/net/html/charset"
)

type opmlNode struct {
	Text    string     `xml:"text,attr"`
	Title   string     `xml:"title,attr"`
	URL     string     `xml:"url,attr"`
	HTMLURL string     `xml:"htmlUrl,attr"`
	XMLURL  string     `xml:"xmlUrl,attr"`
	Nodes   []opmlNode `xml:"outline"`
}

type opmlFile struct {
	XMLName xml.Name   `xml:"opml"`
	Title   string     `xml:"head>title"`
	Body    []opmlNode `xml:"body>outline"`
}

// IsOPML reports whether body is an OPML outline, such as a site's table of contents or a list of feeds.
func IsOPML(body []byte) bool {
	head := body
	if len(head) > 1024 {
		head = head[:1024]
	}
	return bytes.Contains(head, []byte("<opml"))
}

// OPMLMarkdown writes an OPML outline as markdown: its title, then a list in the order of the outline, where a line
// with an address (url, else htmlUrl, else xmlUrl) is a link and a line with lines under it is a list of its own.
// Addresses are made absolute against base, and only http and https ones are links. ok is false when body is not OPML.
func OPMLMarkdown(body []byte, base *url.URL) (md, title string, ok bool) {
	d := xml.NewDecoder(bytes.NewReader(body))
	d.Strict = false
	d.CharsetReader = charset.NewReaderLabel
	var doc opmlFile
	if err := d.Decode(&doc); err != nil {
		return "", "", false
	}
	title = strings.TrimSpace(doc.Title)
	var b strings.Builder
	heading := title
	if heading == "" {
		heading = base.String()
	}
	b.WriteString("# " + markdownEscape(heading) + "\n\n")
	var walk func(nodes []opmlNode, depth int)
	walk = func(nodes []opmlNode, depth int) {
		for _, n := range nodes {
			label := strings.TrimSpace(firstNonEmpty(n.Text, n.Title))
			link := ""
			for _, ref := range []string{n.URL, n.HTMLURL, n.XMLURL} {
				if ref = strings.TrimSpace(ref); ref == "" {
					continue
				}
				if u, err := base.Parse(ref); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
					link = strings.ReplaceAll(u.String(), " ", "%20")
					break
				}
			}
			if label == "" {
				label = link
			}
			if label == "" && len(n.Nodes) == 0 {
				continue
			}
			b.WriteString(strings.Repeat("  ", depth) + "- ")
			switch {
			case link != "":
				b.WriteString("[" + markdownEscape(label) + "](<" + link + ">)")
			default:
				b.WriteString(markdownEscape(label))
			}
			b.WriteString("\n")
			walk(n.Nodes, depth+1)
		}
	}
	walk(doc.Body, 0)
	return b.String(), title, true
}

var markdownSpecial = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "&", `\&`, "~", `\~`, "|", `\|`, "#", `\#`)

func markdownEscape(s string) string {
	return markdownSpecial.Replace(strings.Join(strings.Fields(s), " "))
}
