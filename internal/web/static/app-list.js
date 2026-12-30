import { LitElement, html, css } from './lit-core.min.js'
import { call } from './api.js'
import { controls } from './styles.js'

// Requests through the proxy move the end of the countdown, so the server is asked again and again.
const refreshEvery = 1000

function clock(seconds) {
    const pad = (value) => String(value).padStart(2, '0')
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor(seconds / 60) % 60

    return hours ? `${hours}:${pad(minutes)}:${pad(seconds % 60)}` : `${minutes}:${pad(seconds % 60)}`
}

class AppList extends LitElement {
    static properties = {
        apps: { state: true },
        error: { state: true },
    }

    static styles = [
        controls,
        css`
        :host {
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

        h1 {
            flex: 1;
            margin: 0;
            font-size: 20px;
        }

        section {
            display: flex;
            flex-direction: column;
            gap: 12px;
            padding: 16px;
            border: 1px solid var(--border);
            border-radius: 16px;
            background: var(--surface);
        }

        section.open {
            border-color: var(--accent);
        }

        h2 {
            display: flex;
            justify-content: space-between;
            margin: 0;
            font-size: 20px;
            overflow-wrap: anywhere;
        }

        time {
            font-variant-numeric: tabular-nums;
        }

        .closed {
            color: var(--muted);
            font-weight: 400;
        }

        /* Big enough to hit with a thumb without looking twice. */
        section button {
            flex: 1;
            min-height: 72px;
            font-size: 20px;
            touch-action: manipulation;
        }

        .buttons {
            display: flex;
            gap: 12px;
        }

        [role='alert'] {
            margin: 0;
            color: var(--critical);
        }
        `,
    ]

    constructor() {
        super()
        this.apps = []
        this.error = ''
        this.load = this.load.bind(this)
    }

    connectedCallback() {
        super.connectedCallback()
        this.load()
        this.timer = setInterval(() => document.hidden || this.load(), refreshEvery)
        // Back from another app the countdown is right at once.
        document.addEventListener('visibilitychange', this.load)
    }

    disconnectedCallback() {
        clearInterval(this.timer)
        document.removeEventListener('visibilitychange', this.load)
        super.disconnectedCallback()
    }

    async load() {
        await this.ask(async () => {
            this.apps = await call('GET', 'apps')
        })
    }

    async change(app, action) {
        await this.ask(() => call('POST', `apps/${app.name}/${action}`))
        await this.load()
    }

    async logOut() {
        await this.ask(() => call('POST', 'logout'))
        this.dispatchEvent(new CustomEvent('logout'))
    }

    async ask(request) {
        try {
            await request()
            this.error = ''
        } catch (error) {
            if (error.status === 401) {
                this.dispatchEvent(new CustomEvent('logout'))
                return
            }
            this.error = `Cannot reach OnePeek: ${error.message}`
        }
    }

    render() {
        return html`
            <header>
                <img src="logo.svg" alt="" width="40" height="40" />
                <h1>OnePeek</h1>
                <a class="button" href="#settings" aria-label="Security">
                    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
                        <rect x="5" y="11" width="14" height="9" rx="2" />
                        <path d="M8 11V8a4 4 0 0 1 8 0v3" />
                    </svg>
                </a>
                <button @click=${this.logOut}>Log out</button>
            </header>
            ${this.error ? html`<p role="alert">${this.error}</p>` : ''} ${this.apps.map((app) => this.renderApp(app))}
        `
    }

    renderApp(app) {
        return html`
            <section class=${app.left ? 'open' : ''}>
                <h2>
                    ${app.name}
                    ${app.left ? html`<time>${clock(app.left)}</time>` : html`<span class="closed">closed</span>`}
                </h2>
                <div class="buttons">
                    <button class="primary" @click=${() => this.change(app, 'open')}>${app.left ? 'Restart' : 'Open'}</button>
                    ${app.left ? html`<button @click=${() => this.change(app, 'close')}>Close now</button>` : ''}
                </div>
            </section>
        `
    }
}

customElements.define('app-list', AppList)
