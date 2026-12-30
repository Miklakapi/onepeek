package web

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
)

type appStatus struct {
	Name string `json:"name"`
	Left int    `json:"left"` // Seconds, 0 means closed.
}

func (s server) apps(w http.ResponseWriter, _ *http.Request) {
	statuses := s.gate.Statuses()
	apps := make([]appStatus, 0, len(statuses))
	for _, status := range statuses {
		// Rounded up, so an open app never shows 0.
		apps = append(apps, appStatus{Name: status.Name, Left: int(math.Ceil(status.Left.Seconds()))})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apps)
}

// change opens or closes the app of the path.
func change(do func(name string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// The only error is an unknown app.
		if err := do(r.PathValue("name")); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// check is what the proxy asks before it passes a request on. It refuses with 403,
// as 401 would make an MCP client look for a way to log in.
func (s server) check(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !s.gate.Pass(name) {
		// The proxy hands this to the client, so an assistant knows what to ask for.
		http.Error(w, fmt.Sprintf("OnePeek: %q is closed, ask its owner to open it", name), http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
