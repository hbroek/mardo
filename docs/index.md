# Mardo: read the web as markdown, write it back

<img src="https://mardo.henryvandenbroek.com/mardo-marten-hero.svg" width="110" alt="Mardo the Marten, waving and holding a page with the M-down mark">

Mardo is a small browser and author for markdown. It asks servers for markdown, shows it cleanly, and saves your changes back where the server allows.

Free and open source (MIT). macOS, Windows, Linux, iPhone, iPad and Android.

![Mardo on a Mac, showing a markdown page with its toolbar, tabs and address bar](https://mardo.henryvandenbroek.com/mardo-desktop.jpg)

- [Download Mardo](https://github.com/hbroek/mardo/releases/latest)
- [Mardo on the App Store](https://apps.apple.com/app/id6830193468)
- [Mardo on Google Play](https://play.google.com/store/apps/details?id=com.henryvandenbroek.mardo)
- [View on GitHub](https://github.com/hbroek/mardo)
- [Where can I find markdown on the web?](find-markdown.md)
- [Privacy policy](privacy.md)

## A browser that prefers markdown

Plain text pages load fast, read well and are easy to keep, copy and hand to an AI.

- **Asks for markdown.** Sends `Accept: text/markdown`, and looks for a `.md` version of ordinary pages and a site's `llms.txt`. Tables, task lists and footnotes render properly.
- **Convert any page.** No markdown version? One click maps an HTML page's headings, lists, links, images and tables to markdown, or has your AI model rewrite it.
- **Write it back.** Where a server allows it, Mardo turns into an editor and saves with `PUT`, using your saved login (or signing in with the site) and warning you if the page changed meanwhile. Where it allows, you can add and delete pages too, and add pictures by dropping or pasting them.
- **Bookmarks that you own.** Folders, descriptions, keywords and search by typing in the address bar. Keep them on your computer or in a LinkaGoGo folder.
- **Tabs and history.** Tabs with their own history, restored on the next start. Back, Forward and Reload return you to where you were scrolling. History is itself a markdown page you can save.
- **Private by default.** Logins for each site go in your system keychain and are sent only to that exact site. Nothing is sent to an AI service until you allow it.
- **Open any .md file.** Double click a markdown file to read it. Save any page as a `.md` file, or copy its markdown in one click.
- **Edit the page as it reads.** The **Visual** button in the edit bar shows the page the way it reads, with headings, pictures and tables drawn, and a formatting bar for bold, italic, links, lists, pictures and tables. You still edit the same markdown text, and **Raw** shows it. The line under the cursor shows its markdown.
- **A site's own list.** A site can name a list of its pages in its `bonbon.json`, in the [open markdown bookmark format](https://github.com/hbroek/open-markdown-bookmark-format). A **Site** tab in the Navigator shows it as folders and links, beside your bookmarks and files.
- **Outlines as lists.** A table of contents (an OPML file such as `/.well-known/toc.opml`) opens as a list of links, in either mode.
- **Add pictures.** In the editor, the **Image** button chooses a file, and a pasted or dropped picture works too. On your computer it is copied next to the page; on a server that says where pictures go, it is sent there, and the page links to it. A picture address, or a file, also opens on its own as a page.
- **Write without distraction.** A word count with a daily goal, a **Focus** mode that dims all but the paragraph or sentence you are in, typewriter scrolling, and a key to grow the selection by word, sentence and paragraph.
- **Preview as you write.** An optional live preview sits beside the editor, or below it, and follows what you type. A cheatsheet puts markdown syntax in the text with one click.
- **Files next to your bookmarks.** Switch the Navigator to the markdown and text files in your home folder. Pin a folder as the root, make, rename and delete files and folders, and open a file in a tab.
- **Your look.** Follows light and dark, with six color schemes, a full-width mode for big screens, and a button to float images left or right or center them.
- **Page styles.** Set the text as Basic, Book, Classic, Mono or Newsprint, or with a CSS file of your own in a stylesheets folder. The format is the one Bonbon's stylesheets use, and a style only touches the page, never the toolbar.
- **Send to.** A toolbar of actions sends the page you are reading, or the text you selected, to a service, an API or the clipboard, with its title and address filled in. Examples search Google, Claude or ChatGPT for the selection. An action is a small markdown file in an actions folder: what a bookmarklet does in a browser, without running any page code.
- **Front matter and macros.** A page can start with a title, an author, a date, arrows to the previous and next page and a picture at the side. `{{page.title}}` and the like put any of those values in the text, and the cheatsheet adds them with one click.
- **Find and replace.** Cmd/Ctrl+F finds in the page with a count and arrows, in rendered pages, the source and while you edit. Replace one or all, each a single undo.
- **A right-click menu.** On a link: open in a tab, as the web page or in your browser, download the file, bookmark or copy it. On text: copy as a quote, explain, simplify, translate, search or share. On an image: save or copy it.
- **Links to a passage.** Copy a link that highlights the text you selected. Open one in Mardo and the passage is found and scrolled into view.
- **Links that open Mardo.** A `mardo://open?url=…` link opens a page in the app, on macOS, Windows, Linux, iPhone, iPad and Android. [Try it: open this site's markdown in Mardo](open.html?url=https%3A%2F%2Fmardo.henryvandenbroek.com%2Findex.md). [How to write one](open.md).
- **A network console.** See every request with its status, headers, timing and size. Cookie and token values stay hidden.

## How a page gets here

Mardo asks first, falls back politely, and always tells you which one you got.

1. Ask the server for markdown with a normal request. A site that answers one address with markdown or the web page, by what is asked for, sends markdown, and Mardo offers **View the web page**.
2. Got the web page? Follow what it points to: a `Link` header or `<link rel="alternate">` naming a markdown version, its `.md` twin, the site's `llms.txt`, or its feed.
3. Still none? Show the title and links, with a **Convert to markdown** button.

Not sure where to start? [Where can I find markdown on the web?](find-markdown.md)

```
# what Mardo sends
GET /docs/guide
Accept: text/markdown, text/x-markdown;q=0.9, …

# what it can send back, when the server allows
PUT /docs/guide
If-Match: "3f9a…"
Content-Type: text/markdown
```

## AI that reads with you

Use the model you like: Claude, OpenAI, Gemini, a local Ollama, or any compatible server. On an iPhone it can be Apple Intelligence, running on the device itself.

- **Summarize, outline, translate.** Condense a long page, find your way around it, or read it in another language. The result appears above the page.
- **Ask about the page.** Chat with the page open. Conversations are saved per page and you can delete them any time.
- **Compare tabs.** Pick several open pages and see what they agree on and where they differ.
- **Edit with words.** Tell the AI what to change in a markdown page, review the highlighted differences, and keep or discard them.
- **Tidy your bookmarks.** Suggest titles, keywords and folders. You review every suggestion before anything changes.
- **You decide what leaves.** Page text goes only to the provider you choose, and only after you allow it. A model on your own computer sends nothing out.

## Bonbon mode

A switch for the markdown-only web, as the [charter](https://github.com/scripting/myMarkdownBlog/blob/main/docs/charter.md) of Dave Winer's BonBon browser has it: pages are markdown, and nothing gets between the writer's words and you. It is off by default.

- **Markdown only.** Requests ask for markdown and OPML, and a page is markdown. HTML in the text is dropped, SVG pictures are links, and a web page, feed or other text shows as it is. A clicked link to a web page opens in your own browser.
- **Arrows from the table of contents.** A page with no arrows of its own gets them from the site's `/.well-known/toc.opml`. The right arrow is the newer page, and a folder can have a table of contents of its own.
- **A site's own search.** If a site's `bonbon.json` names a search, the words you type in the address bar also show its results, ahead of your bookmarks and history, with links to each part.
- **Mirrors and names.** A link to the web page a markdown site mirrors opens the markdown page, and a site read at a repository's address offers the name its owner would like for it.

## Your own web of Markdown

[mardo-r2](https://github.com/hbroek/mardo-r2) is a small Cloudflare Worker that keeps your notes and posts in R2 storage and serves them as markdown.

- **Read and edit in Mardo.** Pages are plain `.md` files. Open them, change them, add and delete them from Mardo; a save that would overwrite a newer version is refused.
- **Publish what you choose.** Everything is private until a page says `publish: true`. Published pages go into an RSS 2.0 feed with `source:markdown`.
- **Loosely joined.** Plain HTTP, OPML, a search and a `bonbon.json` that gives Mardo its Site tab. Free and open source, in about one source file.

## Markdown Cloud

[Markdown Cloud](https://www.markdown-cloud.com/) keeps your pages and pictures on a server, private until you publish them. It follows the same plain HTTP that Mardo speaks, so nothing in Mardo is made for it.

- **Edit and add.** Open a page there, edit it and save with `PUT`, add a page, or delete one, with your saved login.
- **Pictures by the standards.** A page names where its pictures go with a `Link` header (`rel="collection"`). Mardo sends the picture there with `POST` and a `Slug`, reads the `Location` it gets back and writes the link. A refusal, such as a plan's size limit, is shown as the server worded it.
- **Private pictures show.** A picture on a private page is read with the same login, in the editor and on the page.
- **Any server can do it.** The rules are in the README. A site that sends the same header and takes the same `POST` works the same way.

## Download

Pick your system on the [latest release page](https://github.com/hbroek/mardo/releases/latest). Or build it yourself from the source; the README shows how.

- **macOS** (Apple silicon, macOS 13+). Signed and notarized by Apple, so it opens without warnings.
- **Windows** (64-bit). Not code-signed yet, so SmartScreen may warn about an unknown publisher: choose More info, then Run anyway.
- **Linux** (64-bit, GTK and WebKit). A tarball with an installer script and desktop entry. Needs `libgtk-3` and `libwebkit2gtk-4.1`.
- **iPhone and iPad** ([App Store](https://apps.apple.com/app/id6830193468)). The same core runs in an iOS app with a thumb-friendly layout and Apple Intelligence built in.
- **Android** ([Google Play](https://play.google.com/store/apps/details?id=com.henryvandenbroek.mardo)). The same core runs in an Android app with the same thumb-friendly layout as the iPhone.

---

Mardo is open source under the [MIT license](https://github.com/hbroek/mardo/blob/main/LICENSE).
[Source](https://github.com/hbroek/mardo) · [Releases](https://github.com/hbroek/mardo/releases) · [Issues](https://github.com/hbroek/mardo/issues) · [Find markdown](find-markdown.md)
