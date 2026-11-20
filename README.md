# goKicker

Lightweight personal URL redirect server (`go.kucharczyk.im/<name>` → target URL) backed by [bbolt](https://github.com/etcd-io/bbolt).

## Features

- HTTP redirect server (`302 Found` with `no-store` headers, subpath & query-string forwarding, case-insensitive lookup).
- Local-only gRPC management API (`127.0.0.1:8977` by default) + `kicker` CLI (`add`, `get`, `list`, `delete`).
- Tiny `FROM scratch` container image running as non-root (`UID 65532`) with both `/server` and `/kicker` baked in.

## Running Locally

```bash
go run . --path ./goKicker.db
```

Manage links with the CLI:

```bash
go run ./cmd/cli add calendar "https://calendar.google.com/calendar/u/0"
go run ./cmd/cli list
go run ./cmd/cli get calendar
go run ./cmd/cli delete calendar
```

### Server Flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--path` | `/srv/www/goKicker.db` | Path to bbolt database file |
| `--http_host` | `""` (all interfaces) | Host/IP for HTTP redirect listener |
| `--port_http` | `8976` (or `PORT` env) | Port for HTTP redirect listener |
| `--grpc_host` | `127.0.0.1` | Host/IP for gRPC management listener |
| `--port_grpc` | `8977` | Port for gRPC management listener |

## Deploying with Docker + Caddy

### Docker Compose

```yaml
services:
  gokicker:
    image: git.kucharczyk.im/kuchar/gokicker:latest
    container_name: gokicker
    restart: unless-stopped
    volumes:
      - gokicker_data:/data

volumes:
  gokicker_data:
```

> **Note on bind mounts**: The container runs as `UID/GID 65532`. If using a host bind mount instead of a named volume, ensure the host directory is writable by `65532:65532` (`chown 65532:65532 /path/to/data`).

### Caddyfile

```caddyfile
go.kucharczyk.im {
    reverse_proxy gokicker:8976
}
```

### Managing Links in Docker

Because gRPC binds to `127.0.0.1:8977` inside the container, manage links securely via `docker exec` without exposing the gRPC port:

```bash
docker exec gokicker /kicker add docs "https://docs.google.com/..."
docker exec gokicker /kicker list
docker exec gokicker /kicker delete docs
```

## Development & Tests

```bash
go vet ./...
go test -race -v ./...
```

To regenerate protobuf/gRPC code (Protobuf Edition 2024) in a container without installing `protoc` on your host:

```bash
make -C proto
```

## Gitea Actions CI/CD

- **`.gitea/workflows/ci.yaml`**: Runs `go vet`, `go test -race ./...` (unit + integration), builds binaries, and pushes `git.kucharczyk.im/kuchar/gokicker:latest` on pushes to `master`, tags (`v*`), and weekly on Mondays.
- **`.gitea/workflows/update-deps.yaml`**: Runs weekly (`go get -u ./... && go mod tidy`), verifies tests pass, and opens a PR on `chore/update-deps`.

### Required Gitea Repository Secrets

Configure these in **Settings → Actions → Secrets** (or fall back to the default `GITHUB_TOKEN` if your Gitea instance grants it sufficient permissions):

- `REGISTRY_TOKEN`: Personal Access Token with `write:package` permission (for pushing container images to `git.kucharczyk.im`).
- `DEPS_UPDATE_TOKEN`: Personal Access Token with `write:repository` permission (so PRs created by the weekly dependency-update workflow also trigger CI).
