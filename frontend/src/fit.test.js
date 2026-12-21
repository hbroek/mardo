import {test} from 'node:test';
import assert from 'node:assert/strict';
import {raisedLimit, leftOut, tooLongText, wordsOf} from './fit.js';

test('the raised limit lets the whole text through, in round thousands', () => {
    assert.equal(raisedLimit(40000), 41000);
    assert.equal(raisedLimit(30001), 31000);
    assert.ok(raisedLimit(12345) > 12345);
});

test('how much is left out', () => {
    assert.equal(leftOut({runes: 40000, limit: 30000}), 25);
    assert.equal(leftOut({runes: 30001, limit: 30000}), 1);
});

test('the words say what is lost and, when it can be raised, what to raise it to', () => {
    const fit = {runes: 40000, limit: 30000, fixed: false};
    const text = tooLongText(fit);
    assert.match(text, /6,700 words/);
    assert.match(text, /25%/);
    assert.match(text, /41,000 characters/);
    assert.doesNotMatch(tooLongText({...fit, fixed: true}), /Raising/);
    assert.equal(wordsOf(600), 100);
});
