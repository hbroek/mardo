// The visual editor (a spike): the same markdown text, shown the way it will read. Headings are big, bold is bold,
// links look like links, and the marks (#, **, [](), backticks) hide except on the line the cursor is on.
// The text is never rewritten: this is a view over the source, so what you do not touch stays byte for byte.
// The textarea stays in the page as the single place the text lives; this editor copies each change into it
// and fires its `input` event, so undo, saving, the diff and the unsaved-changes check work as they did.
import {EditorState, EditorSelection, StateField, Compartment} from '@codemirror/state';
import {paragraphAt, sentenceAt, selectionLadder} from './writing.js';
import {popupMenu} from './contextmenu.js';
import {isPictureName, pictureMarkdown, pastedName, readBase64} from './pictures.js';
import {EditorView, Decoration, ViewPlugin, WidgetType, keymap, drawSelection} from '@codemirror/view';
import {markdown, markdownLanguage} from '@codemirror/lang-markdown';
import {syntaxTree} from '@codemirror/language';
import {defaultKeymap, indentWithTab} from '@codemirror/commands';

const pref = () => { try { return localStorage.getItem('edit.visual') === '1'; } catch { return false; } };
const setPref = (on) => { try { localStorage.setItem('edit.visual', on ? '1' : '0'); } catch { /* not remembered */ } };

const HIDE = Decoration.replace({});
const MARKS = new Set(['HeaderMark', 'EmphasisMark', 'CodeMark', 'LinkMark', 'QuoteMark', 'StrikethroughMark']);
const MARKS_KEEP = new Set(['ListMark', 'TaskMarker']); // bullets and numbers stay: they are the list

/** A bullet where a list item starts with -, * or +. It shows on the cursor's line too: the bullet is the list. */
class Bullet extends WidgetType {
    eq() { return true; }
    toDOM() { return Object.assign(document.createElement('span'), {className: 'cm-bullet', textContent: '\u2022'}); }
}
/** The box of a task item, [ ] or [x]; a click ticks it by changing the text. */
class Check extends WidgetType {
    constructor(checked) { super(); this.checked = checked; }
    eq(o) { return o.checked === this.checked; }
    toDOM(view) {
        const box = Object.assign(document.createElement('input'), {type: 'checkbox', checked: this.checked, className: 'cm-check'});
        box.addEventListener('mousedown', (e) => e.preventDefault());
        box.addEventListener('click', (e) => {
            e.preventDefault();
            const at = view.posAtDOM(box); // the "[" of [ ]
            const now = view.state.doc.sliceString(at + 1, at + 2);
            view.dispatch({changes: {from: at + 1, to: at + 2, insert: now === ' ' ? 'x' : ' '}, userEvent: 'input'});
        });
        return box;
    }
}
/** A horizontal rule, drawn as a line where --- is; the three dashes show on the cursor's line. */
class Rule extends WidgetType {
    eq() { return true; }
    toDOM() { return Object.assign(document.createElement('span'), {className: 'cm-hr'}); }
}
const RULE = Decoration.replace({widget: new Rule()});

// Images: the picture itself where ![alt](address) is, away from the cursor's line. Its address is turned into one the
// page can load (relative to the page, through the proxy for plain http) by the app's own renderer.
let resolveImage = null; // set by visualEditor(): (markdown) => Promise<html>, the preview renderer
const sources = new Map(); // address -> Promise of the loadable address, or '' (cleared with each editor: the page decides what a relative address means)
function loadable(address) {
    if (!sources.has(address)) {
        const markdownAddress = /[\s()]/.test(address) ? `<${address}>` : address;
        sources.set(address, !resolveImage ? Promise.resolve(address) : Promise.resolve(resolveImage(`![x](${markdownAddress})`))
            .then((html) => new DOMParser().parseFromString(html, 'text/html').querySelector('img')?.getAttribute('src') ?? '')
            .catch(() => ''));
    }
    return sources.get(address);
}
class Picture extends WidgetType {
    constructor(address, alt) { super(); this.address = address; this.alt = alt; }
    eq(o) { return o.address === this.address && o.alt === this.alt; }
    toDOM(view) {
        const box = Object.assign(document.createElement('span'), {className: 'cm-image'});
        const missing = () => { box.className = 'cm-image cm-image-missing'; box.textContent = this.alt ? `\u{1F5BC} ${this.alt}` : '\u{1F5BC} image'; view.requestMeasure(); };
        loadable(this.address).then((src) => {
            if (!src) return missing();
            const img = Object.assign(document.createElement('img'), {alt: this.alt, title: this.alt});
            img.addEventListener('load', () => view.requestMeasure());
            img.addEventListener('error', missing);
            img.src = src;
            box.append(img);
        });
        return box;
    }
    ignoreEvent() { return false; }
}
const BULLET = Decoration.replace({widget: new Bullet()});
const CHECKED = Decoration.replace({widget: new Check(true)});
const UNCHECKED = Decoration.replace({widget: new Check(false)});
const line = (cls) => Decoration.line({attributes: {class: cls}});
const mark = (cls) => Decoration.mark({class: cls});
const BLOCK = {
    ATXHeading1: line('cm-h1'), ATXHeading2: line('cm-h2'), ATXHeading3: line('cm-h3'),
    ATXHeading4: line('cm-h4'), ATXHeading5: line('cm-h5'), ATXHeading6: line('cm-h6'),
    Blockquote: line('cm-quote'), FencedCode: line('cm-fence'), Table: line('cm-tablerow'),
};
const INLINE = {
    StrongEmphasis: mark('cm-strong'), Emphasis: mark('cm-em'), InlineCode: mark('cm-code'),
    Strikethrough: mark('cm-strike'), Link: mark('cm-link'),
};

