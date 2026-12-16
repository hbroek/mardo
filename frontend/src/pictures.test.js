import {test} from 'node:test';
import assert from 'node:assert/strict';
import {isPictureName, pictureAlt, pictureMarkdown, pastedName} from './pictures.js';

test('only the pictures Mardo adds are pictures', () => {
    for (const n of ['a.png', 'B.JPG', 'c.jpeg', 'd.gif', 'e.webp']) assert.ok(isPictureName(n), n);
    for (const n of ['a.md', 'b.svg', 'png', '', null]) assert.ok(!isPictureName(n), String(n));
});

test('the alt text comes from the file name', () => {
    assert.equal(pictureAlt('My-beach_day.JPG'), 'My beach day');
    assert.equal(pictureAlt('/Users/me/Pictures/sunset over [sea].png'), 'sunset over sea');
    for (const n of ['image.png', 'Screenshot 2026.png', '.png', '']) assert.equal(pictureAlt(n), 'picture', n);
});

test('a picture becomes markdown with the address it was stored at', () => {
    assert.equal(pictureMarkdown('beach.png', 'images/beach-2.png'), '![beach](images/beach-2.png)');
});

test('a pasted picture is named by the time', () => {
    assert.equal(pastedName(new Date(2026, 11, 16, 15, 30, 4)), 'pasted-20261216-153004.png');
    assert.equal(pastedName(new Date(2026, 0, 2, 3, 4, 5), 'image/jpeg'), 'pasted-20260102-030405.jpg');
});
