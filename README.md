<p align="center">
  <img src="docs/images/onepeek-logo.svg" alt="OnePeek — One look, then it's shut." width="360">
</p>

[![license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![docker](https://img.shields.io/badge/runs_in-Docker-green)
![language](https://img.shields.io/badge/language-Go_1.27.5-blue)
![version](https://img.shields.io/github/v/tag/Miklakapi/onepeek)

A self-hosted gate that opens your private services for a short moment, written in Go.

**OnePeek keeps a service closed until you press a button, and shuts it again when the time is up.**

The main use is a private MCP server that a cloud AI needs to reach once in a while, but it works for anything behind a reverse proxy, such as a simple website. Every service gets its own button and its own times, by default 60 seconds, renewed by each request, and at most 2.5 minutes.

For every request the reverse proxy, for example Caddy, asks OnePeek whether to let it in and then passes the traffic on by itself, so OnePeek never sees your data. Who may knock at all, tokens and logins stay with the proxy and the service. The page with the buttons is meant to stay on your home network and VPN.

<p align="center">
  <img src="docs/images/overview.png" alt="The page on a phone, one app open" width="320">
</p>

## Documentation

- [Installation](docs/installation.md)
- [Configuration](docs/configuration.md)

## Features

- A countdown on every button, and "Close now"
- One password, set on the first visit, with a block after failed attempts
- Optional two-step login with codes from an authenticator app (TOTP)
- List of the logged in devices, to log them out
- Layout for phones, which can be added to the home screen
- Logs to Grafana Loki
- One YAML file and one SQLite database

## Good to know

- The button limits when a service can be reached, not what can be read. An assistant can read everything its token allows while it is open, and keeps what it has read.
- The proxy asks only when a request starts. A WebSocket or a download that began in time goes on after closing.

## Technologies

- Go 1.27.5
- SQLite
- Lit, without a build step