/** Decorations for what is on screen: styles everywhere, hidden marks on every line the cursor is not on. */
// True once the reader has clicked, moved or typed: before that the cursor's line is not special (the marks stay hidden).
/** Where the front matter at the top ends (the end of its closing ---), or -1 when the text has none. */
function frontMatterEnd(doc) {
    if (doc.line(1).text.trim() !== '---') return -1;
    for (let n = 2; n <= Math.min(doc.lines, 300); n++) if (/^(---|\.\.\.)\s*$/.test(doc.line(n).text)) return doc.line(n).to;
    return -1;
}
const FRONT = Decoration.line({attributes: {class: 'cm-front'}});

// Macros: {{page.title}} shows the page's own front matter value, as the page will, away from the cursor's line.
// The keys are read the way the renderer reads them (lower case, nested ones as source.url).
const MACRO = /\{\{\s*page\.([A-Za-z0-9_.-]+)\s*\}\}/g;
class Macro extends WidgetType {
    constructor(value, source) { super(); this.value = value; this.source = source; }
    eq(o) { return o.value === this.value && o.source === this.source; }
    toDOM() { return Object.assign(document.createElement('span'), {className: 'cm-macro', textContent: this.value, title: this.source}); }
}
function frontValues(doc, end) {
    const meta = {};
    const parents = [];
    for (let n = 2; n <= doc.lineAt(end).number - 1; n++) {
        const line = doc.line(n).text;
        if (!/^[ \t]*[A-Za-z0-9_][A-Za-z0-9_-]*:(\s|$)/.test(line)) continue;
        const indent = line.length - line.trimStart().length;
        while (parents.length && parents[parents.length - 1].indent >= indent) parents.pop();
        const at = line.indexOf(':');
        let name = line.slice(0, at).trim().toLowerCase();
        if (parents.length) name = `${parents[parents.length - 1].key}.${name}`;
        let v = line.slice(at + 1).trim();
        if (v.length >= 2 && (v[0] === '"' || v[0] === "'") && v[v.length - 1] === v[0]) v = v.slice(1, -1);
        meta[name] = v;
        if (v === '') parents.push({indent, key: name});
    }
    return meta;
}

const touched = StateField.define({
    create: () => false,
    update: (v, tr) => v || tr.isUserEvent('select') || tr.isUserEvent('input') || tr.isUserEvent('delete') || tr.isUserEvent('move'),
});
function decorate(view) {
    const {state} = view;
    const active = new Set();
    for (const r of state.field(touched) ? state.selection.ranges : []) {
        for (let n = state.doc.lineAt(r.from).number; n <= state.doc.lineAt(r.to).number; n++) active.add(n);
    }
    const items = []; // {from, to, deco}
    const frontEnd = frontMatterEnd(state.doc); // plain text: its --- lines are not rules and its keys are not headings
    if (frontEnd >= 0) for (let n = 1; n <= state.doc.lineAt(frontEnd).number; n++) items.push({from: state.doc.line(n).from, to: state.doc.line(n).from, deco: FRONT, block: true});
    for (const {from, to} of view.visibleRanges) {
        syntaxTree(state).iterate({
            from, to,
            enter(node) {
                const name = node.name;
                if (frontEnd >= 0 && node.from <= frontEnd && name !== 'Document') return false; // front matter: left as text
                if (BLOCK[name]) {
                    for (let p = node.from; p <= node.to;) {
                        const l = state.doc.lineAt(p);
                        items.push({from: l.from, to: l.from, deco: BLOCK[name], block: true});
                        p = l.to + 1;
                    }
                } else if (name === 'Image') {
                    const m = /^!\[([^\]]*)\]\(\s*(?:<([^>]+)>|([^\s)]+))(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)$/.exec(state.doc.sliceString(node.from, node.to));
                    if (m && !active.has(state.doc.lineAt(node.from).number)) {
                        items.push({from: node.from, to: node.to, deco: Decoration.replace({widget: new Picture(m[2] ?? m[3], m[1])})});
                        return false; // its marks and address are inside the picture: nothing else to hide there
                    }
                } else if (name === 'HorizontalRule') {
                    if (!active.has(state.doc.lineAt(node.from).number)) items.push({from: node.from, to: node.to, deco: RULE});
                } else if (name === 'ListMark') {
                    const mark = state.doc.sliceString(node.from, node.to);
                    if (/^[-*+]$/.test(mark)) {
                        const task = /^ \[[ xX]\]/.test(state.doc.sliceString(node.to, node.to + 4));
                        const here = active.has(state.doc.lineAt(node.from).number);
                        if (!task) items.push({from: node.from, to: node.to, deco: BULLET});
                        else if (!here) items.push({from: node.from, to: node.to, deco: HIDE}); // a task item has its box instead of a bullet; on the cursor's line its - [ ] shows as text
                    }
                } else if (name === 'TaskMarker') {
                    if (!active.has(state.doc.lineAt(node.from).number)) items.push({from: node.from, to: node.to, deco: /\[[xX]\]/.test(state.doc.sliceString(node.from, node.to)) ? CHECKED : UNCHECKED});
                } else if (INLINE[name] && node.to > node.from) {
                    items.push({from: node.from, to: node.to, deco: INLINE[name]});
                } else if (MARKS.has(name) && !MARKS_KEEP.has(name) && node.to > node.from) {
                    // the space after a heading's # or a quote's > goes with it, or the text would start one space in
                    const gap = (name === 'HeaderMark' || name === 'QuoteMark') && state.doc.sliceString(node.to, node.to + 1) === ' ' ? 1 : 0;
                    if (!active.has(state.doc.lineAt(node.from).number)) items.push({from: node.from, to: node.to + gap, deco: HIDE});
                } else if ((name === 'URL' || name === 'LinkTitle') && node.matchContext?.(['Link']) || (name === 'URL' || name === 'LinkTitle') && node.matchContext?.(['Image'])) {
                    // the address of [text](address) and ![alt](address): hidden away from the cursor's line
                    if (node.to > node.from && !active.has(state.doc.lineAt(node.from).number)) items.push({from: node.from, to: node.to, deco: HIDE});
                }
            },
        });
    }
    if (frontEnd >= 0) {
        const meta = frontValues(state.doc, frontEnd);
        for (const {from, to} of view.visibleRanges) {
            for (let p = from; p <= to;) {
                const l = state.doc.lineAt(p);
                p = l.to + 1;
                if (l.from <= frontEnd || active.has(l.number) || !l.text.includes('{{')) continue;
                for (const m of l.text.matchAll(MACRO)) {
                    const value = meta[m[1].toLowerCase()];
                    if (value) items.push({from: l.from + m.index, to: l.from + m.index + m[0].length, deco: Decoration.replace({widget: new Macro(value, m[0])})});
                }
            }
        }
    }
    const range = (it) => (it.block ? it.deco.range(it.from) : it.deco.range(it.from, it.to));
    const hidden = items.filter((it) => it.deco.spec.widget || it.deco === HIDE); // what is replaced: the cursor steps over these, never into them
    return {all: Decoration.set(items.map(range), true), hidden: Decoration.set(hidden.map(range), true)}; // true: sorted for us
}


