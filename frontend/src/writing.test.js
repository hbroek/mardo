import {test} from 'node:test';
import assert from 'node:assert/strict';
import {wordStats, wordAt, paragraphAt, sentenceAt, growRange, selectionLadder} from './writing.js';

const text = 'First one. Second sentence here! Third?\n\nNext paragraph, with "quotes." And more.\nSame paragraph.';

test('words are counted without front matter or link addresses', () => {
    assert.deepEqual(wordStats('---\ntitle: A B C\n---\n\nHello [world](https://x.test/a/b/c) it’s fine').words, 4);
    assert.equal(wordStats('# \n- \n---').words, 0);
    assert.equal(wordStats(Array(460).fill('word').join(' ')).minutes, 2);
    assert.equal(wordStats('one').minutes, 1);
    assert.equal(wordStats('').minutes, 0);
});

test('the word, sentence and paragraph around a place', () => {
    const at = text.indexOf('sentence');
    assert.deepEqual(wordAt(text, at + 2), {from: at, to: at + 8});
    assert.equal(text.slice(sentenceAt(text, at).from, sentenceAt(text, at).to), 'Second sentence here!');
    const p = paragraphAt(text, text.indexOf('quotes'));
    assert.equal(text.slice(p.from, p.to), 'Next paragraph, with "quotes." And more.\nSame paragraph.');
    const s = sentenceAt(text, text.indexOf('quotes'));
    assert.equal(text.slice(s.from, s.to), 'Next paragraph, with "quotes."');
    assert.deepEqual(paragraphAt(text, text.indexOf('\n\n') + 1), {from: text.indexOf('\n\n') + 1, to: text.indexOf('\n\n') + 1});
});

test('growing goes word, sentence, paragraph, everything', () => {
    const at = text.indexOf('sentence');
    let sel = {from: at + 2, to: at + 2};
    const seen = [];
    for (let i = 0; i < 6; i++) {
        const next = growRange(text, sel.from, sel.to);
        if (!next) break;
        seen.push(text.slice(next.from, next.to));
        sel = next;
    }
    assert.deepEqual(seen, ['sentence', 'Second sentence here!', 'First one. Second sentence here! Third?', text]);
});

test('shrinking takes the steps back', () => {
    let sel = {from: 15, to: 15};
    const ladder = selectionLadder(() => text, () => sel, (from, to) => { sel = {from, to}; });
    assert.ok(ladder.grow());
    assert.ok(ladder.grow());
    assert.ok(ladder.shrink());
    assert.equal(text.slice(sel.from, sel.to), text.slice(wordAt(text, 15).from, wordAt(text, 15).to));
    assert.ok(ladder.shrink());
    assert.deepEqual(sel, {from: 15, to: 15});
    assert.equal(ladder.shrink(), false);
});
