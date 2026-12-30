// Package gate keeps which apps are open. It lives in memory, so a restart closes everything.
package gate

import (
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Miklakapi/onepeek/internal/config"
)

var ErrUnknownApp = errors.New("unknown app")

type Gate struct {
	mu   sync.Mutex
	apps []*app // In the order of the config.
}

type app struct {
	config.AppConfig
	closesAt time.Time
	deadline time.Time // Requests never move closesAt past it.
}

type Status struct {
	Name string
	Left time.Duration // Zero means closed.
}

func New(apps []config.AppConfig) *Gate {
	gate := &Gate{}
	for _, cfg := range apps {
		gate.apps = append(gate.apps, &app{AppConfig: cfg})
	}

	return gate
}

// Open is the click of the button. On an open app it starts the max_open anew.
func (g *Gate) Open(name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	app, err := g.find(name)
	if err != nil {
		return err
	}

	now := time.Now()
	app.deadline = now.Add(app.MaxOpen)
	app.stayOpen(now)

	slog.Info("opened", "app", name)

	return nil
}

func (g *Gate) Close(name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	app, err := g.find(name)
	if err != nil {
		return err
	}

	app.closesAt = time.Time{}

	slog.Info("closed", "app", name)

	return nil
}

// Pass says whether a request may go in, and if so keeps the app open for the next one.
func (g *Gate) Pass(name string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now()
	app, err := g.find(name)
	if err != nil || app.left(now) == 0 {
		return false
	}

	app.stayOpen(now)

	return true
}

func (g *Gate) Statuses() []Status {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now()
	statuses := make([]Status, 0, len(g.apps))
	for _, app := range g.apps {
		statuses = append(statuses, Status{Name: app.Name, Left: app.left(now)})
	}

	return statuses
}

func (g *Gate) find(name string) (*app, error) {
	for _, app := range g.apps {
		if app.Name == name {
			return app, nil
		}
	}

	return nil, ErrUnknownApp
}

func (a *app) left(now time.Time) time.Duration {
	return max(a.closesAt.Sub(now), 0)
}

func (a *app) stayOpen(now time.Time) {
	a.closesAt = now.Add(a.OpenFor)
	if a.closesAt.After(a.deadline) {
		a.closesAt = a.deadline
	}
}