// Marks that hide (the #s of a heading, a quote's >, a list's bullet) leave nothing to click on, so a click on such a
// line puts the cursor before them. Arriving at a line from another line (by click, or Up and Down) lands after them
// instead, on the text.
const MARKER_AT_START = /^(#{1,6} |\s*> |\s*[-*+] (\[[ xX]\] )?)/;
const afterMarks = EditorState.transactionFilter.of((tr) => {
    if (!tr.selection || !tr.isUserEvent('select') || tr.docChanged) return tr; // a click or a key
    const sel = tr.selection.main;
    if (!sel.empty) return tr;
    const line = tr.state.doc.lineAt(sel.head);
    if (tr.startState.field(touched) && tr.startState.doc.lineAt(tr.startState.selection.main.head).number === line.number) return tr; // already on this line, marks showing: leave it
    const m = MARKER_AT_START.exec(line.text);
    if (!m || sel.head >= line.from + m[0].length) return tr;
    // keep the column the reader is moving along, or the next Up or Down would carry on from the marker's width
    return [tr, {selection: EditorSelection.create([EditorSelection.cursor(line.from + m[0].length, sel.assoc, undefined, sel.goalColumn)])}];
});

// Tables: a real table where the text is a table, away from the cursor. Several lines replaced at once is a block
// decoration, which has to come from the editor state (not from the plugin above). The cell text is rendered by the
// app's renderer, so bold, links and pictures in cells are right. With the cursor in the table its text shows.
const tableHtml = new Map(); // markdown of a table -> Promise of its html
function renderTable(markdown) {
    if (!tableHtml.has(markdown)) tableHtml.set(markdown, Promise.resolve(resolveImage(markdown)).catch(() => ''));
    return tableHtml.get(markdown);
}
class TableWidget extends WidgetType {
    constructor(markdown) { super(); this.markdown = markdown; }
    eq(o) { return o.markdown === this.markdown; }
    toDOM(view) {
        const box = Object.assign(document.createElement('div'), {className: 'cm-table markdown'});
        box.textContent = this.markdown; // until the table is drawn: its text, so nothing blinks away
        box.classList.add('cm-table-pending');
        renderTable(this.markdown).then((html) => {
            if (!html) return;
            box.classList.remove('cm-table-pending');
            box.innerHTML = html;
            view.requestMeasure();
        });
        box.addEventListener('click', (e) => { if (e.target.closest?.('a')) e.preventDefault(); }); // a link in a cell is not followed from the editor
        return box;
    }
    ignoreEvent() { return false; }
}
const TABLE_GAP = Decoration.line({class: 'cm-table-gap'});
function tableDecorations(state) {
    if (!resolveImage) return Decoration.none;
    const frontEnd = frontMatterEnd(state.doc);
    const places = state.field(touched) ? state.selection.ranges : [];
    const ranges = [];
    syntaxTree(state).iterate({
        enter(node) {
            if (node.name !== 'Table') return undefined;
            if (!(frontEnd >= 0 && node.from <= frontEnd) && !places.some((r) => r.from <= node.to && r.to >= node.from && !(r.from < node.from && r.to > node.to))) { // a selection that runs across the whole table leaves it drawn
                ranges.push(Decoration.replace({widget: new TableWidget(state.doc.sliceString(node.from, node.to)), block: true}).range(node.from, node.to));
                for (const n of [state.doc.lineAt(node.from).number - 1, state.doc.lineAt(node.to).number + 1]) { // the blank line each side is kept short, so the gap reads as one blank line, as in the preview
                    if (n < 1 || n > state.doc.lines) continue;
                    const gap = state.doc.line(n);
                    if (/^\s*$/.test(gap.text)) ranges.push(TABLE_GAP.range(gap.from));
                }
            }
            return false;
        },
    });
    return Decoration.set(ranges, true);
}
const tables = StateField.define({
    create: (state) => tableDecorations(state),
    update: (value, tr) => (tr.docChanged || tr.selection || tr.startState.field(touched) !== tr.state.field(touched) ? tableDecorations(tr.state) : value),
    provide: (f) => EditorView.decorations.from(f), // not atomic: Up and Down can enter a table, which then shows its text
});

/** Up or Down from the line next to a drawn table goes into it (the editor would step over a drawn block), so its text shows. The column the cursor was at is kept through these steps, as it is through the editor's own. */
let wantColumn = null; // {col, line}: the column to keep, and the line the last Up or Down is taken to have gone to
const intoTable = (dir) => (view) => {
    const {state} = view;
    const sel = state.selection.main;
    if (!sel.empty) return false;
    const here = state.doc.lineAt(sel.head);
    const n = here.number + dir;
    if (n < 1 || n > state.doc.lines) return false;
    const next = state.doc.line(n);
    let hit = null;
    state.field(tables).between(next.from, next.to, (from, to, value) => { if (value.spec.block && from <= next.from && to >= next.to) hit = {from, to}; });
    let target = null;
    const own = sel.head - here.from;
    const col = wantColumn && wantColumn.line === here.number ? wantColumn.col : own; // a run of Up and Down keeps the column it began at, also over the editor's own steps and when the cursor was put after a hidden mark (# )
    wantColumn = {col, line: n, armed: true}; // armed: the move this key makes is the next change, which keeps the column
    if (hit) {
        target = state.doc.lineAt(dir > 0 ? hit.from : hit.to);
    } else { // the short blank line beside a table: the editor's own step would pass over it (onto it, or off it), so it is stepped by line
        let gap = false;
        state.field(tables).between(Math.min(here.from, next.from), Math.max(here.from, next.from), (from, to, value) => { if (value.spec.class === 'cm-table-gap' && (from === here.from || from === next.from)) gap = true; });
        if (!gap) { // the editor steps; when that goes over a short line, the column is put back by the next step
            return false;
        }
        target = next;
    }
    view.dispatch({selection: {anchor: Math.min(target.from + col, target.to)}, userEvent: 'select', scrollIntoView: true});
    return true;
};

const liveMarkdown = ViewPlugin.fromClass(class {
    constructor(view) { this.set(decorate(view)); }
    set(d) { this.decorations = d.all; this.hidden = d.hidden; }
    update(u) {
        if (u.docChanged || u.viewportChanged || u.selectionSet || u.startState.field(touched) !== u.state.field(touched)) this.set(decorate(u.view));
    }
}, {decorations: (v) => v.decorations});
const steppedOver = EditorView.atomicRanges.of((view) => view.plugin(liveMarkdown)?.hidden ?? Decoration.none);


// Formatting commands, for the buttons and keys. Each takes the view and returns true.
const done = (view, spec) => { view.dispatch(view.state.update(spec, {userEvent: 'input', scrollIntoView: true})); view.focus(); return true; };

/** Puts `before`/`after` around the selection (or a hint word), or takes them off when they are already there. */
const wrap = (before, after = before, hint = 'text', {alone = ''} = {}) => (view) => done(view, view.state.changeByRange((r) => {
    const doc = view.state.doc;
    const text = doc.sliceString(r.from, r.to);
    const outerBefore = r.from >= before.length ? doc.sliceString(r.from - before.length, r.from) : '';
    const outerAfter = doc.sliceString(r.to, r.to + after.length);
    const charBefore = r.from > before.length ? doc.sliceString(r.from - before.length - 1, r.from - before.length) : '';
    if (outerBefore === before && outerAfter === after && !(alone && charBefore === alone)) { // the marks are just outside the selection: take them off
        return {changes: [{from: r.from - before.length, to: r.from}, {from: r.to, to: r.to + after.length}], range: EditorSelection.range(r.from - before.length, r.to - before.length)};
    }
    if (text.length >= before.length + after.length && text.startsWith(before) && text.endsWith(after) && !(alone && text[before.length] === alone)) { // inside the selection
        return {changes: {from: r.from, to: r.to, insert: text.slice(before.length, text.length - after.length)}, range: EditorSelection.range(r.from, r.to - before.length - after.length)};
    }
    const inner = text || hint;
    return {changes: {from: r.from, to: r.to, insert: before + inner + after}, range: EditorSelection.range(r.from + before.length, r.from + before.length + inner.length)};
}));

/** [text](https://): the text is the selection, and the address is left selected to be typed over. */
const link = (view) => done(view, view.state.changeByRange((r) => {
    const text = view.state.doc.sliceString(r.from, r.to);
    if (/^https?:\/\/\S+$/.test(text)) { // a pasted address: it becomes the link's address
        return {changes: {from: r.from, to: r.to, insert: `[link](${text})`}, range: EditorSelection.range(r.from + 1, r.from + 5)};
    }
    const label = text || 'text';
    const start = r.from + label.length + 3;
    return {changes: {from: r.from, to: r.to, insert: `[${label}](https://)`}, range: EditorSelection.range(start, start + 8)};
}));

/**
 * Puts a block (a rule, a table) on lines of its own, with a blank line each side: text right above --- would make it
 * a heading, and a table wants to start a paragraph. `select` is [from, to] inside the text to leave selected.
 */
const insertBlock = (view, text, select = null) => {
    const line = view.state.doc.lineAt(view.state.selection.main.head);
    const empty = line.text.trim() === '';
    const above = line.number > 1 && view.state.doc.line(line.number - 1).text.trim() !== '';
    const lead = empty ? (above ? '\n' : '') : '\n\n';
    const from = empty ? line.from : line.to;
    const insert = `${lead}${text}\n\n`;
    const start = from + lead.length;
    return done(view, {changes: {from, to: line.to, insert}, selection: select ? EditorSelection.range(start + select[0], start + select[1]) : {anchor: from + insert.length}});
};
const rule = (view) => insertBlock(view, '---');

/** The markdown of an empty table: a header row of Column 1…, the divider and `rows` rows to fill in. */
export function tableText(columns, rows) {
    const cells = (f) => `| ${Array.from({length: columns}, (_, i) => f(i)).join(' | ')} |`;
    return [cells((i) => `Column ${i + 1}`), cells(() => '---'), ...Array.from({length: rows}, () => cells(() => ' '))].join('\n');
}
/** The table button's insert: the first header is left selected, to be typed over. */
const table = (columns, rows) => (view) => insertBlock(view, tableText(columns, rows), [2, 10]);

/** ![alt](https://): the selection is the alt text, and the address is left selected to be typed over. */
const image = (view) => done(view, view.state.changeByRange((r) => {
    const text = view.state.doc.sliceString(r.from, r.to);
    if (/^https?:\/\/\S+$/.test(text)) return {changes: {from: r.from, to: r.to, insert: `![image](${text})`}, range: EditorSelection.range(r.from + 2, r.from + 7)};
    const alt = text || 'image';
    const start = r.from + alt.length + 4;
    return {changes: {from: r.from, to: r.to, insert: `![${alt}](https://)`}, range: EditorSelection.range(start, start + 8)};
}));

const ANY_MARKER = /^(#{1,6} |[-*+] (\[[ xX]\] )?|\d+\. |> )/;
const KINDS = {
    h1: [/^# /, '# '], h2: [/^## /, '## '], h3: [/^### /, '### '],
    bullet: [/^[-*+] (?!\[[ xX]\] )/, '- '], number: [/^\d+\. /, '1. '], task: [/^[-*+] \[[ xX]\] /, '- [ ] '], quote: [/^> /, '> '],
    normal: [null, ''],
};
/** Gives each selected line the marker (heading, list, quote), or takes it off when every line already has it. */
const lineKind = (kind) => (view) => {
    const {state} = view;
    const [re, prefix] = KINDS[kind];
    const numbers = new Set();
    for (const r of state.selection.ranges) {
        for (let n = state.doc.lineAt(r.from).number; n <= state.doc.lineAt(r.to).number; n++) numbers.add(n);
    }
    const lines = [...numbers].map((n) => state.doc.line(n));
    const all = re && lines.every((l) => re.test(l.text));
    const changes = lines.map((l) => {
        const old = ANY_MARKER.exec(l.text)?.[0] ?? '';
        return {from: l.from, to: l.from + old.length, insert: all ? '' : prefix};
    }).filter((c) => c.to > c.from || c.insert);
    const set = state.changes(changes);
    return done(view, {changes: set, selection: state.selection.map(set, 1)}); // 1: a cursor at the start of the line ends up after the new marker
};

/** Is the cursor (or the start of the selection) inside one of these syntax nodes? */
const inside = (names) => (state) => {
    const r = state.selection.main;
    const tree = syntaxTree(state);
    for (let n = tree.resolveInner(r.empty ? r.head : r.from, r.empty ? -1 : 1); n; n = n.parent) if (names.includes(n.name)) return true;
    return false;
};
/** Does the cursor's line start with this? */
const lineIs = (re) => (state) => re.test(state.doc.lineAt(state.selection.main.head).text);
const plainLine = (state) => !ANY_MARKER.test(state.doc.lineAt(state.selection.main.head).text);

const BUTTONS = [
    ['B', 'Bold (Cmd/Ctrl+B)', wrap('**', '**', 'bold', {alone: '*'}), inside(['StrongEmphasis'])],
    ['I', 'Italic (Cmd/Ctrl+I)', wrap('*', '*', 'italic', {alone: '*'}), inside(['Emphasis'])],
    ['S', 'Strikethrough', wrap('~~', '~~', 'gone'), inside(['Strikethrough'])],
    ['</>', 'Code', wrap('`', '`', 'code'), inside(['InlineCode'])],
    ['Link', 'Link (Cmd/Ctrl+K)', link, inside(['Link'])],
    ['Image', 'Image: ![alt](address)', image, inside(['Image'])],
    ['|'],
    ['Text', 'Normal text', lineKind('normal'), plainLine],
    ['H1', 'Heading 1', lineKind('h1'), lineIs(KINDS.h1[0])], ['H2', 'Heading 2', lineKind('h2'), lineIs(KINDS.h2[0])], ['H3', 'Heading 3', lineKind('h3'), lineIs(KINDS.h3[0])],
    ['|'],
    ['• List', 'Bullet list', lineKind('bullet'), lineIs(KINDS.bullet[0])], ['1. List', 'Numbered list', lineKind('number'), lineIs(KINDS.number[0])],
    ['☐ Tasks', 'Task list', lineKind('task'), lineIs(KINDS.task[0])], ['❝', 'Quote', lineKind('quote'), lineIs(KINDS.quote[0])], ['―', 'Horizontal rule', rule],
    ['Table', 'Insert a table\u2026', null, inside(['Table'])], // opens the little wizard
];

// Focus mode: everything but the sentence or the paragraph the cursor is in is dimmed.
const DIM = Decoration.mark({class: 'cm-dim'});
function focusDims(state, mode) {
    const doc = state.doc;
    const head = state.selection.main.head;
    // The paragraph, found by lines (the text may be long): up and down from the cursor's line to a blank one.
    let first = doc.lineAt(head), last = first;
    if (/^\s*$/.test(first.text)) return Decoration.none; // between paragraphs: nothing is dimmed
    while (first.number > 1 && !/^\s*$/.test(doc.line(first.number - 1).text)) first = doc.line(first.number - 1);
    while (last.number < doc.lines && !/^\s*$/.test(doc.line(last.number + 1).text)) last = doc.line(last.number + 1);
    let from = first.from, to = last.to;
    if (mode === 'sentence') {
        const part = doc.sliceString(from, to);
        const s = sentenceAt(part, head - from);
        [from, to] = [from + s.from, from + s.to];
    }
    const marks = [];
    if (from > 0) marks.push(DIM.range(0, from));
    if (to < doc.length) marks.push(DIM.range(to, doc.length));
    return Decoration.set(marks);
}
const focusExtension = (mode) => (!mode ? [] : StateField.define({
    create: (state) => focusDims(state, mode),
    update: (value, tr) => (tr.docChanged || tr.selection ? focusDims(tr.state, mode) : value),
    provide: (f) => [EditorView.decorations.from(f), EditorView.editorAttributes.from(f, (v) => (v.size ? {class: 'cm-focus-on'} : {}))], // a drawn table is a widget a mark cannot reach: it is dimmed by this class
}));
const TYPEWRITER = {top: 0.2, middle: 0.5, bottom: 0.8}; // where the cursor's line is held, as a share of the height
const prefValue = (key, allowed) => { try { const v = localStorage.getItem(key) ?? ''; return allowed.includes(v) ? v : ''; } catch { return ''; } };
const setValue = (key, v) => { try { localStorage.setItem(key, v); } catch { /* not remembered */ } };

/**
 * `area` is the editor's textarea (already in the page, inside `area.parentNode`); `onKey(event)` is the editor's
 * key handler (save, undo, cancel); `render(markdown)` is the preview renderer, to find where the pictures are; `pictures`, when the
 * page can keep pictures, is {pick(), path(path), data(name, base64)}, each giving the address to write or '' (a message has been shown). Returns {button, extras, install}: the Visual/Raw button for the edit bar, and the call that puts the editor in the page.
 */
export function visualEditor(area, onKey, render = null, pictures = null) {
    sources.clear();
    tableHtml.clear();
    resolveImage = render; // renders markdown the way the page will (the preview), so pictures get their real addresses
    const host = document.createElement('div');
    host.className = 'visual-edit';
    host.hidden = true;
    const bar = document.createElement('div');
    bar.className = 'visual-bar';
    bar.setAttribute('role', 'toolbar');
    bar.setAttribute('aria-label', 'Formatting');
    const cm = document.createElement('div');
    cm.className = 'visual-cm';
    host.append(bar, cm);
    let view = null;
    let focusMode = prefValue('edit.focus', ['paragraph', 'sentence']);   // '', 'paragraph' or 'sentence'
    let typeMode = prefValue('edit.typewriter', ['top', 'middle', 'bottom']); // '' or where the cursor's line is held
    const focusSlot = new Compartment();

    // Typewriter scrolling: after the cursor moves, scroll so its line stays where the reader chose.
    const keepLine = (v, again = 3) => v.requestMeasure({
        read: () => {
            const c = v.coordsAtPos(v.state.selection.main.head);
            return c ? c.top - (cm.getBoundingClientRect().top + cm.clientHeight * TYPEWRITER[typeMode]) : null;
        },
        write: (delta) => {
            if (delta === null || Math.abs(delta) <= 1) return;
            cm.scrollTop += delta;
            if (again > 0 && Math.abs(delta) > 40) requestAnimationFrame(() => { if (typeMode && view === v) keepLine(v, again - 1); }); // a long jump: the lines in between were only estimated, so look again
        },
    });
    const ladder = selectionLadder(
        () => view.state.doc.toString(),
        () => ({from: view.state.selection.main.from, to: view.state.selection.main.to}),
        (from, to) => view.dispatch({selection: {anchor: from, head: to}, scrollIntoView: true}),
    );

    function mount() {
        view?.destroy();
        view = new EditorView({
            parent: cm,
            state: EditorState.create({
                doc: area.value,
                extensions: [
                    EditorView.lineWrapping, drawSelection(), markdown({base: markdownLanguage}), touched, tables, liveMarkdown, steppedOver, afterMarks, focusSlot.of(focusExtension(focusMode)),
                    keymap.of([
                        {key: 'Mod-Alt-ArrowUp', run: () => ladder.grow(), preventDefault: true}, {key: 'Mod-Alt-ArrowDown', run: () => ladder.shrink(), preventDefault: true},
                        {key: 'ArrowDown', run: intoTable(1)}, {key: 'ArrowUp', run: intoTable(-1)},
                        {key: 'Mod-b', run: wrap('**', '**', 'bold', {alone: '*'})}, {key: 'Mod-i', run: wrap('*', '*', 'italic', {alone: '*'})}, {key: 'Mod-k', run: link},
                        ...defaultKeymap, indentWithTab,
                    ]),
                    EditorView.domEventHandlers({keydown: (e) => { onKey(e); return e.defaultPrevented; }, paste: (e) => onPaste(e)}),
                    EditorView.contentAttributes.of({spellcheck: 'true', 'aria-label': 'Markdown, shown as it will read'}),
                    EditorView.updateListener.of((u) => {
                        if (u.docChanged || u.selectionSet) showActive(u.state);
                        if ((u.docChanged || u.selectionSet) && wantColumn) { if (wantColumn.armed) wantColumn.armed = false; else wantColumn = null; } // any other move or edit (a side arrow, typing, a click) makes the cursor's column the one to keep
                        if (u.docChanged || u.selectionSet) {
                            const r = u.state.selection.main;
                            area.dispatchEvent(new CustomEvent('selectedtext', {detail: r.empty ? '' : u.state.doc.sliceString(r.from, r.to)}));
                            if (typeMode && !u.transactions.some((t) => t.isUserEvent('select.pointer'))) keepLine(u.view);
                        }
                        if (!u.docChanged) return;
                        area.value = u.state.doc.toString();
                        area.dispatchEvent(new Event('input'));
                    }),
                ],
            }),
        });
        showActive(view.state);
    }


    // Pictures: a file chosen, dropped or pasted is stored beside the page by Go, then written in as ![alt](address) at the cursor.
    const writePicture = (name, address) => {
        const text = pictureMarkdown(name, address);
        if (view && !host.hidden) {
            view.dispatch(view.state.changeByRange((r) => ({changes: {from: r.from, to: r.to, insert: text}, range: EditorSelection.cursor(r.from + text.length)})), {scrollIntoView: true, userEvent: 'input.paste'});
            view.focus();
        } else {
            area.setRangeText(text, area.selectionStart, area.selectionEnd, 'end');
            area.dispatchEvent(new Event('input'));
            area.focus();
        }
    };
    let adding = Promise.resolve(); // one picture after another, so they land in the order they were given
    const addPictures = (jobs) => { // jobs: [{name, store: () => Promise<address>}]
        for (const job of jobs) adding = adding.then(async () => { const address = await job.store(); if (address) writePicture(job.name, address); });
    };
    const addPaths = (paths) => addPictures(paths.filter(isPictureName).map((path) => ({name: path, store: () => pictures.path(path)})));
    const addFiles = (files) => addPictures(files.map((file) => ({
        name: /^image\.\w+$/i.test(file.name) ? pastedName(new Date(), file.type) : file.name, // a screenshot has no name of its own
        store: async function () { return pictures.data(this.name, await readBase64(file)); },
    })));
    const pickPicture = async () => {
        const address = await pictures.pick();
        if (address) writePicture(decodeURIComponent(address.split('/').pop()), address);
    };
    const onPaste = (e) => {
        const files = [...(e.clipboardData?.files ?? [])].filter((f) => f.type.startsWith('image/'));
        if (!pictures || !files.length) return false;
        e.preventDefault();
        addFiles(files);
        return true;
    };
    if (pictures) {
        area.addEventListener('paste', onPaste); // the text box; the visual editor has its own handler below
        area.addEventListener('pictures', (e) => addPaths(e.detail ?? [])); // files dropped on the window (main.js tells us)
    }

    // The table wizard: how many columns and rows, under the Table button.
    const wizard = document.createElement('form');
    wizard.className = 'visual-wizard';
    wizard.hidden = true;
    wizard.setAttribute('aria-label', 'Insert a table');
    const field = (name, label, value, max) => {
        const input = Object.assign(document.createElement('input'), {type: 'number', min: 1, max, value, name, inputMode: 'numeric'});
        const l = document.createElement('label');
        l.append(label, input);
        return [l, input];
    };
    const [colsLabel, cols] = field('columns', 'Columns', 3, 12);
    const [rowsLabel, rows] = field('rows', 'Rows below the header', 2, 50);
    const insertBtn = Object.assign(document.createElement('button'), {type: 'submit', textContent: 'Insert', className: 'primary'});
    const cancelBtn = Object.assign(document.createElement('button'), {type: 'button', textContent: 'Cancel'});
    wizard.append(colsLabel, rowsLabel, insertBtn, cancelBtn);
    host.append(wizard);
    const clamp = (input, max) => Math.min(max, Math.max(1, Math.round(Number(input.value)) || 1));
    const closeWizard = (refocus = true) => { wizard.hidden = true; document.removeEventListener('mousedown', outside, true); if (refocus && view) view.focus(); };
    const outside = (e) => { if (!wizard.contains(e.target) && !e.target.closest?.('.visual-bar')) closeWizard(false); };
    function toggleWizard(anchor) {
        if (!wizard.hidden) return closeWizard();
        wizard.style.left = `${Math.max(4, anchor.offsetLeft)}px`;
        wizard.style.top = `${bar.offsetHeight + 2}px`;
        wizard.hidden = false;
        document.addEventListener('mousedown', outside, true);
        cols.focus();
        cols.select();
    }
    wizard.addEventListener('submit', (e) => {
        e.preventDefault();
        const n = clamp(cols, 12), r = clamp(rows, 50);
        closeWizard(false);
        if (view) table(n, r)(view);
    });
    cancelBtn.addEventListener('click', () => closeWizard());
    wizard.addEventListener('keydown', (e) => { e.stopPropagation(); if (e.key === 'Escape') { e.preventDefault(); closeWizard(); } });

    const marked = []; // [button, active(state)], for showing what the cursor is in
    for (const [label, title, run, active] of BUTTONS) {
        if (label === '|') { bar.append(Object.assign(document.createElement('span'), {className: 'visual-sep'})); continue; }
        const b = Object.assign(document.createElement('button'), {type: 'button', textContent: label, title});
        b.setAttribute('aria-label', title.replace(/ \(.*\)$/, ''));
        b.addEventListener('mousedown', (e) => e.preventDefault()); // keep the selection in the text
        b.addEventListener('click', () => {
            if (!view) return;
            if (label === 'Image' && pictures) { // a page that can keep pictures: a file, or the address of one that is elsewhere
                const at = b.getBoundingClientRect();
                popupMenu(at.left, at.bottom + 2, [['Choose a file\u2026', pickPicture], ['Link to an address', () => run(view)]]);
            } else if (run) run(view);
            else toggleWizard(b);
        });
        bar.append(b);
        if (active) marked.push([b, active]);
    }
    const showActive = (state) => {
        for (const [b, active] of marked) {
            const on = active(state);
            b.classList.toggle('on', on);
            b.setAttribute('aria-pressed', String(on));
        }
    };

    // Callers find the editor by the textarea (focus, put the cursor at the end): send that to this editor while it shows.
    const focusArea = area.focus.bind(area);
    const selectArea = area.setSelectionRange.bind(area);
    area.focus = (...a) => (view && !host.hidden ? view.focus() : focusArea(...a));
    area.setSelectionRange = (from, to, ...a) => {
        if (view && !host.hidden) view.dispatch({selection: {anchor: Math.min(from, view.state.doc.length), head: Math.min(to, view.state.doc.length)}});
        else selectArea(from, to, ...a);
    };

    const cycle = (label, title, options, get, set) => {
        const b = Object.assign(document.createElement('button'), {type: 'button', title});
        const draw = () => { const v = get(); b.textContent = v ? `${label}: ${v}` : label; b.classList.toggle('on', Boolean(v)); b.setAttribute('aria-pressed', String(Boolean(v))); };
        b.addEventListener('mousedown', (e) => e.preventDefault());
        b.addEventListener('click', () => { set(options[(options.indexOf(get()) + 1) % options.length]); draw(); view?.focus(); });
        draw();
        return b;
    };
    const focusButton = cycle('Focus', 'Dim all but the paragraph or the sentence you are in', ['', 'paragraph', 'sentence'], () => focusMode, (v) => {
        focusMode = v;
        setValue('edit.focus', v);
        view?.dispatch({effects: focusSlot.reconfigure(focusExtension(v))});
    });
    const typeButton = cycle('Typewriter', 'Keep the line you type on at the middle, the top or the bottom of the editor', ['', 'middle', 'top', 'bottom'], () => typeMode, (v) => {
        typeMode = v;
        setValue('edit.typewriter', v);
        host.classList.toggle('typewriter', Boolean(v));
        if (v && view) keepLine(view);
    });
    host.classList.toggle('typewriter', Boolean(typeMode));
    const extras = [focusButton, typeButton];

    const button = document.createElement('button');
    button.type = 'button';
    let on = false;
    function show(next, focus = true) {
        on = next;
        if (!on) closeWizard(false);
        if (on) { mount(); area.hidden = true; host.hidden = false; } else { view?.destroy(); view = null; host.hidden = true; area.hidden = false; }
        for (const b of extras) b.classList.toggle('visual-hidden', !on); // focus and typewriter are for the visual editor
        button.textContent = on ? 'Raw' : 'Visual';
        button.title = on ? 'Show the markdown text' : 'Show the page as it reads, still editing the same text';
        button.setAttribute('aria-pressed', String(on));
        button.classList.toggle('on', on);
        for (const sibling of button.parentNode?.querySelectorAll('[data-needs-raw]') ?? []) sibling.classList.toggle('visual-hidden', on); // the cheatsheet and the preview are for the text box
        host.parentNode?.classList.toggle('visual-on', on); // the preview pane goes too
        if (focus) area.focus();
    }
    button.addEventListener('click', () => { setPref(!on); show(!on); });
    // `install()` once the text box is in the page: the visual editor goes next to it, and shows if that was the last choice
    return {button, extras, install: () => { area.after(host); show(pref(), false); }}; // show() also sets the label, Visual or Raw
}
