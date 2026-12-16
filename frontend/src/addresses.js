// Showing the addresses a delete reaches, so the reader sees what the list really names.

const LONGEST = 100;

/** A path as the reader sees it: percent-escapes decoded, except the characters that could change how the text reads
 * (line breaks, other control, separator, direction and zero-width characters), which stay escaped. Cut when long. */
export function showPath(u) {
    let x;
    try { x = new URL(u); } catch { return '(an address)'; }
    let path;
    try { path = decodeURIComponent(x.pathname); } catch { path = x.pathname; }
    path = path.replace(/[\p{C}\p{Z}]/gu, (c) => { try { return encodeURIComponent(c); } catch { return '?'; } });
    const shown = path + x.search;
    return shown.length > LONGEST ? `${shown.slice(0, LONGEST)}…` : shown;
}

/** The first few addresses of `urls`, one to a line, and how many more there are. */
export function addressesOf(urls) {
    const shown = urls.slice(0, 8).map((u) => `• ${showPath(u)}`);
    if (urls.length > shown.length) shown.push(`… and ${urls.length - shown.length} more`);
    return shown.join('\n');
}
