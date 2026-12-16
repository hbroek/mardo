// Adding a picture to a page being edited: the text it becomes, and reading a pasted picture so Go can store it.

const PICTURE_NAME = /\.(png|jpe?g|gif|webp)$/i;

/** Is this a file name of a picture Mardo adds? (Go decides by the bytes; this only tells a drop what to do.) */
export const isPictureName = (name) => PICTURE_NAME.test(name ?? '');

/** The alt text for a picture's file name: "My-beach_day.JPG" is "My beach day"; a pasted "image.png" has no name worth keeping. */
export function pictureAlt(name) {
    const stem = String(name ?? '').replace(/^.*[\\/]/, '').replace(/\.[^.]*$/, '');
    const alt = stem.replace(/[-_\s]+/g, ' ').replace(/[[\]]/g, '').trim();
    return /^(image|screenshot|untitled|picture)?\s*\d*$/i.test(alt) ? 'picture' : alt;
}

/** The markdown of a picture stored at `address` (relative to the page, already escaped for a link). */
export const pictureMarkdown = (name, address) => `![${pictureAlt(name)}](${address})`;

/** A pasted picture's name when the clipboard gives none worth keeping: "pasted-20261216-153004". */
export function pastedName(now = new Date(), type = 'image/png') {
    const p = (n) => String(n).padStart(2, '0');
    const ending = {'image/jpeg': 'jpg', 'image/gif': 'gif', 'image/webp': 'webp'}[type] ?? 'png';
    return `pasted-${now.getFullYear()}${p(now.getMonth() + 1)}${p(now.getDate())}-${p(now.getHours())}${p(now.getMinutes())}${p(now.getSeconds())}.${ending}`;
}

/** The bytes of a File (a pasted picture) as base64. */
export function readBase64(file) {
    return new Promise((resolve, reject) => {
        const r = new FileReader();
        r.onload = () => resolve(String(r.result).replace(/^data:[^,]*,/, ''));
        r.onerror = () => reject(r.error ?? new Error('The picture could not be read.'));
        r.readAsDataURL(file);
    });
}
