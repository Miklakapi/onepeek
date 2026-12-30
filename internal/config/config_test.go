package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const oneApp = "apps:\n  - name: affine\n"

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "onepeek.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(write(t, oneApp))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":8080" || cfg.Database != "/data/onepeek.db" || cfg.Log.Level != "info" || cfg.Log.Loki != nil {
		t.Errorf("defaults = %+v", cfg)
	}

	app := cfg.Apps[0]
	if app.OpenFor != time.Minute || app.MaxOpen != 150*time.Second {
		t.Errorf("app defaults = %+v", app)
	}
}

func TestTheFileHasToBeThere(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("a missing file was accepted")
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		content string
		valid   bool
	}{
		{oneApp, true},
		{"", false},
		{"apps: []\n", false},
		{oneApp + "  - name: blog\n", true},
		{oneApp + "  - name: affine\n", false},
		{oneApp + "listn: \":9000\"\n", false},
		{"apps:\n  - open_for: 1m\n", false},
		{"apps:\n  - name: My App\n", false},
		{"apps:\n  - name: a/b\n", false},
		{oneApp + "    open_for: 30m\n    max_open: 60m\n", true},
		{oneApp + "    open_for: 30s\n    max_open: 30s\n", true},
		{oneApp + "    open_for: 30m\n", false},
		{oneApp + "    open_for: 60\n", false},
		{oneApp + "    open_for: -1m\n", false},
		{oneApp + "    max_open: 10s\n", false},
		{oneApp + "login_attempts: -2\n", false},
		{oneApp + "trusted_proxies: [caddy]\n", false},
		{oneApp + "log:\n  level: loud\n", false},
		{oneApp + "log:\n  loki:\n    url: https://loki.example/loki/api/v1/push\n", true},
		{oneApp + "log:\n  loki: {}\n", false},
	}

	for _, test := range tests {
		if _, err := Load(write(t, test.content)); (err == nil) != test.valid {
			t.Errorf("%q: valid = %v, error: %v", test.content, test.valid, err)
		}
	}
}

func TestLogSurvivesMistakesElsewhere(t *testing.T) {
	log := Log(write(t, "listn: x\nlog:\n  loki:\n    url: https://loki.example\n"))

	if log.Loki == nil || log.Level != "info" {
		t.Errorf("Log() = %+v", log)
	}
}
