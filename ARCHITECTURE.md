# Architecture

This document covers the internal layout, behavior, and operational details of `go-raspbibi`.

## Package Layout

Each subcommand has a thin Cobra command constructor in `cmd/raspbibi` (`package main`), registered on the root command in `cmd/raspbibi/main.go`. Core logic lives under `internal/`.

| Entry point | Package | Subcommand(s) |
| --- | --- | --- |
| `cmd/raspbibi/main.go` | `main` | Root Cobra command, hook dispatch, config loading, signal handling |
| `cmd/raspbibi/config.go` | `main` | TOML configuration decoding and defaults |
| `cmd/raspbibi/transmission.go` | `internal/transmission`, `internal/rules` | `route`, `prune` |
| `cmd/raspbibi/chown.go` | `internal/chown` | `chown` |
| `cmd/raspbibi/mover.go` | `internal/mover`, `internal/rules` | `mover` |
| `cmd/raspbibi/smart.go` | `internal/smart` | `smart` |

When invoked with no arguments and `TR_APP_VERSION` is set, `cmd/raspbibi/main.go` implicitly selects `route` so the binary can serve directly as Transmission's torrent-added hook. Global `SIGINT` and `SIGTERM` handlers cancel the root context for graceful shutdown.

## Configuration

All commands load `/etc/raspbibi/config.toml` through `loadConfig` in `cmd/raspbibi/config.go`:

- Decoding uses `github.com/pelletier/go-toml/v2` with `DisallowUnknownFields()`.
- A missing file falls back to built-in defaults without error.
- Duration fields use `configDuration` (`time.ParseDuration`).
- CLI flags override TOML values for that invocation.
- Keep `contrib/config.example.toml` synchronized with `cmd/raspbibi/config.go`.

Transmission RPC credentials are intentionally excluded from TOML and read from environment variables:

- `TRANSMISSION_RPC_URL` (defaults to `http://127.0.0.1:9091/transmission/rpc`)
- `TRANSMISSION_RPC_USERNAME`
- `TRANSMISSION_RPC_PASSWORD`

Authenticated RPC requires HTTPS outside loopback.

## Transmission

### Hook Setup

For Transmission 4.1.0 beta2, stop the daemon and merge these fields into its active `settings.json`:

```json
{
  "rpc-enabled": true,
  "script-torrent-added-enabled": true,
  "script-torrent-added-filename": "/usr/local/bin/raspbibi"
}
```

For remote or authenticated RPC, store variables in `/etc/raspbibi/transmission.env` (root-owned, mode `0600`) and reference it from `sudo systemctl edit transmission-daemon`:

```ini
[Service]
EnvironmentFile=/etc/raspbibi/transmission.env
```

Mount media filesystems and create writable destination directories before starting Transmission.

### Routing (`internal/transmission`)

Rules live in `internal/rules/rules.go` and require rebuilding to change. Both `route` and `mover` reuse this shared matching engine.

| Priority | Torrent and file match | Destination |
| --- | --- | --- |
| 1 | Name starts with `Plus.belle.la.vie.encore.plus.belle.S03E` followed by a three-digit episode and contains a supported video file | `/mnt/sdb/mylen/Plus.belle.la.vie.encore.plus.belle/s03` |
| 2 | Name contains a series marker such as `S01E02`, `S02`, or `1x02` and contains a supported video file | `/mnt/sda/series` |
| 3 | Name contains a year such as `1999` or `2024` and contains a supported video file | `/mnt/sdb/movies-hd` |
| 4 | Contains a supported ebook file and no supported video file | `/mnt/sda/ebooks` |

| File type | Supported extensions (case-insensitive) |
| --- | --- |
| Video | `.avi`, `.flv`, `.m2ts`, `.m4v`, `.mkv`, `.mov`, `.mp4`, `.mpeg`, `.mpg`, `.webm`, `.wmv` |
| Ebook | `.epub`, `.pdf`, `.mobi`, `.azw`, `.azw3`, `.fb2`, `.djvu` |

