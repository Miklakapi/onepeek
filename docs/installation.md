# Installation

OnePeek runs as a container behind a reverse proxy, here Caddy. The page needs HTTPS, the login does not work without it.

## OnePeek

Write a [config file](configuration.md), for the start this is enough:

```yaml
apps:
  - name: notes
trusted_proxies:
  - 172.16.0.0/12          # the Docker network of Caddy
```

Start it with this Compose file, with `X.Y.Z` replaced by the newest version from the [releases](https://github.com/Miklakapi/onepeek/releases):

```yaml
services:
  onepeek:
    image: ghcr.io/miklakapi/onepeek:X.Y.Z
    hostname: my-server          # the host label in Loki
    restart: unless-stopped
    volumes:
      - data:/data
      - /path/to/onepeek.yaml:/etc/onepeek.yaml:ro

volumes:
  data:
```

```bash
docker compose up -d
```

Caddy has to share a Docker network with OnePeek.

The container does not run as root: the config file has to be readable by the user `65532`.

## Caddy

In this example `notes` is a service with an MCP server at `/mcp`, used from home as usual, and by a cloud AI assistant from outside only while it is open.

```caddyfile
onepeek.example.com {
	# The page with the buttons: home network and VPN only.
	@outside not remote_ip 192.168.1.0/24 10.8.0.0/24
	abort @outside

	# Only for the proxy, which asks OnePeek directly.
	respond /check/* 404

	reverse_proxy onepeek:8080
}

notes.example.com {
	# The assistant: its addresses, only the MCP path, only while open.
	@assistant {
		path /mcp
		remote_ip 203.0.113.0/24
	}
	handle @assistant {
		forward_auth onepeek:8080 {
			uri /check/notes
			# OnePeek has no use for the token of the service.
			header_up -Authorization
			header_up -Cookie
		}
		reverse_proxy notes:3010
	}

	handle {
		@outside not remote_ip 192.168.1.0/24 10.8.0.0/24
		abort @outside

		reverse_proxy notes:3010
	}
}
```

Replace `203.0.113.0/24` with the addresses your assistant connects from, its provider publishes them. Other people's assistants connect from them too, so the service still has to ask for its own token.

Open the page and set the password right away.

## AI assistant

Press the button in OnePeek first, then add the MCP server `https://notes.example.com/mcp` to your assistant, with the token of the service sent as `Authorization: Bearer`.

While the app is closed, the assistant gets the answer `OnePeek: "notes" is closed, ask its owner to open it`.

## Phone

Open the page and add it to the home screen: on an iPhone with **Share → Add to Home Screen**, on Android in Chrome with **⋮ → Add to Home screen**.

## Update

Put the newest version in the Compose file, then:

```bash
docker compose pull && docker compose up -d
```
