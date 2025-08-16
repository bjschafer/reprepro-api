# Reprepro API

A minimal HTTP service that exposes a single authenticated endpoint to add Debian packages to a `reprepro` repository.

- Uses `reprepro includedeb` under the hood (see `reprepro.go`).
- Provides a `PUT /upload` endpoint secured with a Bearer token (see `main.go`).
- Ships with packaging and a `systemd` unit via `nfpm` (see `nfpm.yaml` and `deploy/`).

## Features

- __Authenticated uploads__: Bearer token required.
- __Single-purpose__: only supports adding `.deb` files with `includedeb`.
- __Safe process usage__: simple mutex around `reprepro` calls to avoid concurrent invocations.
- __Graceful shutdown__: responds to SIGINT/SIGTERM.

## Requirements

- `reprepro` installed and available in `PATH` on the host running the service.
- A valid `reprepro` repository initialized at `REPREPRO_BASE_DIR`.
- Go toolchain matching the module directive in `go.mod` (currently `go 1.25.0`).
- For packaging: `nfpm` if you want to build the Debian package.

## Configuration

Environment variables (see `main.go`):

- __AUTH_TOKEN__ (required): token that must match the `Authorization: Bearer <token>` header.
- __LISTEN_ADDR__ (optional, default `:8282`): HTTP listen address.
- __REPREPRO_BASE_DIR__ (optional, default `/srv/repo`): base directory of the `reprepro` repo.

Example `systemd` unit (installed by the package) at `deploy/reprepro-api.service`:

```ini
[Service]
Environment=AUTH_TOKEN=your-secret-token
WorkingDirectory=/srv/repo
ExecStart=/usr/local/bin/reprepro-api
User=repo
Group=repo
```

## Running

### From source

```bash
# build binary into ./bin
make build

# run (ensure reprepro is installed and repo exists)
AUTH_TOKEN=your-secret-token \
REPREPRO_BASE_DIR=/srv/repo \
LISTEN_ADDR=":8282" \
./bin/reprepro-api
```

### As a Debian package (via nfpm)

```bash
# Build Linux binary and .deb
make package        # defaults to ARCH from environment (amd64/arm64 helpers provided)
# or cross-arch helpers:
make package-amd64
make package-arm64

# Install resulting .deb (path depends on VERSION/ARCH)
sudo dpkg -i packages/reprepro-api_<VERSION>_<ARCH>.deb

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable --now reprepro-api
```

The package installs:

- Binary to `/usr/local/bin/reprepro-api`
- `systemd` unit to `/etc/systemd/system/reprepro-api.service`
- Post-install/remove scripts from `deploy/package-scripts/`

Adjust `AUTH_TOKEN` in the unit file or via an override (`/etc/systemd/system/reprepro-api.service.d/override.conf`).

## API

### Upload Debian package

- __Method__: `PUT`
- __Path__: `/upload`
- __Auth__: `Authorization: Bearer <AUTH_TOKEN>`
- __Query__: `distribution` (required) — e.g., `trixie`, `bookworm`, etc.
- __Body__: raw `.deb` file as the request body

Example:

```bash
curl -X PUT \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  --data-binary @./my-package_1.0.0_amd64.deb \
  'http://localhost:8282/upload?distribution=trixie'
```

Responses:

- `201 Created` on success
- `400 Bad Request` if `distribution` is missing
- `401 Unauthorized` if token is missing/invalid
- `405 Method Not Allowed` for non-`PUT` methods
- `500 Internal Server Error` on processing errors (e.g., `reprepro` failure)

## Development

- __Lint__: `make lint` (uses `golangci-lint`)
- __Test__: `make test`
- __Build__: `make build`

CI/CD is configured via `.gitlab-ci.yml` to build and package using shared components. Packaging metadata is defined in `nfpm.yaml`.

## File structure

- `main.go`: HTTP server, auth middleware, handler for `/upload`.
- `reprepro.go`: wrapper around the `reprepro includedeb` command.
- `deploy/`: systemd unit and packaging scripts.
- `nfpm.yaml`: nfpm packaging config.
- `Makefile`: build, test, lint, and packaging targets.

## Security notes

- Only HTTPS-terminate in front of this service or run behind a trusted network; it listens in plain HTTP by default.
- Keep `AUTH_TOKEN` secret and rotate periodically.
- Run as a non-root user with access to the repo directory (`repo:repo` in the provided unit).

## Limitations

- Only supports `includedeb` (adding binary packages). No removal, listing, or source packages.
- No built-in health or metrics endpoints.