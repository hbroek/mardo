// Helpers for writing: counting words, finding the sentence or paragraph around a place, growing a selection step by
// step, and the word count with a daily goal that sits in the edit bar. The finding is plain text work, so it does not
// depend on which editor (the text box or the visual one) shows the text.
import {askName} from './askname.js';

const WORD_CHAR = /[\p{L}\p{N}_'’-]/u;
const WORDS_PER_MINUTE = 230;

/** Words, characters and minutes to read, not counting the front matter or the addresses in links. */
export function wordStats(text) {
    const body = text.replace(/^---\r?\n[\s\S]*?\r?\n---[ \t]*(\r?\n|$)/, '').replace(/\]\([^)]*\)/g, ']');
    const words = (body.match(/[\p{L}\p{N}][\p{L}\p{N}'’_-]*/gu) ?? []).length;
    return {words, chars: body.trim().length, minutes: words ? Math.max(1, Math.round(words / WORDS_PER_MINUTE)) : 0};
}

/** The word at `pos` (or the one that ends there), as {from, to}; an empty range at `pos` when there is none. */
export function wordAt(text, pos) {
    let from = pos, to = pos;
    if (!(pos < text.length && WORD_CHAR.test(text[pos])) && !(pos > 0 && WORD_CHAR.test(text[pos - 1]))) return {from: pos, to: pos};
    while (from > 0 && WORD_CHAR.test(text[from - 1])) from--;
    while (to < text.length && WORD_CHAR.test(text[to])) to++;
    return {from, to};
}

/** The paragraph at `pos`: the lines around it up to blank lines. An empty range on a blank line. */
export function paragraphAt(text, pos) {
    const blank = (s, e) => /^\s*$/.test(text.slice(s, e));
    const lineStart = (p) => text.lastIndexOf('\n', p - 1) + 1;
    const lineEnd = (p) => { const i = text.indexOf('\n', p); return i < 0 ? text.length : i; };
    let s = lineStart(pos), e = lineEnd(pos);
    if (blank(s, e)) return {from: pos, to: pos};
    while (s > 0) { const ps = lineStart(s - 1); if (blank(ps, s - 1)) break; s = ps; }
    while (e < text.length) { const ne = lineEnd(e + 1); if (blank(e + 1, ne)) break; e = ne; }
    return {from: s, to: e};
}

/** The sentence at `pos`, inside its paragraph: up to . ! ? or … with any closing quote or bracket. */
export function sentenceAt(text, pos) {
    const para = paragraphAt(text, pos);
    if (para.from === para.to) return para;
    const body = text.slice(para.from, para.to);
    const ranges = [];
    let start = 0;
    const end = /[.!?…]+["'”’)\]]*(?=\s|$)/g;
    for (let m; (m = end.exec(body));) {
        ranges.push([start, m.index + m[0].length]);
        start = m.index + m[0].length;
    }
    ranges.push([start, body.length]);
    const spans = ranges.map(([s, e]) => {
        const lead = body.slice(s, e).match(/^\s*/)[0].length;
        return [s + lead, e];
    }).filter(([s, e]) => e > s);
    const at = pos - para.from;
    const hit = spans.find(([s, e]) => at >= s && at <= e) ?? [...spans].reverse().find(([, e]) => e <= at) ?? spans[0];
    return hit ? {from: para.from + hit[0], to: para.from + hit[1]} : para;
}

/** The next larger piece of text around the selection [from, to]: word, sentence, paragraph, the whole text. Null when
 *  the selection already is the whole text. */
export function growRange(text, from, to) {
    const levels = (p) => [wordAt(text, p), sentenceAt(text, p), paragraphAt(text, p)];
    for (const c of [...levels(from), ...levels(to), {from: 0, to: text.length}]) {
        if (c.from <= from && c.to >= to && (c.from < from || c.to > to)) return c;
    }
    return null;
}

/** Grow and shrink for an editor: `getText()`, `getSel()` -> {from, to}, `setSel(from, to)`. Shrinking goes back along the
 *  steps that growing took. Both return true when they did something. */
export function selectionLadder(getText, getSel, setSel) {
    const steps = [];
    return {
        grow() {
            const {from, to} = getSel();
            const next = growRange(getText(), from, to);
            if (!next) return false;
            steps.push({prev: {from, to}, now: next});
            if (steps.length > 8) steps.shift();
            setSel(next.from, next.to);
            return true;
        },
        shrink() {
            const {from, to} = getSel();
            const top = steps[steps.length - 1];
            if (!top || top.now.from !== from || top.now.to !== to) return false;
            steps.pop();
            setSel(top.prev.from, top.prev.to);
            return true;
        },
    };
}

/** Cmd/Ctrl+Option+Up grows the selection, Cmd/Ctrl+Option+Down takes the last step back, in a text box. */
export function attachLadder(area) {
    const ladder = selectionLadder(() => area.value, () => ({from: area.selectionStart, to: area.selectionEnd}), (a, b) => area.setSelectionRange(a, b));
    area.addEventListener('keydown', (e) => {
        if (!(e.metaKey || e.ctrlKey) || !e.altKey || e.shiftKey) return;
        if (e.key === 'ArrowUp' ? ladder.grow() : e.key === 'ArrowDown' ? ladder.shrink() : false) e.preventDefault();
    });
}

// --- the word count in the edit bar, with a daily goal ---

const store = {
    get: (k) => { try { return localStorage.getItem(k); } catch { return null; } },
    set: (k, v) => { try { localStorage.setItem(k, v); } catch { /* not remembered */ } },
};
const today = () => new Date().toLocaleDateString('en-CA'); // 2026-12-10

/** Words written today, counted as the words that were added while editing, on any page. */
function writtenToday() {
    try {
        const d = JSON.parse(store.get('write.today') ?? '{}');
        return d.day === today() ? d.words : 0;
    } catch { return 0; }
}
const addWritten = (n) => store.set('write.today', JSON.stringify({day: today(), words: writtenToday() + n}));
const goal = () => Math.max(0, Number(store.get('write.goal')) || 0);

/**
 * A button for the edit bar showing the words and minutes of the text in `area`, or of the selection while there is one.
 * With a daily goal set it also shows the words written today; a click asks for the goal. The text box and the visual
 * editor both fire `input` on the text box, and the visual editor sends `selectedtext` with what is selected.
 */
export function wordCounter(area) {
    const button = Object.assign(document.createElement('button'), {type: 'button', className: 'word-count', title: 'Words and minutes to read. Click to set a daily word goal.'});
    let selected = '';
    let last = wordStats(area.value).words;
    const draw = () => {
        const all = wordStats(area.value);
        const part = selected ? wordStats(selected).words : 0;
        const g = goal();
        const bits = [part ? `${part.toLocaleString()} of ${all.words.toLocaleString()} words` : `${all.words.toLocaleString()} words`, `${all.minutes ? all.minutes : '<1'} min`];
        if (g) bits.push(`today ${Math.min(writtenToday(), 99999).toLocaleString()}/${g.toLocaleString()}`);
        button.textContent = bits.join(' · ');
        button.classList.toggle('goal-met', g > 0 && writtenToday() >= g);
        button.title = `${all.chars.toLocaleString()} characters. Click to set a daily word goal.`;
        return all.words;
    };
    area.addEventListener('input', () => {
        const words = draw();
        if (goal() && words > last) { addWritten(words - last); draw(); }
        last = words;
    });
    area.addEventListener('selectedtext', (e) => { selected = e.detail; draw(); });
    const fromBox = () => { if (!area.hidden) { selected = area.value.slice(area.selectionStart, area.selectionEnd); draw(); } };
    for (const ev of ['select', 'keyup', 'mouseup']) area.addEventListener(ev, fromBox);
    button.addEventListener('click', async () => {
        const answer = await askName({
            title: 'Daily word goal', label: 'Words a day (0 for none)', ok: 'Set', value: String(goal() || ''),
            check: (n) => { if (!/^\d{1,6}$/.test(n)) throw new Error('Enter a number of words, or 0 for no goal'); },
        });
        if (answer !== null) { store.set('write.goal', String(Number(answer))); draw(); }
    });
    draw();
    return button;
}
