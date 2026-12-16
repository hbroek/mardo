import {test} from 'node:test';
import assert from 'node:assert/strict';
import {showPath, addressesOf} from './addresses.js';

test('an address is shown as its path, readable', () => {
    assert.equal(showPath('https://x.test/u/me/my%20page?a=1'), '/u/me/my page?a=1'.replace(' ', '%20'));
    assert.equal(showPath('https://x.test/caf%C3%A9'), '/café');
});

test('characters that change how the text reads stay escaped', () => {
    assert.equal(showPath('https://x.test/a%0A%E2%80%A2%20fake'), '/a%0A•%20fake');
    for (const bad of ['%0A', '%0D', '%E2%80%A8', '%E2%80%AE', '%E2%80%8B', '%C2%A0']) {
        const out = showPath(`https://x.test/a${bad}b`);
        assert.ok(!/[\p{C}\p{Z}]/u.test(out), bad);
    }
});

test('a long path is cut and a bad address does not fail', () => {
    assert.ok(showPath(`https://x.test/${'a'.repeat(500)}`).length <= 102);
    assert.equal(showPath('not an address'), '(an address)');
    assert.equal(showPath('https://x.test/%E0%A4%A'), '/%E0%A4%A');
});

test('only the first few addresses are listed', () => {
    const urls = Array.from({length: 11}, (_, i) => `https://x.test/p${i}`);
    const lines = addressesOf(urls).split('\n');
    assert.equal(lines.length, 9);
    assert.equal(lines[8], '… and 3 more');
    assert.equal(addressesOf(['https://x.test/a%0Ab']).split('\n').length, 1);
});
