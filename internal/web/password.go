package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Miklakapi/weblogin"
)

func (s server) changePassword(w http.ResponseWriter, r *http.Request) {
	var given struct{ Password, NewPassword string }
	if err := json.NewDecoder(r.Body).Decode(&given); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	// Not 401, the page would take it for an ended session and send the request again.
	check := func() (bool, error) {
		hash, err := s.store.PasswordHash()
		return weblogin.CheckPassword(hash, given.Password), err
	}
	if !s.login.Verify(w, r, http.StatusForbidden, check) {
		return
	}

	hash, err := weblogin.HashPassword(given.NewPassword)
	if errors.Is(err, weblogin.ErrPasswordTooShort) || errors.Is(err, weblogin.ErrPasswordTooLong) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err == nil {
		err = s.store.ChangePassword(hash)
	}
	if err != nil {
		slog.Error("password not changed", "error", err)
		http.Error(w, "password not changed", http.StatusInternalServerError)
		return
	}

	// The new password has ended every session, this browser gets a new one.
	s.login.Start(w, r, Owner)
}
