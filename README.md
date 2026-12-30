# go-raspbibi

<p align="center">
  <img width="600" height="600" alt="raspbibi-600-600" src="https://github.com/user-attachments/assets/5a1550d9-a75f-489e-92b3-912c7dc8a073" />
</p>

A single Go CLI binary that automates routine maintenance on a Raspberry Pi media server running Transmission and Jellyfin.

## Concepts

- **`route`** — Transmission torrent-added hook that classifies newly added torrents (series, movies, ebooks) and moves them to the right library directory over RPC.
- **`prune`** — Scheduled cleanup that removes completed torrent entries after 10 days of cumulative seeding while keeping downloaded files on disk.
- **`chown`** — Shared ownership and permission sweep so Jellyfin and Transmission can collaborate on the same media trees.
- **`mover`** — Recursive movie sorter that flattens supported video files into a destination folder with sanitized names and checksum-based deduplication.
- **`smart`** — Quick disk health overview backed by `smartctl` (`smartmontools`) for configured block devices.

## Configuration

All subcommands read `/etc/raspbibi/config.toml` (see [contrib/config.example.toml](contrib/config.example.toml)). Missing files fall back to built-in defaults, and CLI flags take precedence.

```sh
sudo install -d -o root -g root -m 0755 /etc/raspbibi
sudo install -o root -g root -m 0644 contrib/config.example.toml /etc/raspbibi/config.toml
```

Transmission RPC URL and credentials are passed via `TRANSMISSION_RPC_*` environment variables rather than TOML.

## Installation

Go 1.26+ is required. Build with `mise` ([mise.toml](mise.toml)) or directly with `go`:

```sh
# Native
CGO_ENABLED=0 go build -tags osusergo -o bin/raspbibi ./cmd/raspbibi

# Linux ARM64
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags osusergo -o bin/raspbibi-arm64 ./cmd/raspbibi

# Linux ARMv7
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -tags osusergo -o bin/raspbibi-armv7 ./cmd/raspbibi
```

Install the binary (substitute the cross-built artifact if needed):

```sh
sudo install -m 0755 bin/raspbibi /usr/local/bin/raspbibi
```

## Usage

```sh
raspbibi <feature> [options]
```

- Run `raspbibi route --dry-run` with `TR_TORRENT_NAME` and `TR_TORRENT_HASH` to preview routing without moving files.
- Run `raspbibi prune --dry-run`, `raspbibi chown --dry-run`, or `raspbibi mover --dry-run` before applying changes.
- Run `sudo raspbibi smart` to inspect configured disks.

## Documentation

See [ARCHITECTURE.md](ARCHITECTURE.md) for package layout, Transmission hook setup, routing rules, permission requirements, edge-case behavior, cron scheduling, and the release workflow.
