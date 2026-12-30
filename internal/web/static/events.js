export const emit = (element, name) => element.dispatchEvent(new CustomEvent(name, { bubbles: true, composed: true }))

// reason is what to show for a failed request. An ended session leads to the login instead.
export function reason(element, error) {
    if (error.status === 401) {
        emit(element, 'logout')
    }

    return error.message
}
