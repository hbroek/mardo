// The Site view of the side panel: a list of bookmarks the site offers (bonbon.json, mardo.navigator), in the open
// markdown bookmark format. Read only: folders open on a click, a bookmark opens in the page.
import {Navigator, DeleteSitePages} from '../wailsjs/go/main/App';
import {popupMenu} from './contextmenu.js';
import {askName, confirmAction} from './askname.js';
import {svgIcon} from './icons.js';
import {friendly} from './address.js';

const tree = document.getElementById('navigator-tree');

let onOpenUrl = () => {};
let host = {kinds: () => [], add: () => {}}; // what the page in front lets be added: kinds() are {name}, add(i) starts one
let wanted = '';         // the address of the list that is asked for
let loaded = '';         // the address whose list is shown
let loading = 0;         // counts requests, so a late answer for an older address is dropped
const open = new Set();  // paths of expanded folders ("A/B")

const el = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children);
    return node;
};

export function initNavigator(openUrl, pageHost) {
    onOpenUrl = openUrl;
    if (pageHost) host = pageHost;
    document.getElementById('site-refresh').addEventListener('click', () => showNavigator(wanted, true));
    document.getElementById('site-folder-new').addEventListener('click', () => newFolder([]));
    tree.addEventListener('contextmenu', (e) => { // right click between the rows
        if (e.target.closest('.tree-row')) return;
        e.preventDefault();
        menu(e, []);
    });
}

/** The right-click menu: `names` is the folder it applies to, from the top; none is the top of the list. */
function menu(e, names, first = [], last = []) {
    const entries = [...first];
    entries.push(['New Folder\u2026', () => newFolder(names)]);
    for (const [i, k] of host.kinds().entries()) entries.push([`New ${k.name} Here\u2026`, () => host.add(i)]);
    if (entries.length) entries.push(null);
    if (last.length) entries.push(...last, null);
    entries.push(['Reload', () => showNavigator(wanted, true)]);
    popupMenu(e.clientX, e.clientY, entries);
}

const urlsIn = (list) => list.flatMap((i) => (i.url ? [i.url] : urlsIn(i.items ?? [])));

/** The addresses a delete would reach, as paths on the site, so the reader sees what the list really names (the first few). */
function addressesOf(urls) {
    const path = (u) => { try { const x = new URL(u); return decodeURIComponent(x.pathname) + x.search; } catch { return u; } };
    const shown = urls.slice(0, 8).map((u) => `\u2022 ${path(u)}`);
    if (urls.length > shown.length) shown.push(`\u2026 and ${urls.length - shown.length} more`);
    return shown.join('\n');
}

/** Asks, then deletes the pages `urls` from the site's server. `what` names them in the question. */
async function deletePages(urls, what) {
    if (!urls.length) return;
    const host = new URL(wanted).host;
    const ok = await confirmAction({
        title: urls.length === 1 ? 'Delete this page?' : `Delete ${urls.length} pages?`,
        text: `${what} will be deleted from ${host}. This cannot be undone.\n\n${addressesOf(urls)}`,
        run: async () => {
            try { await DeleteSitePages(wanted, urls); } catch (e) { await showNavigator(wanted, true); throw e; } // what went before is gone from the list
        },
    });
    if (ok) await showNavigator(wanted, true);
}

/** The folder at `names` in the list ({items}; the top of the list for none). */
function folderAt(names) {
    let list = items;
    for (const n of names) list = list.find((i) => !i.url && i.name === n)?.items ?? [];
    return list;
}

/** Where a new folder under `names` goes: the folder its own links share, else the site's folder (the one that has the
 * .well-known folder with the list), with the folders of the list's path added. */
function folderAddress(names) {
    const links = folderAt(names).filter((i) => i.url).map((i) => i.url.replace(/[^/]*$/, ''));
    if (links.length && links.every((l) => l === links[0])) return links[0];
    const base = new URL(wanted);
    const site = base.pathname.includes('/.well-known/') ? base.pathname.split('/.well-known/')[0] + '/' : base.pathname.replace(/[^/]*$/, '');
    return `${base.origin}${site}${names.map((n) => `${encodeURIComponent(n.trim().replace(/\s+/g, '-'))}/`).join('')}`;
}

/** Asks for a folder's name and opens its address, which the server shows as a place to add a page: it is made when
 * the first page in it is saved. */
async function newFolder(names) {
    if (!wanted) return;
    const name = await askName({title: 'New folder', label: 'Name', ok: 'Open'});
    if (name === null) return;
    onOpenUrl(folderAddress(names) + encodeURIComponent(name.replace(/\s+/g, '-')) + '/', false);
}

function rows(items, depth, path, names = []) {
    const out = [];
    for (const item of items) {
        if (item.url) {
            const go = (e) => onOpenUrl(item.url, Boolean(e?.metaKey || e?.ctrlKey));
            const row = el('div', {className: 'tree-row', role: 'treeitem'},
                el('button', {type: 'button', className: 'tree-label plain', title: item.description ? `${friendly(item.url)}\n${item.description}` : friendly(item.url), textContent: item.name, onclick: go}));
            row.style.paddingLeft = `${8 + (depth + 1) * 16}px`;
            row.addEventListener('contextmenu', (e) => { e.preventDefault(); menu(e, names, [['Open in New Tab', () => onOpenUrl(item.url, true)], null], [['Delete Page\u2026', () => deletePages([item.url], `\u201c${item.name}\u201d`)]]); });
            out.push(row);
            continue;
        }
        const key = `${path}/${item.name}`;
        const isOpen = open.has(key);
        const toggle = () => { isOpen ? open.delete(key) : open.add(key); draw(); };
        const row = el('div', {className: 'tree-row folder', role: 'treeitem'},
            el('button', {type: 'button', className: 'tree-label', title: item.name, onclick: toggle},
                el('span', {className: 'caret', textContent: isOpen ? '▾' : '▸'}),
                el('span', {className: 'folder-name'}, svgIcon('folder'), item.name)));
        row.setAttribute('aria-expanded', String(isOpen));
        row.style.paddingLeft = `${8 + depth * 16}px`;
        row.addEventListener('contextmenu', (e) => { e.preventDefault(); menu(e, [...names, item.name], [], [['Delete Folder\u2026', () => deletePages(urlsIn(item.items ?? []), `The folder \u201c${item.name}\u201d, with ${urlsIn(item.items ?? []).length} page${urlsIn(item.items ?? []).length === 1 ? '' : 's'},`)]]); });
        out.push(row);
        if (isOpen) out.push(...rows(item.items ?? [], depth + 1, key, [...names, item.name]));
    }
    return out;
}

let items = [];
function draw() {
    tree.replaceChildren(...(items.length ? rows(items, 0, '') : [el('p', {className: 'tree-note', textContent: 'This list is empty.'})]));
}

/** Shows the list at `url`. The same address again does not ask again unless `force` is set. */
export async function showNavigator(url, force = false) {
    wanted = url || '';
    if (!url) { loaded = ''; items = []; tree.replaceChildren(); return; }
    if (url === loaded && !force) return;
    const mine = ++loading;
    tree.replaceChildren(el('p', {className: 'tree-note', textContent: 'Loading…'}));
    try {
        const got = await Navigator(url);
        if (mine !== loading) return;
        loaded = url;
        items = got ?? [];
        if (!open.size) for (const top of items) if (!top.url) open.add(`/${top.name}`); // the first level starts open
        draw();
    } catch (e) {
        if (mine !== loading) return;
        loaded = '';
        tree.replaceChildren(el('p', {className: 'error-text tree-note', textContent: String(e).replace(/^Error: /, '')}));
    }
}
