# Configuration

OnePeek reads a YAML file from `/etc/onepeek.yaml`, or another one with `--config`. It needs at least one app. Unknown fields are errors. Restart OnePeek after a change.

```yaml
apps:
  - name: notes
  - name: blog
    open_for: 30m
    max_open: 60m

listen: ":8080"
database: /data/onepeek.db

login_attempts: 5
block_for: 1h
trusted_proxies:
  - 172.16.0.0/12

log:
  level: info
  loki:
    url: https://loki.example:3100/loki/api/v1/push
    basic_auth:
      username: loki
      password: secret
```

## apps

Every app gets a button.

| Option | Description |
|---|---|
| `name` | Required. Lowercase letters, digits, `-` and `_`. The proxy asks `/check/<name>`. |
| `open_for` | How long it stays open after the button or after a request, default `60s`. |
| `max_open` | The longest it stays open after the button, however many requests come, default `2m30s`. It cannot be shorter than `open_for`, so set both for long times. Equal values give a fixed time. |

Pressing the button of an open app starts both times anew. A restart of OnePeek closes everything.

## General

| Option | Description |
|---|---|
| `listen` | Address and port, default `:8080`. |
| `database` | SQLite file with the password and the logins, default `/data/onepeek.db`. |
| `login_attempts` | Wrong passwords before an address is blocked, default `5`. `-1` means no limit. |
| `block_for` | How long the block lasts, default `1h`. A restart ends all blocks. |
| `trusted_proxies` | Addresses or networks of reverse proxies. Without it every visitor has the address of the proxy, and one block stops them all. |

## Login

The first visit sets the password. Until then anybody who reaches the page can set it, so do it right after the installation. A password has 8 to 72 characters.

A login ends after 30 days without use, and after 180 days at the latest. The padlock on the page leads to the logged in devices, the password and the two-step login.

With the two-step login on, every login also asks for a code from an authenticator app. There are no recovery codes.

| Lost | Run |
|---|---|
| Password | `onepeek --reset-password` |
| Phone with the codes | `onepeek --disable-totp` |

With Compose it is `docker compose exec onepeek onepeek --reset-password`.

## log

The container log always gets everything. Every press of a button is logged there as `opened` or `closed` with the app. This section also sends the logs to Grafana Loki, with the labels `job=onepeek` and `host`.

| Option | Description |
|---|---|
| `level` | `debug`, `info`, `warn` or `error`, default `info`. |
| `loki.url` | Push endpoint, `http` or `https`. |
| `loki.timeout` | Time to wait for Loki, default `3s`. |
| `loki.basic_auth` | `username` and `password`. |
| `loki.ca_file` | Certificate of a local CA. |
| `loki.insecure_skip_verify` | `true` accepts any TLS certificate. |
| `loki.labels` | Labels added to `job` and `host`. |
