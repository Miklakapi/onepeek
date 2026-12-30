import { LitElement, html, css } from './lit-core.min.js'
import { controls, styleTag } from './styles.js'
import './device-list.js'
import './password-form.js'
import './two-step-login.js'

// The parts of the page are in light DOM too, so their styles are here.
styleTag(
    'onepeek-app settings-page',
    controls,
    css`
    & {
        display: flex;
        flex-direction: column;
        gap: 16px;
        max-width: 420px;
        margin: 0 auto;
        padding: 16px;
    }

    header {
        display: flex;
        align-items: center;
        gap: 10px;
    }

    h1,
    h2,
    p {
        margin: 0;
    }

    h1 {
        font-size: 20px;
    }

    h2 {
        font-size: 17px;
    }

    section,
    two-step-login,
    password-form,
    device-list,
    form,
    ul {
        display: flex;
        flex-direction: column;
        gap: 12px;
    }

    section {
        padding: 16px;
        border: 1px solid var(--border);
        border-radius: 16px;
        background: var(--surface);
    }

    input {
        background: var(--background);
    }

    ul {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    li {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    li div {
        flex: 1;
        min-width: 0;
        overflow-wrap: anywhere;
    }

    img {
        align-self: center;
        border-radius: 8px;
    }

    code {
        overflow-wrap: anywhere;
        user-select: all;
    }

    .muted,
    small {
        color: var(--muted);
    }

    [role='alert'] {
        color: var(--critical);
    }
    `,
)

class SettingsPage extends LitElement {
    createRenderRoot() {
        return this
    }

    // A new password or two-step login logs the other devices out.
    reloadDevices() {
        this.querySelector('device-list').load()
    }

    render() {
        return html`
            <header>
                <a class="button" href="#">‹ Back</a>
                <h1>Security</h1>
            </header>
            <section>
                <h2>Two-step login</h2>
                <two-step-login @others-logged-out=${this.reloadDevices}></two-step-login>
            </section>
            <section>
                <h2>Password</h2>
                <password-form @others-logged-out=${this.reloadDevices}></password-form>
            </section>
            <section>
                <h2>Logged in devices</h2>
                <device-list></device-list>
            </section>
        `
    }
}

customElements.define('settings-page', SettingsPage)
