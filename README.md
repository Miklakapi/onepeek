<p align="center">
  <img src="docs/images/onepeek-logo.svg" alt="OnePeek — One look, then it's shut." width="360">
</p>

![license](https://img.shields.io/badge/license-MIT-blue)
![docker](https://img.shields.io/badge/runs_in-Docker-green)
![language](https://img.shields.io/badge/language-Go_1.27.5-blue)

A self-hosted gate that opens your private services for a short moment, written in Go.

**OnePeek keeps a service closed until you press a button, and shuts it again when the time is up.**

The main use is a private MCP server that a cloud AI needs to reach once in a while, but it works for anything behind a reverse proxy, such as a simple website. Every service gets its own button and its own times, by default 60 seconds, renewed by each request, and at most 2.5 minutes.

For every request the reverse proxy, for example Caddy, asks OnePeek whether to let it in and then passes the traffic on by itself, so OnePeek never sees your data. Who may knock at all, tokens and logins stay with the proxy and the service. The page with the buttons is meant to stay on your home network and VPN.
