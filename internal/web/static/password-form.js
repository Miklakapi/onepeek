import { LitElement, html } from './lit-core.min.js'
import { call } from './api.js'
import { emit, reason } from './events.js'

class PasswordForm extends LitElement {
    static properties = {
        error: { state: true },
        changed: { state: true },
    }

    constructor() {
        super()
        this.error = ''
        this.changed = false
    }

    // Password managers do not fill fields inside a shadow root.
    createRenderRoot() {
        return this
    }

    async submit(event) {
        event.preventDefault()
        const form = event.target
        const { password, newPassword, repeat } = Object.fromEntries(new FormData(form))
        this.changed = false

        if (newPassword !== repeat) {
            this.error = 'The passwords differ'
            return
        }

        try {
            await call('PUT', 'password', { password, newPassword })
        } catch (error) {
            this.error = error.status === 403 ? 'Wrong password' : reason(this, error)
            return
        }

        this.error = ''
        this.changed = true
        form.reset()
        emit(this, 'others-logged-out')
    }

    render() {
        return html`
            <form @submit=${this.submit}>
                ${this.renderField('password', 'Current password', 'current-password')}
                ${this.renderField('newPassword', 'New password', 'new-password')}
                ${this.renderField('repeat', 'Repeat the new password', 'new-password')}
                <button>Change password</button>
            </form>
            ${this.error ? html`<p role="alert">${this.error}</p>` : ''}
            ${this.changed ? html`<p role="status">Password changed, other devices are logged out.</p>` : ''}
        `
    }

    renderField(name, label, autocomplete) {
        return html`<input name=${name} type="password" placeholder=${label} autocomplete=${autocomplete} required aria-label=${label} />`
    }
}

customElements.define('password-form', PasswordForm)
