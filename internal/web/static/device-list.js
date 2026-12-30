import { LitElement, html } from './lit-core.min.js'
import { call } from './api.js'
import { deviceName } from './device-name.js'
import { reason } from './events.js'

class DeviceList extends LitElement {
    static properties = {
        devices: { state: true },
        error: { state: true },
    }

    constructor() {
        super()
        this.devices = []
        this.error = ''
    }

    createRenderRoot() {
        return this
    }

    connectedCallback() {
        super.connectedCallback()
        this.load()
    }

    async load() {
        try {
            this.devices = await call('GET', 'sessions')
        } catch (error) {
            this.error = reason(this, error)
        }
    }

    async logOut(path, question) {
        if (!confirm(question)) {
            return
        }

        try {
            await call('DELETE', path)
            this.error = ''
        } catch (error) {
            this.error = reason(this, error)
        }
        await this.load()
    }

    render() {
        return html`
            ${this.error ? html`<p role="alert">${this.error}</p>` : ''}
            <ul>
                ${this.devices.map((device) => this.renderDevice(device))}
            </ul>
            ${this.devices.length > 1
                ? html`<button @click=${() => this.logOut('sessions', 'Log out every device except this one?')}>
                      Log out all others
                  </button>`
                : ''}
        `
    }

    renderDevice({ id, userAgent, address, refreshed, current }) {
        const name = deviceName(userAgent)

        return html`
            <li>
                <div>
                    ${name}<br />
                    <small>${address}, ${new Date(refreshed).toLocaleString()}</small>
                </div>
                ${current
                    ? html`<small>this device</small>`
                    : html`<button @click=${() => this.logOut(`sessions/${id}`, `Log out ${name}?`)}>Log out</button>`}
            </li>
        `
    }
}

customElements.define('device-list', DeviceList)
