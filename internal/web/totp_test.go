package web

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

// enableTOTP turns the second step on the way the page does.
func (b browser) enableTOTP() {
	b.t.Helper()

	status, answer := b.do("POST", "/api/totp", `{"password": "a long password"}`)
	var given struct{ Secret string }
	if err := json.Unmarshal([]byte(answer), &given); err != nil {
		b.t.Fatalf("new secret: %d %s", status, answer)
	}
	code, err := totp.GenerateCode(given.Secret, time.Now())
	if err != nil {
		b.t.Fatal(err)
	}
	if status, answer := b.do("POST", "/api/totp/enable", `{"code": "`+code+`"}`); status != http.StatusNoContent {
		b.t.Fatalf("enable: %d %s", status, answer)
	}
}

func TestTheSecondStep(t *testing.T) {
	b := start(t)
	b.logIn()
	b.enableTOTP()

	status, answer := b.do("POST", "/api/login", `{"password": "a long password"}`)
	if status != http.StatusUnauthorized || answer != "code required" {
		t.Errorf("login = %d %s", status, answer)
	}

	// The password is enough to turn it off, for a lost phone.
	if status, answer := b.do("DELETE", "/api/totp", `{"password": "a long password"}`); status != http.StatusNoContent {
		t.Errorf("disable = %d %s", status, answer)
	}
	if state := b.expect(http.StatusOK, "GET", "/api/totp"); state != `{"enabled":false}` {
		t.Errorf("state = %s", state)
	}
}
