package web

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Miklakapi/weblogin"
	"github.com/pquerna/otp/totp"

	"github.com/Miklakapi/onepeek/internal/store"
)

// enableTOTP turns the second step on behind the back of the page, which cannot do it yet.
func enableTOTP(t *testing.T, db store.Store) {
	t.Helper()
	ctx := context.Background()

	sessions, err := weblogin.NewSQLite(db.DB())
	if err != nil {
		t.Fatal(err)
	}
	auth := weblogin.New(sessions, accounts{db}, weblogin.Lifetimes{})

	key, err := auth.NewTOTP(ctx, Owner, "onepeek", "onepeek")
	if err != nil {
		t.Fatal(err)
	}
	code, err := totp.GenerateCode(key.Secret(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.EnableTOTP(ctx, Owner, code, ""); err != nil {
		t.Fatal(err)
	}
}

func TestTheLoginAsksForTheCode(t *testing.T) {
	b := start(t)
	b.logIn()
	enableTOTP(t, b.db)

	status, answer := b.do("POST", "/api/login", `{"password": "a long password"}`)
	if status != http.StatusUnauthorized || answer != "code required" {
		t.Errorf("login = %d %s", status, answer)
	}
}

func TestThePageCannotTurnTOTPOn(t *testing.T) {
	b := start(t)
	b.logIn()

	if status, _ := b.do("POST", "/api/totp", `{"password": "a long password"}`); status != http.StatusMethodNotAllowed {
		t.Errorf("status = %d", status)
	}
}
