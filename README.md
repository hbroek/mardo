# Mardo

**Website and downloads: [mardo.henryvandenbroek.com](https://mardo.henryvandenbroek.com/)** · [iPhone and iPad: App Store](https://apps.apple.com/app/id6830193468) · [Android: Google Play](https://play.google.com/store/apps/details?id=com.henryvandenbroek.mardo)

A small desktop browser and author for markdown: read pages, and write them back where the server allows. It asks servers for markdown, renders it, and falls back to a
title plus link list when a page is not markdown. Go backend, HTML/CSS/JS frontend, built with
[Wails](https://wails.io) so it runs on macOS, Windows and Linux with the system webview.

Want a server of your own for markdown? [mardo-r2](https://github.com/hbroek/mardo-r2) is a small Cloudflare Worker that keeps pages in R2, lets you read, edit and publish them with Mardo, and offers a feed, a table of contents, a search and a Site tab list.

## Features

- Address bar, back, forward, reload, and a history (saved between runs; **History** is in the ☰ menu)
- Requests `Accept: text/markdown`; renders markdown (GFM tables, task lists, footnotes) as sanitized HTML
- **Source** button shows the raw markdown. When the server allows saving (`Allow: PUT`, optionally `Link: <…>; rel="edit"` on the same server), an
  **Edit** button turns it into an editor; saving sends `PUT` with the saved credentials and `If-Match` from the page's `ETag`,
  and says so if the document changed in the meantime. A server can also say a page may be **added** under an address
  (`Allow: POST`, answered with `201` and a `Location` on the same server) or **deleted** (`Allow: DELETE`, sent with `If-Match`):
  the right-click menu and the ☰ menu then offer *New … here…* and *Delete this page…*. A save, add or delete is never sent on to another address when a server redirects it.
- A native menu bar (File, Edit, View, Bookmarks, Tools; plus the app and Window menus on macOS) has the same actions as the toolbar and
  shortcuts; Edit > Select All selects the field, bookmarks, chat or page you are in. On Windows and Linux it lists the shortcuts and the
  page handles the keys; the ☰ menu stays everywhere
- **File > New Page** (Cmd/Ctrl+N) opens an empty markdown page in edit mode; **File > Open Page…** (Cmd/Ctrl+O) opens a file from disk. A new page is only in the window until you press Save, which asks where to put the file; Cancel, or the pencil, closes it without leaving anything on disk. The AI panel can draft its first text
- Not markdown? Shows the page title and the links found on it. Before that, a web page (HTML) is checked for a markdown version by the
  convention that `/about` has one at `/about.md` (`/docs/` at `/docs/index.md`, `/guide.html` at `/guide.md`; a site's root also tries `/llms.txt`); if the server has it, you get that, with a
  note and a link to the original page. Addresses with a query are not checked. Turn this off under ☰ or Tools > Look for Markdown Versions
- An HTML page with no markdown version has a **Convert to markdown** button: its headings, paragraphs, emphasis, links, images, lists, quotes, code and tables are mapped to markdown syntax, keeping the main content and leaving out navigation, scripts and forms. With an AI provider set up there is also **Convert with AI**, which has the model rewrite the page; it says so on the result, since a model can leave out or change things. The converted page can be saved or copied like any markdown page, and the original is one click away
- RSS and Atom feeds render as a list of posts; an item's `<source:markdown>` is used when present
- OPML outlines (a site's `/.well-known/toc.opml`, a list of feeds) render as a list of links, in the order of the outline, in either mode
- `http`, `https` and `file://`; drop a `.md` file on the window to open it. Relative links and images work,
  including local images for pages opened from disk
- **History** in the ☰ menu generates a markdown page of everything you visited
- **Save page** (☰ menu, Cmd/Ctrl+S) writes a markdown page as it is, a feed as a document of its entries, and any other page as its title, address and links. The **Copy markdown** button at a page's top right (Cmd/Ctrl+Shift+C) puts the markdown on the clipboard.
- Tabs, each with its own back/forward history; open tabs are restored on the next start (only the selected one is loaded right away). Cmd/Ctrl+click or middle-click a link to open it in a background tab; click a bookmark with Cmd/Ctrl, or right-click it, to open it in a new tab.
- **Find and replace.** Cmd/Ctrl+F (Edit menu) finds in the page, the source and the editor, with a count and arrows; Option+Cmd+F or Ctrl+H adds Replace and Replace All while editing.
- **Navigator panel.** The side panel (Cmd/Ctrl+B) is the Navigator, with views for Bookmarks, Files (desktop), Site (when the site offers a list) and Contents (the headings of the page, when it has any; a click scrolls to one). Files lists the folders and the `.md`, `.markdown` and `.txt` files of your home folder; folders load when opened and a click opens the file in the page (Cmd/Ctrl+click for a new tab). Right-click a folder to **Pin as Root** (kept across runs; × unpins), **Rename…**, add a **New Folder…** or **New File…** in it, or **Delete…** it when it is empty; a file can be opened in a new tab, renamed or deleted; F2 renames. Everything stays inside the home folder, nothing is overwritten, and a delete asks first and cannot be undone.
- **Visual editor.** The **Visual** button in the edit bar shows the page the way it reads and keeps it editable, over the same markdown text (the hidden text box is still the one store, so saving, find and replace and undo work as before). Marks (`**`, `#`, link addresses) hide away from the cursor line and show on it. A formatting bar shows what the cursor is in (bold, italic, link, heading level, list, quote) and has buttons for them, plus **Image** (see *Adding pictures* below) and **Table** (a small wizard). Pictures and tables are drawn where they are; `{{page.title}}` and other front matter macros show their values. **Raw** goes back to the text box; the choice is remembered. The cheatsheet and the preview are for Raw.
- **Adding pictures.** While editing, the **Image** button offers **Choose a file…** or **Link to an address**; pasting an image from the clipboard or dropping an image file on the window adds it too. On a page on your computer the picture is copied into the page's folder; on a page on a server it is sent to the address the page names for pictures. Either way the link `![name](picture.png)` is written at the cursor. PNG, JPEG, GIF and WebP, up to 15 MB: see **Adding pictures to a page** below.
- **Writing aids.** A word count with an optional daily goal (click it), growing and shrinking the selection by word, sentence and paragraph (Cmd+Option+↑/↓, Ctrl+Alt+↑/↓ elsewhere), a **Focus** mode that dims all but the paragraph or sentence you are in (tables too), and **Typewriter** scrolling that holds the line you type on at the top, middle or bottom.
- **Pictures as pages.** An address that is a PNG, JPEG, GIF or WebP, or the path of one on your computer, opens as a page showing the picture. Pictures on the page's own server are fetched with the login saved for it, so a private picture shows.
- **Links that open Mardo.** `mardo://open?url=https%3A%2F%2Fexample.com%2Fa.md` opens that page on macOS, Windows, Linux, iPhone, iPad and Android; the page [`open.html?url=…`](https://mardo.henryvandenbroek.com/open.html) on the Mardo site is the same link for places that only allow web addresses. See **Links that open Mardo** below.
- **Quitting** asks about each tab with unsaved changes: save, discard or keep editing. A save that fails stops the quit.
- **Preview and cheatsheet** while editing. **Preview** in the edit bar shows the page as it will look, beside the text box or stacked below it (draggable divider, scrolls with the editor, choices remembered). **Cheatsheet** opens a panel of markdown syntax; choosing an entry puts it in the text, around the selection if there is one.
- **Right-click menu** (desktop). On a link: open (in a tab, as the web page, in your browser), download the file, bookmark, copy (also as a markdown link) or share. On selected text: copy, copy as a quote, copy a link that highlights it (`#:~:text=`, which Mardo also follows), explain, simplify, translate, find, search bookmarks or the web, share. On an image: open, save, copy. Elsewhere: back, reload, copy markdown, save, print, find, source, edit, summarize.
- **Images** can be floated left or right or centered with the button beside the full-width one. Back, Forward and Reload return to the scroll position you left.
- A network console (hidden by default; `>_` button or Cmd/Ctrl+J) lists every request with its status code;
  click the bar to see request and response headers, timing and size. Cookie and token values are hidden
- Bookmarks with folders, descriptions and keywords: see below
- The ☰ menu at the far right holds Site credentials, the theme (follow the OS by default, or Light or Dark), the color scheme (Violet by default, Ocean, Forest, Sunset, Rose or Graphite), the **Page style** (see below) and **Bonbon mode** (see below)
- **Front matter** at the top of a page gives it a title, arrows to the previous and next page and a picture at the side, and `{{page.title}}`-style macros place its values in the text: see below
- **Send to** actions, in a toolbar you switch on in the ☰ menu, send the page you are reading to a service, an API or the clipboard: see below
- Sites that need a login: see below

| Shortcut | Action |
|---|---|
| Cmd/Ctrl+L | Focus the address bar |
| Cmd/Ctrl+R | Reload |
| Alt+← / Alt+→ (Cmd+[ / Cmd+] on Mac) | Back / forward |
| Cmd/Ctrl+U | Toggle markdown source |
| Cmd/Ctrl+N, Cmd/Ctrl+O | New page (an empty markdown page in edit mode), open a page from disk |
| Cmd/Ctrl+E | Edit this page, when it can be changed; again to stop |
| Cmd/Ctrl+S | Save the page as a markdown file, or save your edit while editing (also in the ☰ menu) |
| Cmd/Ctrl+Shift+C | Copy the page's markdown to the clipboard (Edit > Copy All; the button at the page's top right does the same) |
| Cmd/Ctrl+D | Add or edit the bookmark for this page |
| Cmd/Ctrl+B | Open the Navigator panel and move into it (again to close it) |
| Cmd/Ctrl+J | Show / hide the network console |
| Cmd/Ctrl+Shift+A | Show / hide the Interact with this page panel |
| Cmd/Ctrl+T, Cmd/Ctrl+W | New tab, close tab |
| Ctrl+Tab / Ctrl+Shift+Tab, Cmd/Ctrl+Shift+[ / ], Cmd/Ctrl+1–9 | Switch tabs (9 is the last) |

## Bookmarks

- The ribbon next to the address bar saves the current page (filled when it is already saved). The dialog takes a
  title, address, description, keywords and a folder. The Navigator button at the far left (Cmd/Ctrl+B) shows, in its Bookmarks view, folders
  and bookmarks as a tree; the pencil on a row edits or deletes it, and Bookmarks > New Folder… adds folders. Drag a bookmark or folder onto a folder to move it, or onto empty space for the top level (Esc cancels).
  In the Navigator, use ↑/↓ to move, → / ← to open and close folders, Enter to open a bookmark, **e** to edit and
  Esc to go back to the address bar.
- **Search** by typing in the address bar: several words (`rust async`), a single bare word (`rust`), or anything
  starting with `?` (`?go.dev`; a bare `?` lists everything). Every word must match the title, address,
  description or a keyword. Pages from your browsing history that match (title or address) are merged in
  after the bookmarks, without repeating a bookmarked page. Anything with a dot, colon or slash, like `example.com`, is an address instead.
- **Search by meaning** starts with `@` (`@that article about async rust I read last month`) and needs the AI assistant (see below).
- **Import / Export** (bottom of the Navigator) read and write browser-compatible HTML bookmark files (Chrome, Firefox,
  Safari and others) and markdown lists. Importing merges folders by name and skips a page that is already in the same folder (the same page in another folder is imported).
  Markdown exports look like this, and hand-written files in the same shape import too (headings also work as
  folders):

  ```markdown
  - **Dev**
    - [Go](<https://go.dev/>) — The Go site
      Keywords: lang, go
  ```
- **Where bookmarks are kept** (the ⚙ in the Navigator header): by default a local SQLite file, `bookmarks.db` in the
  app's config folder, or a folder of your [LinkaGoGo](https://www.linkagogo.com) account. For LinkaGoGo, create
  an API key under Account Settings → API Keys, paste it in the dialog, load your folders and
  pick the one to use as this app's top level, or let it create one. If you already signed in to www.linkagogo.com from Site credentials (the key button), that sign-in is used and no key needs pasting. Only that folder and what is inside it is ever
  shown, searched or changed. The key goes to your system keychain (never to a plain file; with no keyring on Linux, to an encrypted file in the config folder). Switching does not move
  bookmarks: export, switch, then import. The choice is saved in `settings.json` next to the database
  (`{"bookmarks": {"backend": "linkagogo", "config": {"root": "<folder id>"}}}`), and further backends plug in
  through `internal/bookmarks`.

## AI assistant

The sparkle button (✨) in the toolbar opens the AI tools; **Summarize this page** shows a summary of the current page in a card above it, and **Suggest from the page**
in the bookmark dialog fills in an empty title, description and keywords for you to edit. Choose a provider under
☰ → **AI assistant**; the first click on either button opens that dialog if nothing is set up.

Any server that speaks the OpenAI chat-completions API works. Presets are filled in for Claude (Anthropic's
compatible endpoint), OpenAI, Google Gemini, Ollama, and Apple's on-device model through `fm serve`
(`http://127.0.0.1:1976/v1`; run `fm serve` first). Or enter your own address and model.

The speech-bubble button (💬, Cmd/Ctrl+Shift+A) opens **Interact with this page**: a conversation about the page in the current tab, in a
panel on the right. Each tab has its own conversation, about one page. It is saved after every answer and comes back when you open
that page again, also after a restart (**Clear** deletes it; ☰ → AI assistant → *Delete saved conversations* deletes them all). The text
of your questions and the answers is kept in `conversations.json` in the config folder, readable only by you, for up to 50 pages. Answers are rendered as markdown, with links that open in the browser, and show the model and how long it took.
On a page you can edit, the panel follows the page: while you only read it, your messages are questions; once you click the pencil to edit, they are
changes to make. The AI writes the whole revised document, which opens as an unsaved draft with **Show changes** (what was removed and added);
nothing is saved until you press Save, and Cancel discards it. Each instruction builds on the current draft. Documents over 60,000 characters are too long for this.
Enter sends and Shift+Enter starts a new line. While a model is working, the **Cancel** button (or Esc) stops it, and so do the Cancel buttons on the summary card and the bookmark suggestion; the question goes back into the box.

**Tag with AI** (a button in the Navigator footer, in the Bookmarks view, or right-click a folder to start with just that folder) asks the AI for a short
title, a description and keywords for many bookmarks at once. You choose the folder and whether to cover only bookmarks that are
missing a title, description or keywords, or every bookmark (new descriptions and keywords replace the old ones). Existing titles are
kept unless you tick *Replace existing titles with short AI titles*. The dialog first says how many pages will be read and the most text that could be
sent. Pages are read two at a time, **Stop** ends the run early, and a rate-limit error from the provider stops it too. Then
a table shows every suggestion with an editable title, description and keywords: nothing is saved until you untick what you do not want and
press **Apply**. Pages that could not be read are listed at the end with the reason.

**Search by meaning** is typed in the address bar with a leading `@`: `@that article about async rust I read last month`. Plain
searches (`rust async`, `?rust`) still need every word to match and never use the AI. The `@` search offers the model your bookmarks and recent
browsing history (up to 400 entries, the most recent ones, and those sharing words with your query first when you have more) and shows the ones it picks, best first, each with the
model's reason. Unlike the other features it sends not the text of a page but the **title, address, folder, keywords and description of each
bookmark and history entry**, so it needs the same permission for servers outside your computer. The results page says what was sent and where. A
keyword results page has a button to rerun the search by meaning, and the other way round. Searches by meaning are not recorded in history.

**Reading tools** (in the same sparkle menu) work on the page in the active tab. **Outline** lists the page's sections with a line on each;
**Translate into** a language you pick keeps the headings, lists, links and code and translates the text (up to the first 30,000 characters);
on a feed, **Digest** groups the entries by topic with links. They appear in the card above the page, like the summary, with a cancel button. Select
some text first and **Explain the selection** or **Simplify the selection** asks the Interact panel about that passage, so you can follow up and the
conversation is saved with the page. The page text goes to your AI provider, as for the summary.

**Sort unfiled** (a button in the Navigator footer, in the Bookmarks view) asks the AI where the bookmarks that sit in no folder belong. It prefers your
existing folders and proposes a new one only when nothing fits. It sends the title, address, keywords and description of each unfiled
bookmark and the names of your folders (50 bookmarks per request), not the pages. You review a table, change any folder (typing a new
path creates it), untick what you do not want, and only then are bookmarks moved.

**Tidy into subfolders** (right-click a folder, next to **Tag with AI**) does the same for the bookmarks directly in one overgrown folder: the AI
sorts them into subfolders of it, preferring the ones that exist, and proposes new ones where several bookmarks share a topic. It never moves a
bookmark outside that folder, and you review the table before anything moves.

**Compare open tabs** (in the sparkle menu) opens a dialog listing your open tabs. Tick two to six, optionally say what to compare, and the
AI writes what the pages have in common and where they differ, with a table when the pages describe comparable things. The tab bar itself has no
checkboxes; the choosing happens in the dialog. The pages share one budget of text, so long pages are cut short.

- The API key is kept in the system keychain, never in `settings.json`.
- A summary, suggestion or question sends the page's text (cut to about 30,000 characters) to the provider. For a server that is not on this
  computer you must tick *Allow sending page text to …* once; servers on this computer need no permission.
- Pages are re-fetched for this, with your saved credentials, so pages behind a login work. Model output is shown
  as sanitized markdown, and the prompts tell the model to ignore instructions inside the page.
- The model can be wrong; the summary card says so.

## Sites that need a login

Open **Site credentials** in the ☰ menu (it is highlighted when the current site has one saved), or use the button on a 401/403 page, and add a credential for a site:

- **Cookies**: paste the `Cookie` request header from your browser's dev tools, or import a `cookies.txt`
  export (any "cookies.txt" browser extension) for that site. Only the cookies for the site you enter are kept.
- **Bearer token** or **username & password** for sites with API tokens or basic auth.
- **Sign in with the site** (OAuth) for a site that offers it (it publishes `/.well-known/oauth-authorization-server`): Mardo identifies itself (with a [client ID metadata document](https://mardo.henryvandenbroek.com/oauth/client.json) when the site accepts one, so the site's page shows Mardo as verified; otherwise it registers itself), opens the site's sign-in page in your browser, and keeps the token it gets in the keychain, renewing it when it runs out. A key in the address bar shows you are signed in. On a page the server does not let you change, a bar offers **Sign in to edit**.

How credentials are handled:

- They are stored in the OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service; where none is running, an encrypted `secrets.bin` in the config folder) and
  never shown again or sent back to the UI.
- They are sent only to the exact origin (scheme, host and port) they were saved for, and are dropped on
  redirects to another origin.
- They are refused for plain `http` except for `localhost` and loopback addresses. To allow a host you trust on your own network, list it in the `MARDO_ALLOW_HTTP` environment variable (comma separated, exact host names, e.g. `MARDO_ALLOW_HTTP=wako.example.com,192.168.1.5`).
- Cookies a site sets are kept between runs in `cookies.bin`, encrypted with a key held in the keychain.
  "Clear saved cookies" removes them.
- The app does **not** read cookies out of other browsers.

Files live in the user config directory (`~/Library/Application Support/mardo` on macOS,
`%AppData%\mardo` on Windows, `~/.config/mardo` on Linux): `history.json`, `history.md`,
`credentials.json` (site names only, no secrets) and `cookies.bin`.

## Adding pictures to a page

**On your computer.** A picture added to a page opened from disk is copied into the page's own folder, named from the file (lower case, words joined by dashes, the ending from what the picture really is). A name that is taken becomes `name-2.png`; an existing file is never replaced. The type is read from the bytes, so a text file named `.png` is refused.

**On a server.** Mardo knows no service by name: it reads what the page's own response says, as it does for saving. A page that can be edited and allows pictures says where they go with a `Link` header (RFC 8288):

```
Link: </u/henry/trip/>; rel="collection"; type="image/png, image/jpeg, image/gif, image/webp"
```

The address may be relative and must be on the page's own server; a page that names none shows no picture upload. Mardo then sends the picture to it (RFC 5023 §9, media collections):

```
POST /u/henry/trip/
Content-Type: image/png
Slug: Beach.png
Authorization: …

<the bytes>
```

- The answer is `201 Created` with a `Location` for the stored picture, which may carry another name (`beach-2.png`) if the name was taken. Mardo writes a link to it relative to the page, whatever the server's layout.
- A refusal is shown as the server wrote it. A body of type `application/problem+json` (RFC 9457) is shown as its `title` and `detail`, so a plan limit or a size reads in words. `503` with `Retry-After` is waited for once, then reported; several pictures go one after another.
- A redirect is never followed for a picture, and a `Location` on another site is not used. Credentials go only to the page's own server.
- Whether a picture is private or public is the server's decision; Mardo sends no such choice. A private picture is read back with the same login as the page.

[Markdown Cloud](https://www.markdown-cloud.com/) does this, so a page there takes pictures by drop, paste or the **Image** menu, and Mardo shows them even on a private page. Any other server that sends the `Link` header and takes the `POST` gets the same.

## Links that open Mardo

A link can open a page in the app:

```
mardo://open?url=https%3A%2F%2Fexample.com%2Fnotes.md
```

The address is the `url` parameter, written with its special characters escaped (`encodeURIComponent`). Only `http` and `https` addresses open: the link shows a page, as if the address had been typed, and cannot open a file or do anything else. A page that has the app's sign-in saved for its site is shown with it, as when typed.

Where a place does not allow a `mardo:` link (email, chat and many sites show only web addresses), use the page on the Mardo site, which starts the app and offers the download when it is not installed:

```
https://mardo.henryvandenbroek.com/open.html?url=https%3A%2F%2Fexample.com%2Fnotes.md
```

How each system hands the link to the app:

- **macOS:** the `mardo` scheme is in the app's `Info.plist` (Wails `info.protocols` in `wails.json`), and `mac.Options.OnUrlOpen` takes the link.
- **Windows:** the installer registers the scheme (`info.protocols`), and the program is started with the link as its argument; a second launch passes it to the open window.
- **Linux:** `mardo.desktop` has `x-scheme-handler/mardo` and `Exec=mardo %U`; `install.sh` makes it the default handler.
- **iPhone and iPad:** a `CFBundleURLTypes` entry in `ios/project.yml`, and `onOpenURL` in `MardoApp.swift`. (The app's own `mardo://app` address, which serves the page inside its web view, is a different use of the name and never leaves the app.)
- **Android:** an intent filter for `mardo://open` in `AndroidManifest.xml`, read in `MainActivity` when the app starts and when it is already open.

All of them end in `core.OpenLink`, which reads the link, and `core.QueueOpen`, the same queue a double clicked file uses.

## Front matter and macros

A page can start with a block of front matter between two `---` lines. It is not part of the text:

```
---
title: A Substack experiment
author: Dave
pubDate: Fri, 13 Nov 2026 15:47:54 GMT
link: https://example.org/posts/a-substack-experiment
urlPrev: 12.md
urlNext: 14.md
rightMarginImage: me.png
---
# {{page.title}}

By {{page.author}} on {{page.pubDate}}.
```

- `title` names the page and its tab, ahead of the first heading. `description`, `author` and `pubDate` are yours to place in the text.
- `favicon` is the address of the page's icon, shown at the left of the address bar. Without it Mardo looks for the root of the domain (`/favicon.ico`), then the first folder of the page (for a site that keeps others in folders), then the icons the site's home page names. Icons are kept in `favicons.json` in the config folder and looked at again after a week. A relative address works; so does a `data:` address.
- `urlPrev` and `urlNext` give the page a left and a right arrow in its upper corners. `rightMarginImage` is the address of a picture shown at the top right of the text, below the arrows. Addresses may be relative; only `http`, `https` and relative addresses are used.
- `{{page.key}}` in the text is replaced with that key's value, for any key you put in the front matter (names are not case sensitive). Keys can nest: under `source:` with `url:` and `title:` indented below it, `{{page.source.title}}` and `{{page.source.url}}` give those values. A macro for a key the page does not have is left as written. When the page has a `link`, `{{page.title}}` becomes a link to it.
- Mardo draws nothing of its own for the title, author or date: the page places them where it wants, with macros.
- Values are single lines; a list or a nested block is ignored.
- The editor's **Cheatsheet** has a *Front matter* group that adds these lines, starting the block or joining the one that is there.

## Page styles

**Page style** in the ☰ menu changes how the text of a page is set: Mardo's own look (the default), or one of Basic, Book, Classic, Mono and Newsprint, or a style of your own. The color scheme and theme still apply, and the paper of Book and Newsprint turns dark in the dark theme. While a style is on, the width, image and Copy markdown buttons are not shown, because the style decides the column and the pictures.

A style is a CSS file in the `stylesheets` folder of Mardo's config folder (`~/Library/Application Support/mardo` on macOS, `%AppData%\mardo` on Windows, `~/.config/mardo` on Linux; **Open stylesheets folder…** in the menu shows it). The folder is read each time the menu opens, so a file you add appears at once. The five built-in styles are copied there when they are missing, so you can edit them or copy one to start your own; an edited file is left alone, and a deleted one comes back at the next start.

The format is the one Bonbon's stylesheets use, so a stylesheet written for Bonbon works too:

- Tokens on `:root` (`--bg`, `--fg`, `--muted`, `--rule`, `--link`, `--font-body`, …), with the dark values under `@media (prefers-color-scheme: dark)` and `:root[data-theme="dark"]`.
- `body` for the reading area, `.page` for the text column, and plain elements (`h1`, `p`, `a`, `blockquote`, `img`, `table`, …) for the markdown. `p > img:first-child` floats a picture at the right and `p > img:only-child` is a standalone picture; the `#` link at the end of an item is `a[title="Direct link to this item."]`.
- Each rule is limited to the page, so a style cannot restyle the toolbar or the panels. `@import` of a file in the folder and the fonts beside it are built in; anything that would fetch from the network is dropped.

## Send to actions

The **Send to toolbar** (switch it on with **Send to toolbar** in the ☰ menu) has a button for each action. An action runs on the page in front: it can open a service's "post this" page with the page's title and address filled in (what a bookmarklet does in a browser), call an API without showing anything, or put a piece of text on the clipboard. Mardo does not run the code of web pages, so this takes the place of bookmarklets.

An action is a markdown file in the `actions` folder of Mardo's config folder (next to `stylesheets`; the **…** button at the end of the toolbar opens it in your file manager, on a computer). The **✎** button at the end of the toolbar, on every platform, opens a page inside Mardo that lists the actions with a link to each file, which opens in the editor (tap the pencil, change it, Save), and three links that make a new action from a template: that is how to edit actions on a phone. A new action is saved under a file name made from its name once you give it one ("Tweet it" becomes `tweet-it.md`). The toolbar reads the folder again each time you come back to Mardo, so a file you add appears at once. Five examples are put there the first time, with a `README.md` that explains every field: **Copy link as markdown**, **Copy selection as a quote**, and three that take the text you selected to **Google**, **Claude** and **ChatGPT**. After that the folder is yours. The front matter says what the action is, and the text after it is the body to send or copy:

```
---
name: Weft it
icon: favicon
url: https://weft.example.com/compose?page={{url}}&ptitle={{title}}&pdesc={{description}}&pimg={{image}}&keywords={{keywords}}
---
```

| Key | Meaning |
| --- | --- |
| `name` | The text in the menu (the file name by default). |
| `icon` | An emoji or a few letters, a picture file next to the action, a web address of a picture, or `favicon` for the icon of the site the action goes to. Pictures from the web are kept in `favicons.json` in the config folder, so they show at once after a restart, and are fetched again after a week. |
| `url` | An http or https address. The placeholders below are filled in, percent-encoded. |
| `method` | `GET` (the default), `POST`, `PUT`, `PATCH` or `DELETE`. |
| `mode` | `browser` opens the address in your default browser (the default for `GET`; your sign-ins there are used). `api` calls it from Mardo without showing anything, with the credentials saved for that site (the default for the other methods). `copy` puts the body on the clipboard and needs no `url`. |
| `contentType` | Of the body. JSON when the body starts with `{` or `[`, else text. |
| `order` | A number: where the button goes in the toolbar, lowest first; actions without one follow by name. |
| `requires` | `selection`: the action only runs with text selected in the page, and says so when there is none. |

The placeholders are `{{url}}`, `{{title}}`, `{{description}}`, `{{image}}`, `{{keywords}}`, `{{selection}}` (the text you selected), `{{body}}` (the page's markdown without its front matter), `{{fullbody}}` (with it), `{{host}}`, `{{date}}`, `{{datetime}}` (ISO 8601), and any key of the page's own front matter, as `{{author}}` or `{{page.author}}` (a nested one as `{{source.url}}`). The description, picture and keywords come from the page's front matter, or from its first paragraph and first image. In an address the values are percent-encoded, in a JSON body they are escaped to sit inside a string. A placeholder the page has no value for is empty. Each action leaves a line in the network console (Ctrl/Cmd+J) with the address it used, and the actions folder has a `README.md` that explains every field with examples.

```
---
name: Post to my site
method: POST
url: https://api.example.com/posts
---
{ "link": "{{url}}", "title": "{{title}}", "note": "{{selection}}" }
```

The first time an `api` action runs, Mardo says where it will send the page and asks you to agree; changing the file asks again. A server's answer, or its refusal (with a hint to save credentials for that site), is shown as a message.

## Bonbon mode

Bonbon mode follows the [charter](https://github.com/scripting/myMarkdownBlog/blob/main/docs/charter.md) of the BonBon browser: a web made of markdown, with nothing between the writer's words and the reader. Turn it on in **Tools > Bonbon Mode** (desktop) or **Bonbon mode: markdown only** in the ☰ menu; it is off by default and remembered (`"browsing": {"bonbon": true}` in `settings.json`). The open page loads again in the new mode. When it is on:

- Requests send `Accept: text/markdown, text/x-opml`. A page is `text/markdown`, or `text/plain` (or a generic binary type) at an address ending in `.md` or `.markdown`.
- Nothing is converted or looked for: no `.md` twin, `llms.txt`, feed or `Link` header. A web page, feed, XML, JSON or code shows as its text; an OPML outline is the one exception, shown as its list of links. A click on a link to a web page opens it in your own browser, and the tab stays where it was.
- HTML in the markdown is dropped, and an SVG picture is a link. A picture alone in a paragraph is centered with its alt text as a caption; one at the head of a paragraph floats at the right.
- **Table of contents.** A page with no `urlPrev` or `urlNext` gets its arrows from the site's `/.well-known/toc.opml`, an OPML outline of its pages, newest first: the right arrow is the newer page. A folder can have a table of contents of its own, the nearest one that lists the page is used, and an `include` outline is followed on the same site only. The file is kept for ten minutes and the lookup is time limited.
- **`/.well-known/bonbon.json`** (the nearest folder's) tells Mardo about the site:
  - `urlSearch`: (in either mode) words typed in the address bar also run the site's search (`?q=` and the words are added; a markdown page is expected back). Its results come first, under "From" and the search's host, ahead of your bookmarks and history, with links to each part. The search may be on another host than the site, and that host hears the words, so outside Bonbon mode only a search on the site's own host is used.
  - `mardo.newPages`: the kinds of page a reader may add here (a post, a wiki page): each has a `name`, an optional `template` (the text, or a path on the same site to it) and an optional `under` folder. They only label and fill in the new page; whether adding is allowed is up to the server's `Allow: POST`.
  - `mardo.navigator`: the address of a list of links in the [open markdown bookmark format](https://github.com/hbroek/open-markdown-bookmark-format), on the same site as the bonbon.json (another host is not read). While a page of the site is open, the bookmarks panel gets a **Site** tab with that list: folders open on a click, a link opens in the page (Cmd/Ctrl+click: a new tab). It is read only.
  - `urlMirrorOf`: the HTML site this one is the markdown version of. A click on a link to a page there opens the page's markdown twin (`/2026/11/18.html` is `2026/11/18.md`), when it exists.
  - `cname`: the name the site's owner would like for it. A page read at another address (a repository's) gets a note with a link to the same page under that name; it is never shown as the page's address.
  - `urlUpdateSocket` (live updates) is read but not used yet.

## Build

Requirements: Go 1.25+, Node (for the frontend build), the [Wails CLI](https://wails.io/docs/gettingstarted/installation)
(`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```sh
make dev       # live-reload development window
make test      # go vet + go test
make build     # app for the current OS, in build/bin
make windows   # cross-compile mardo.exe (works from macOS/Linux)
```

Linux needs `libgtk-3-dev` and `libwebkit2gtk-4.1-dev` (a Secret Service such as gnome-keyring is used for
credentials when there is one); build with `make linux`.

The Linux release is a folder with the program, `install.sh`, a launcher entry and the icon. Run `./install.sh` inside it to put them under
`~/.local` (program, application-menu entry and icon; delete those three files to uninstall). Without it the program runs but
Wayland desktops have no launcher to take the taskbar icon from; X11 desktops show the window icon either way. A GitHub Actions workflow builds all three platforms.

## iPhone and iPad

The iPhone app runs the same Go core inside the app and shows the same page in a web view. The page calls the core
through a message bridge (`frontend/src/ios/bridge.js`), the web view loads it from a `mardo://app` scheme served from the
app bundle, and Swift supplies the Keychain, file picker and image requests (`ios/Mardo/`). Needs Xcode and
[XcodeGen](https://github.com/yonaskolb/XcodeGen) (`brew install xcodegen`):

```sh
make ios-framework ios-web ios-app   # the core, the page, then the app for the simulator
open ios/Mardo.xcodeproj             # run it from Xcode
```

Not done yet: a layout for the phone screen (the page is still the desktop one), opening `.md` files and links from
other apps, and a Share extension. A new page is saved in a folder you choose in Files, such as iCloud Drive, so it survives deleting and reinstalling the app; the first save asks for the folder and later saves reuse it (Choose Folder… changes it). Open Page opens a file where it is, so saving writes back to it. Mardo keeps access to those places across restarts. Addresses in the app's own Documents folder show as `~/name.md`.

## Releases

Push a version tag and GitHub Actions builds macOS (arm64), Windows and Linux, then publishes them on the
repository's Releases page:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The macOS build is signed and notarized. The Windows and Linux builds are not signed, so Windows SmartScreen warns about an unknown publisher
(choose More info, then Run anyway). Signing costs money and this is a free project, so you are encouraged to build it yourself from source: see [Build](#build).

### Signing releases (macOS)

Locally, with a "Developer ID Application" certificate in your keychain:

```sh
xcrun notarytool store-credentials mardo --apple-id <id> --team-id <team>   # once
make notarize
```

For the release workflow, add these repository secrets (Settings > Secrets and variables > Actions):

| Secret | Value |
| --- | --- |
| `MACOS_CERT_P12` | the Developer ID Application certificate exported as `.p12`, base64-encoded (`base64 -i cert.p12 \| pbcopy`) |
| `MACOS_CERT_PASSWORD` | the password you set when exporting the `.p12` |
| `APPLE_ID` | your Apple ID email |
| `APPLE_APP_PASSWORD` | an app-specific password from appleid.apple.com |
| `APPLE_TEAM_ID` | your 10-character team ID |

## Roadmap

**Editing.** Remote pages can be edited when the server allows `PUT` (see **Source** above). Still to do: local files (the source view as
an editor with a live preview, saving writes the file), `PATCH`, and other write protocols (WebDAV, a Git host's API), one at a time.

**Social media.** Not defined yet. Ideas to choose from: share a page, a selection or an AI summary as a post (copy as formatted text, or
post to Mastodon or Bluesky with an app password kept in the keychain), and save links from a feed or a timeline as bookmarks.

**AI features**, all through the same provider (see **AI assistant** above), in this order:

1. **Native Claude backend.** The Messages API for Claude-only features such as prompt caching, behind the same provider interface.

## Layout

```
main.go, app.go, menu.go  the desktop shell: Wails bootstrap, native menus and file dialogs
ios/                   the iPhone app (SwiftUI + WKWebView around the core; see below)
frontend/src/ios       the page's bridge to the core on iPhone (`make ios-web` builds frontend/dist-ios)
mobile/                the core packed for an iPhone app (`make ios-framework`): one `Call(method, json)` entry point
core/                  the methods the UI calls (tabs, bookmarks, AI, saving); a Host interface stands in for the window
internal/fetch         HTTP/file loading, content negotiation, size and redirect limits
internal/chats         saved page conversations
internal/ai            OpenAI-compatible chat client; summary and bookmark-suggestion prompts
internal/render        markdown -> sanitized HTML, feeds, link extraction
internal/browser       ties fetch + render + history together; Bonbon mode's table of contents (toc.go), bonbon.json (siteconfig.go) and site search (sitesearch.go)
internal/nav           back/forward stack
internal/history       visit log and the generated history page
internal/bookmarks     bookmark model, Store interface, backends (sqlite/, linkagogo/, memory), conformance tests
internal/settings      settings.json (bookmark backend, AI, browsing options such as Bonbon mode)
internal/auth          per-site credentials in the keychain
internal/cookies       encrypted persistent cookie jar
internal/localfile     serves local images to pages opened from disk
tools/lggcheck         read-only probe of the LinkaGoGo API with your key (prints shapes, not data)
frontend/              vanilla HTML/CSS/JS (no framework); `userstyle.js` limits a page style to the page
android/               the Android app (a Kotlin WebView around the core; see android/README.md)
core/styles            the five built-in page styles, copied to the stylesheets folder
core/actions           the example Send to actions, copied to the actions folder the first time
```

## License

[MIT](LICENSE). The open source libraries Mardo includes, and their licenses, are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
