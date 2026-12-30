import { css } from './lit-core.min.js'

export const controls = css`
    button,
    input,
    .button {
        min-height: 44px;
        padding: 6px 14px;
        border: 1px solid var(--border);
        border-radius: 10px;
        background: var(--surface);
        color: inherit;
        font: inherit;
    }

    button,
    .button {
        cursor: pointer;
    }

    /* A link that looks like a button. */
    .button {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        box-sizing: border-box;
        min-width: 44px;
        text-decoration: none;
    }

    button.primary {
        border-color: var(--accent);
        background: var(--accent);
        color: var(--on-accent);
        font-weight: 600;
    }

    button:hover,
    input:hover,
    .button:hover {
        border-color: var(--muted);
    }

    button:active {
        transform: translateY(1px);
    }

    :focus-visible {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }
`

// For components rendered in light DOM, which have no :host to keep their styles to.
export function styleTag(tag, ...styles) {
    const sheet = new CSSStyleSheet()
    sheet.replaceSync(`${tag} { ${styles.join('\n')} }`)
    document.adoptedStyleSheets.push(sheet)
}
