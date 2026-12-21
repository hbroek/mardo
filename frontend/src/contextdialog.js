// The question asked before an AI tool or question sends a page that is longer than the model is given: raise the
// limit, go on with the start of the page, or stop.
import {AIFit, SetAIContext} from '../wailsjs/go/main/App';
import {raisedLimit, tooLongText} from './fit.js';

const noted = new Set(); // "address|limit" of pages the reader chose to go on with, so each question about one does not ask again

const button = (props) => Object.assign(document.createElement('button'), {type: 'button', ...props});

/** Shows the question and resolves with 'raise', 'cut' or '' (stop). */
function ask(fit) {
    return new Promise((resolve) => {
        const cancel = button({textContent: 'Cancel'});
        const cut = button({textContent: fit.fixed ? 'Continue with the start' : 'Use the start only'});
        const raise = fit.fixed ? null : button({type: 'submit', className: 'primary', textContent: `Raise to ${raisedLimit(fit.runes).toLocaleString('en-US')}`});
        const actions = Object.assign(document.createElement('div'), {className: 'dialog-actions'});
        actions.append(cancel, Object.assign(document.createElement('span'), {className: 'spacer'}), cut);
        if (raise) actions.append(raise); else cut.type = 'submit';
        const form = document.createElement('form');
        form.method = 'dialog';
        form.append(
            Object.assign(document.createElement('h2'), {textContent: 'This page is longer than the model is sent'}),
            Object.assign(document.createElement('p'), {textContent: tooLongText(fit), style: 'white-space: pre-line'}),
            actions);
        const dialog = document.createElement('dialog');
        dialog.append(form);
        document.body.append(dialog);
        let choice = '';
        dialog.addEventListener('close', () => { dialog.remove(); resolve(choice); });
        cancel.addEventListener('click', () => dialog.close());
        cut.addEventListener('click', (e) => { e.preventDefault(); choice = 'cut'; dialog.close(); });
        form.addEventListener('submit', (e) => { e.preventDefault(); choice = raise ? 'raise' : 'cut'; dialog.close(); });
        dialog.showModal();
        (raise ?? cut).focus();
    });
}

/** Before an AI request about the page at `url`: true to go on, false when the reader stopped. A page that is longer
 * than what is sent is said so, with the offer to raise the limit; a problem measuring it is left for the request itself to report. */
export async function pageFits(url) {
    let fit;
    try { fit = await AIFit(url); } catch { return true; }
    if (!fit || fit.runes <= fit.limit || noted.has(`${url}|${fit.limit}`)) return true;
    const choice = await ask(fit);
    if (choice === 'raise') {
        try {
            await SetAIContext(raisedLimit(fit.runes));
        } catch (e) {
            document.dispatchEvent(new CustomEvent('mardo-notice', {detail: {text: String(e).replace(/^Error: /, ''), ms: 8000}}));
            return false;
        }
        return true;
    }
    if (choice === 'cut') noted.add(`${url}|${fit.limit}`);
    return choice !== '';
}
