package web

import (
	"net/http"
	"testing"
)

func (b browser) status(method, path, body string) int {
	b.t.Helper()
	status, _ := b.do(method, path, body)
	return status
}

func TestChangingThePassword(t *testing.T) {
	b := start(t)
	b.logIn()

	tests := []struct {
		body   string
		status int
	}{
		{`{"password": "wrong password", "newPassword": "another password"}`, http.StatusForbidden},
		{`{"password": "a long password", "newPassword": "short"}`, http.StatusBadRequest},
		{`{"password": "a long password", "newPassword": "another password"}`, http.StatusNoContent},
	}
	for _, test := range tests {
		if status := b.status("PUT", "/api/password", test.body); status != test.status {
			t.Errorf("%s = %d, want %d", test.body, status, test.status)
		}
	}

	// This browser stays in, only the new password lets in from now on.
	b.expect(http.StatusOK, "GET", "/api/apps")
	if status := b.status("POST", "/api/login", `{"password": "a long password"}`); status != http.StatusUnauthorized {
		t.Errorf("old password: %d", status)
	}
	if status := b.status("POST", "/api/login", `{"password": "another password"}`); status >= 300 {
		t.Errorf("new password: %d", status)
	}
}

func TestSettingsNeedALogin(t *testing.T) {
	b := start(t)

	b.expect(http.StatusUnauthorized, "PUT", "/api/password")
	b.expect(http.StatusUnauthorized, "GET", "/api/sessions")
	b.expect(http.StatusUnauthorized, "GET", "/api/totp")
}
