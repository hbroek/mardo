// The Site view of the side panel: a list of bookmarks the site offers (bonbon.json, mardo.navigator), in the open
// markdown bookmark format. Read only: folders open on a click, a bookmark opens in the page.
import {Navigator} from '../wailsjs/go/main/App';
import {svgIcon} from './icons.js';
import {friendly} from './address.js';

const tree = document.getElementById('navigator-tree');

let onOpenUrl = () => {};
let loaded = '';         // the address whose list is shown
let loading = 0;         // counts requests, so a late answer for an older address is dropped
const open = new Set();  // paths of expanded folders ("A/B")

const el = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children);
    return node;
};

export function initNavigator(openUrl) { onOpenUrl = openUrl; }

function rows(items, depth, path) {
    const out = [];
    for (const item of items) {
        if (item.url) {
            const go = (e) => onOpenUrl(item.url, Boolean(e?.metaKey || e?.ctrlKey));
            const row = el('div', {className: 'tree-row', role: 'treeitem'},
                el('button', {type: 'button', className: 'tree-label plain', title: item.description ? `${friendly(item.url)}\n${item.description}` : friendly(item.url), textContent: item.name, onclick: go}));
            row.style.paddingLeft = `${8 + (depth + 1) * 16}px`;
            row.addEventListener('contextmenu', (e) => { e.preventDefault(); onOpenUrl(item.url, true); });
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
        out.push(row);
        if (isOpen) out.push(...rows(item.items ?? [], depth + 1, key));
    }
    return out;
}

let items = [];
function draw() {
    tree.replaceChildren(...(items.length ? rows(items, 0, '') : [el('p', {className: 'tree-note', textContent: 'This list is empty.'})]));
}

/** Shows the list at `url`. The same address again does not ask again unless `force` is set. */
export async function showNavigator(url, force = false) {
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
