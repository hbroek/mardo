// The Contents view of the side panel: the headings of the page in front, indented by level. A click scrolls to one.
const tree = () => document.getElementById('toc-tree'); // looked up when used, so the module loads without a page

let found = []; // [{level, text, el}] of the page shown

/** The levels (1 to 6) of headings as indents: the shallowest heading is at 0, and a level skipped (h2 to h4) is one step deeper. */
export function indents(levels) {
    const stack = []; // the levels above the current one
    return levels.map((level) => {
        while (stack.length && stack[stack.length - 1] >= level) stack.pop();
        stack.push(level);
        return stack.length - 1;
    });
}

/** The headings of the rendered page inside `root`. */
export function headingsIn(root) {
    return [...root.querySelectorAll('article.markdown h1, article.markdown h2, article.markdown h3, article.markdown h4, article.markdown h5, article.markdown h6')]
        .map((el) => ({level: Number(el.tagName[1]), text: el.textContent.trim(), el}))
        .filter((h) => h.text);
}

export function setHeadings(list) {
    found = list;
    draw();
}

export const headingCount = () => found.length;

function draw() {
    const depth = indents(found.map((h) => h.level));
    tree().replaceChildren(...found.map((h, i) => {
        const button = Object.assign(document.createElement('button'), {type: 'button', className: 'tree-label plain', title: h.text, textContent: h.text});
        button.addEventListener('click', () => h.el.isConnected && h.el.scrollIntoView({block: 'start'}));
        const row = Object.assign(document.createElement('div'), {className: 'tree-row', role: 'treeitem'});
        row.append(button);
        row.style.paddingLeft = `${8 + depth[i] * 16}px`;
        return row;
    }));
}
