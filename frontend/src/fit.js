// Whether a page's text goes to the AI model whole, and what to say when it does not.

/** About how many words a text of this many characters has. */
export const wordsOf = (runes) => Math.round(runes / 6 / 100) * 100;

/** About how many tokens the model counts in it (a token is about four characters). */
export const tokensOf = (runes) => Math.round(runes / 4 / 1000) * 1000;

/** The limit that lets the whole text through: the next thousand above its length, with room for the title and the question. */
export const raisedLimit = (runes) => Math.ceil((runes + 500) / 1000) * 1000;

/** The part of the text that is left out, as a whole percent (at least 1). */
export const leftOut = (fit) => Math.max(1, Math.round(((fit.runes - fit.limit) / fit.runes) * 100));

const number = (n) => n.toLocaleString('en-US');

/** What the dialog says about a page that does not fit. */
export function tooLongText(fit) {
    const size = `This page has about ${number(wordsOf(fit.runes))} words (${number(fit.runes)} characters).`;
    if (fit.fixed) {
        return `${size} The model on this device reads at most ${number(fit.limit)} characters, so about ${leftOut(fit)}% of the page, from the end, would be left out. A bigger model, chosen under the menu > AI assistant, can read all of it.`;
    }
    return `${size} Mardo sends the model at most ${number(fit.limit)} characters, so about ${leftOut(fit)}% of the page, from the end, would be left out.\n\n`
        + `Raising the limit to ${number(raisedLimit(fit.runes))} characters (about ${number(tokensOf(raisedLimit(fit.runes)))} tokens) sends all of it. It needs a model whose context window is that large, and costs more with a model you pay for.`;
}
