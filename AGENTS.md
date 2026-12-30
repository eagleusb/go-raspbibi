# AGENTS.md — go-raspbibi

## Project layout

- Find subcommand entry points in `cmd/raspbibi/chown.go`, `cmd/raspbibi/mover.go`, `cmd/raspbibi/smart.go`, and
  `cmd/raspbibi/transmission.go`. Their implementations live under `internal/`.
- Load shared settings from `/etc/raspbibi/config.toml` via `cmd/raspbibi/config.go`
  (strict TOML decoding with `DisallowUnknownFields()`, falling back to
  built-in defaults when the file is missing; CLI flags take precedence).
- Keep `contrib/config.example.toml` in sync when config keys or defaults change.
  Update [README.md](README.md) when CLI usage, config, or subcommands change,
  and keep the Transmission hook setup and routing table in
  [ARCHITECTURE.md](ARCHITECTURE.md) in sync with the Go implementation.
- For Transmission 4.1.0 beta2 behavior, consult the upstream
  [RPC specification](https://github.com/transmission/transmission/blob/4.1.0-beta.2/docs/rpc-spec.md),
  [configuration documentation](https://github.com/transmission/transmission/blob/4.1.0-beta.2/docs/Editing-Configuration-Files.md),
  and [hook implementation](https://github.com/transmission/transmission/blob/4.1.0-beta.2/libtransmission/torrent.cc).

## Development commands

- Format Go code with `go fmt ./...`.
- Apply Go fixers with `go fix ./...` when needed.
- Run tests with `CGO_ENABLED=0 go test -tags osusergo ./...`.
- Run static analysis with `CGO_ENABLED=0 go vet -tags osusergo ./...`.
- Use the host and cross-build commands in [Installation](README.md#installation).
