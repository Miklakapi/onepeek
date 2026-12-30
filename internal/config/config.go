package config

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const defaultPath = "/etc/onepeek.yaml"

// The name is a part of the address the proxy asks.
var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Load reads the file at the path, or at the default one when the path is empty.
func Load(path string) (Config, error) {
	var cfg Config

	data, err := read(path)
	if err != nil {
		return cfg, fmt.Errorf("config: %w", err)
	}

	// Unknown fields are errors, so a typo does not silently fall back to a default.
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config: %w", err)
	}

	normalize(&cfg)

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Log returns the log settings of the file, or defaults when they are wrong.
// It ignores other mistakes, so that a broken file can still be reported to Loki.
func Log(path string) LogConfig {
	var cfg Config

	data, err := read(path)
	if err == nil {
		_ = yaml.Unmarshal(data, &cfg)
	}

	normalize(&cfg)

	if validateLog(cfg.Log) != nil {
		return LogConfig{Level: "info"}
	}

	return cfg.Log
}

func read(path string) ([]byte, error) {
	return os.ReadFile(cmp.Or(path, defaultPath))
}

func normalize(cfg *Config) {
	cfg.Listen = cmp.Or(strings.TrimSpace(cfg.Listen), ":8080")
	cfg.Database = cmp.Or(strings.TrimSpace(cfg.Database), "/data/onepeek.db")
	cfg.Log.Level = cmp.Or(strings.ToLower(strings.TrimSpace(cfg.Log.Level)), "info")

	for i := range cfg.Apps {
		app := &cfg.Apps[i]
		app.Name = strings.TrimSpace(app.Name)
		app.OpenFor = cmp.Or(app.OpenFor, time.Minute)
		app.MaxOpen = cmp.Or(app.MaxOpen, 150*time.Second)
	}
}

func validate(cfg Config) error {
	if err := validateApps(cfg.Apps); err != nil {
		return err
	}

	if err := cfg.Login.Validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	return validateLog(cfg.Log)
}

func validateApps(apps []AppConfig) error {
	if len(apps) == 0 {
		return errors.New("config: apps needs at least one app")
	}

	names := map[string]bool{}
	for _, app := range apps {
		if err := validateApp(app); err != nil {
			return err
		}
		if names[app.Name] {
			return fmt.Errorf("config: apps: %s is there twice", app.Name)
		}
		names[app.Name] = true
	}

	return nil
}

func validateApp(app AppConfig) error {
	if !namePattern.MatchString(app.Name) {
		return fmt.Errorf("config: apps: name must be made of lowercase letters, digits, - and _ (got: %q)", app.Name)
	}
	if app.OpenFor < time.Second {
		return fmt.Errorf("config: apps: %s: open_for must be at least 1s (got: %s)", app.Name, app.OpenFor)
	}
	if app.OpenFor > app.MaxOpen {
		return fmt.Errorf("config: apps: %s: open_for (%s) must not be longer than max_open (%s)", app.Name, app.OpenFor, app.MaxOpen)
	}

	return nil
}

func validateLog(log LogConfig) error {
	switch log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: log.level must be one of: debug, info, warn, error (got: %s)", log.Level)
	}

	if log.Loki != nil {
		if err := log.Loki.Validate(); err != nil {
			return fmt.Errorf("config: log.loki.%w", err)
		}
	}

	return nil
}
