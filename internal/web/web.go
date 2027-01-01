// Package web answers the page with the buttons and the reverse proxy that asks who may pass.
package web

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/onepeek/internal/config"
	"github.com/Miklakapi/onepeek/internal/gate"
	"github.com/Miklakapi/onepeek/internal/store"
)

// No request needs more.
const maxBody = 1 << 16

//go:embed static
var static embed.FS

type server struct {
	gate  *gate.Gate
	store store.Store
	login weblogin.Web
}

// New serves the page to anybody, but opens and closes the apps only for who is logged in. The proxy asks without a login.
func New(cfg config.Config, db store.Store, apps *gate.Gate) (http.Handler, error) {
	sessions, err := weblogin.NewSQLite(db.DB())
	if err != nil {
		return nil, err
	}
	a := accounts{db}
	login, err := weblogin.NewWeb("onepeek", weblogin.New(sessions, a, weblogin.Lifetimes{}), cfg.Login)
	if err != nil {
		return nil, err
	}

	s := server{gate: apps, store: db, login: login}

	// The directory is embedded, so it cannot be missing.
	files, _ := fs.Sub(static, "static")

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	login.Routes(mux)
	login.DeviceRoutes(mux)
	login.TOTPRoutes(mux)
	login.SetUpRoutes(mux, a)

	require := func(next http.HandlerFunc) http.HandlerFunc {
		return login.Require(func(w http.ResponseWriter, r *http.Request, _ weblogin.Session) { next(w, r) })
	}
	mux.HandleFunc("GET /api/apps", require(s.apps))
	mux.HandleFunc("POST /api/apps/{name}/open", require(change(apps.Open)))
	mux.HandleFunc("POST /api/apps/{name}/close", require(change(apps.Close)))

	mux.HandleFunc("PUT /api/password", require(s.changePassword))

	mux.HandleFunc("GET /check/{name}", s.check)

	// Other pages cannot make the browser post here.
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

// The page loads nothing from elsewhere, the QR code comes within the answer, and it is not meant to be framed.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}
