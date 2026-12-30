package config

import (
	"time"

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/weblogin"
)

type Config struct {
	Listen   string      `yaml:"listen"`   // Default :8080.
	Database string      `yaml:"database"` // SQLite file. Default /data/onepeek.db.
	Apps     []AppConfig `yaml:"apps"`     // One button for each. Required.
	Log      LogConfig   `yaml:"log"`

	Login weblogin.Config `yaml:",inline"` // login_attempts, block_for and trusted_proxies.
}

type AppConfig struct {
	Name    string        `yaml:"name"`     // Lowercase letters, digits, "-" and "_".
	OpenFor time.Duration `yaml:"open_for"` // Time left after a click and after each request. Default 60s.
	MaxOpen time.Duration `yaml:"max_open"` // Longest time open after a click. Default 2m30s.
}

// Only Loki is filtered by the level. The container log gets everything.
type LogConfig struct {
	Level string           `yaml:"level"` // debug, info, warn or error. Default info.
	Loki  *lokislog.Config `yaml:"loki"`  // Missing means logs stay in the container.
}
