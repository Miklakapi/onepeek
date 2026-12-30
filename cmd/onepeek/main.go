package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/onepeek/internal/cli"
	"github.com/Miklakapi/onepeek/internal/config"
	"github.com/Miklakapi/onepeek/internal/gate"
	"github.com/Miklakapi/onepeek/internal/store"
	"github.com/Miklakapi/onepeek/internal/version"
	"github.com/Miklakapi/onepeek/internal/web"
	"github.com/Miklakapi/weblogin"
)

const (
	exitError = 1
	exitUsage = 2
)

func main() {
	flags, err := cli.ParseFlags()
	if err != nil {
		printErrorAndExit(err, exitUsage)
	}

	if flags.Version {
		fmt.Println(version.VersionString())
		return
	}

	os.Exit(start(flags))
}

// start does what the flags ask for and returns the exit code.
func start(flags cli.CLI) int {
	closeLogging := setupLogging(flags.ConfigPath)
	defer closeLogging()

	cfg, err := config.Load(flags.ConfigPath)
	if err != nil {
		slog.Error("startup failed", "error", err)
		return exitError
	}

	if flags.ResetPassword || flags.DisableTOTP {
		if err := recoverLogin(cfg, flags); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitError
		}
		return 0
	}

	if err := run(cfg); err != nil {
		slog.Error("run failed", "error", err)
		return exitError
	}

	return 0
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	handler, err := web.New(cfg, db, gate.New(cfg.Apps))
	if err != nil {
		return err
	}

	slog.Info("started", "version", version.VersionString(), "listen", cfg.Listen, "apps", len(cfg.Apps))

	return serve(ctx, cfg.Listen, handler)
}

// recoverLogin takes away what keeps the owner from logging in, as the flags ask.
func recoverLogin(cfg config.Config, flags cli.CLI) error {
	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	if flags.ResetPassword {
		if err := db.ResetPassword(); err != nil {
			return err
		}
		fmt.Println("There is no password now. Open OnePeek to set a new one.")
	}

	if flags.DisableTOTP {
		if err := disableTOTP(db); err != nil {
			return err
		}
		fmt.Println("OnePeek asks for no code at login now.")
	}

	return nil
}

func disableTOTP(db store.Store) error {
	logins, err := weblogin.NewSQLite(db.DB())
	if err != nil {
		return err
	}

	return logins.DeleteTOTP(context.Background(), web.Owner)
}

// serve answers until the context ends, and lets the requests in progress finish.
func serve(ctx context.Context, address string, handler http.Handler) error {
	// Requests are tiny, a slow one is not allowed to hold a connection.
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return server.Shutdown(deadline)
}

// The returned function sends the logs that still wait for Loki.
func setupLogging(configPath string) (closeLogging func()) {
	handlers := []slog.Handler{slog.NewTextHandler(os.Stderr, nil)}
	closeLogging = func() {}

	var lokiErr error
	if log := config.Log(configPath); log.Loki != nil {
		var level slog.Level
		_ = level.UnmarshalText([]byte(log.Level)) // Log returns only known levels.

		loki, err := lokislog.New(*log.Loki, "onepeek", level)
		if err == nil {
			handlers = append(handlers, loki)
			closeLogging = loki.Close
		}
		lokiErr = err
	}

	slog.SetDefault(slog.New(slog.NewMultiHandler(handlers...)))

	if lokiErr != nil {
		slog.Error("logs are not sent to Loki", "error", lokiErr)
	}

	return closeLogging
}

func printErrorAndExit(err error, code int) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(code)
}
