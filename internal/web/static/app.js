import { LitElement, html } from './lit-core.min.js'
import { request } from './api.js'
import './app-list.js'
import './login-form.js'
import './settings-page.js'

class OnePeekApp extends LitElement {
    static properties = {
        loggedIn: { state: true },
        error: { state: true },
        hash: { state: true },
    }

    constructor() {
        super()
        this.loggedIn = null
        this.error = ''
        this.hash = location.hash
        // The back button of the phone leaves the settings.
        window.addEventListener('hashchange', () => (this.hash = location.hash))
    }

    connectedCallback() {
        super.connectedCallback()
        this.load()
    }

    async load() {
        try {
            const response = await request('api/session')
            this.loggedIn = response.ok
        } catch (error) {
            this.error = `Cannot reach OnePeek: ${error.message}`
        }
    }

    // Light DOM, so the login form inside can be filled by password managers.
    createRenderRoot() {
        return this
    }

    render() {
        if (this.error) {
            return html`<p role="alert">${this.error}</p>`
        }
        if (this.loggedIn === null) {
            return ''
        }

        if (!this.loggedIn) {
            return html`<login-form @login=${this.load}></login-form>`
        }

        return this.hash === '#settings'
            ? html`<settings-page @logout=${this.load}></settings-page>`
            : html`<app-list @logout=${this.load}></app-list>`
    }
}

customElements.define('onepeek-app', OnePeekApp)