Behavior:

- Video rules evaluate in order and use the first match. An empty destination keeps the torrent in place.
- Mixed torrents (both video and ebook files) follow a matching video rule, or remain in place if none matches.
- All files in a qualifying torrent move together.
- The hook runs once metadata is available and checks the current download directory before skipping an already-placed torrent.
- Relocation moves partial data immediately; active torrents resume afterward.
- `Requested relocation` means Transmission accepted the RPC request. Check Transmission before retrying after a timeout.
- `--dry-run` performs a read-only RPC lookup using `TR_TORRENT_NAME` and `TR_TORRENT_HASH` to preview the destination.

### Pruning (`internal/transmission`)

`prune` removes completed torrent entries after 10 days (864,000 seconds) of cumulative seeding while leaving downloaded files on disk. Transmission's own ratio and idle limits can pause a torrent before it reaches this threshold.

## Ownership (`internal/chown`)

`chown` applies shared ownership and permissions so Jellyfin can read media and delete entries from writable parent directories while Transmission continues writing active downloads:

- Default ownership is `jellyfin:jellyfin` (configurable via `[chown]`).
- When the target user is `jellyfin`, regular `.part` files are assigned to `debian-transmission` via `ResolvePartialUID` so Transmission can rename them on completion. Keep `"rename-partial-files": true` in Transmission's `settings.json` for mixed trees.
- For a dedicated incomplete directory, run `chown --path /path/to/incomplete --user debian-transmission` separately and exclude it from the Jellyfin sweep.
- Files receive owner/group read-write access; directories also receive search access and setgid so new entries inherit the group.
- Transmission should belong to the `jellyfin` group (e.g., `SupplementaryGroups=jellyfin` in its systemd override).
- Set `"umask": "002"` in Transmission's `settings.json` and `UMask=0002` in Jellyfin's service if it creates shared files.

## Mover (`internal/mover`)

- Recursively finds supported video files (the same case-insensitive extension list used by `route` in `internal/rules`) while skipping files that match non-movie rules (such as `series` or `plus-belle-la-vie`).
- Moves matching files directly into the destination directory and sanitizes names (e.g., `Movie Name (2024).mkv` → `Movie.Name.2024.mkv`).
- Supports `sampling` (default) and `full` checksum algorithms via `algo`.
- Destination must live outside the source tree.
- On collision: removes duplicate source files after byte-for-byte verification, overwrites the destination when contents differ, and leaves both files intact if comparison fails.

## SMART (`internal/smart`)

- Accepts direct `/dev/<name>` device paths in `smart.devices` (defaults to `/dev/sda`, `/dev/sdb`).
- Reads model and capacity from `/sys/class/block/<name>` (512-byte sectors).
- Runs `smartctl -a -j <device>` with a per-disk timeout (`smart.timeout`, default `10s`).
- Treats non-zero `smartctl` exit codes as potentially carrying valid health data because `smartctl` uses a bitmask exit status.

## Permissions & Scheduling

| Command | Typical privilege |
| --- | --- |
| `chown` | Root to modify owners; read access only for dry runs |
| `smart` | Root (access to block devices and SMART commands) |
| `route`, `prune` | Transmission RPC access (hook runs as Transmission service account) |
| `mover` | Read access on source, write access on affected directories |

Recommended staggered daily cron jobs (use absolute paths and supply RPC env vars for `prune`):

```cron
0 3 * * * /usr/local/bin/raspbibi prune
0 4 * * * /usr/local/bin/raspbibi chown
```

## Build & Release

Binaries are compiled with `CGO_ENABLED=0` and `-tags osusergo` (pure-Go user/group lookups) targeting Go 1.26+. Common tasks are defined in `mise.toml`.

GitHub Actions (`.github/workflows/build-release.yml`) runs tests on every push and PR, and builds/publishes `linux/amd64`, `linux/arm64`, and `linux/armv7` binaries with `SHA256SUMS` when pushing `v*` tags.
