import {test} from 'node:test';
import assert from 'node:assert/strict';
import {indents} from './toc.js';

test('indents follow the nesting of the headings', () => {
    assert.deepEqual(indents([1, 2, 3, 2, 1]), [0, 1, 2, 1, 0]);
    assert.deepEqual(indents([2, 4, 3]), [0, 1, 1]); // a skipped level is one step deeper
    assert.deepEqual(indents([3, 2, 1]), [0, 0, 0]);
    assert.deepEqual(indents([]), []);
});
