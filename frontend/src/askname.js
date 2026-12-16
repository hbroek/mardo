// A small question for a name, such as the name of a new folder or file. Resolves with the name, or null when the
// reader gives up. `check(name)` may throw (or reject) with the reason a name cannot be used; it is shown in the
// dialog, which stays open, and `check` is where the work is done, so the dialog closes only when it succeeded.
export function askName({title, label = 'Name', value = '', ok = 'Create', check = async () => {}}) {
    return new Promise((resolve) => {
        const input = Object.assign(document.createElement('input'), {type: 'text', value, spellcheck: false, autocomplete: 'off'});
        const error = Object.assign(document.createElement('p'), {className: 'error-text', hidden: true});
        const field = Object.assign(document.createElement('label'), {textContent: `${label} `});
        field.append(input);
        const cancel = Object.assign(document.createElement('button'), {type: 'button', textContent: 'Cancel'});
        const go = Object.assign(document.createElement('button'), {type: 'submit', className: 'primary', textContent: ok});
        const actions = Object.assign(document.createElement('div'), {className: 'dialog-actions'});
        actions.append(cancel, Object.assign(document.createElement('span'), {className: 'spacer'}), go);
        const form = document.createElement('form');
        form.method = 'dialog';
        form.append(Object.assign(document.createElement('h2'), {textContent: title}), field, error, actions);
        const dialog = document.createElement('dialog');
        dialog.append(form);
        document.body.append(dialog);
        let answer = null;
        dialog.addEventListener('close', () => { dialog.remove(); resolve(answer); });
        cancel.addEventListener('click', () => dialog.close());
        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            const name = input.value.trim();
            if (!name) return;
            go.disabled = true;
            try {
                await check(name);
                answer = name;
                dialog.close();
            } catch (err) {
                error.textContent = String(err).replace(/^Error: /, '');
                error.hidden = false;
                go.disabled = false;
                input.focus();
            }
        });
        dialog.showModal();
        input.focus();
        input.select();
    });
}

/** Asks whether to go ahead with something that cannot be undone. `run()` does it; if it throws, the reason is shown
 * and the dialog stays open. Resolves with true when it was done, false when the reader gave up. */
export function confirmAction({title, text, ok = 'Delete', run}) {
    return new Promise((resolve) => {
        const error = Object.assign(document.createElement('p'), {className: 'error-text', hidden: true});
        const cancel = Object.assign(document.createElement('button'), {type: 'button', textContent: 'Cancel'});
        const go = Object.assign(document.createElement('button'), {type: 'submit', className: 'danger', textContent: ok});
        const actions = Object.assign(document.createElement('div'), {className: 'dialog-actions'});
        actions.append(cancel, Object.assign(document.createElement('span'), {className: 'spacer'}), go);
        const form = document.createElement('form');
        form.method = 'dialog';
        form.append(Object.assign(document.createElement('h2'), {textContent: title}), Object.assign(document.createElement('p'), {textContent: text, style: 'white-space: pre-line; overflow-wrap: anywhere'}), error, actions);
        const dialog = document.createElement('dialog');
        dialog.append(form);
        document.body.append(dialog);
        let done = false;
        dialog.addEventListener('close', () => { dialog.remove(); resolve(done); });
        cancel.addEventListener('click', () => dialog.close());
        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            go.disabled = true;
            try {
                await run();
                done = true;
                dialog.close();
            } catch (err) {
                error.textContent = String(err).replace(/^Error: /, '');
                error.hidden = false;
                go.disabled = false;
            }
        });
        dialog.showModal();
        cancel.focus();
    });
}
