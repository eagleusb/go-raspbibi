# go-raspbibi

<p align="center">
  <img width="600" height="600" alt="raspbibi-600-600" src="https://github.com/user-attachments/assets/5a1550d9-a75f-489e-92b3-912c7dc8a073" />
</p>

## Configuration

All commands read `/etc/raspbibi/config.toml`. Install the
[example](config.example.toml) as shown below, or substitute your existing
per-user TOML file. The file is root-owned and readable by service accounts.

```sh
sudo install -d -o root -g root -m 0755 /etc/raspbibi
sudo install -o root -g root -m 0644 config.example.toml /etc/raspbibi/config.toml
```

Omitted settings use built-in defaults. CLI flags take precedence. Use absolute
paths for scheduled jobs. Keep RPC credentials in the [service environment](#rpc).

## Permissions

- `chown` generally needs root to change file owners. A dry run only needs
  access to inspect the target tree.
- `smart` needs access to the block devices and their SMART commands. Typically,
  run it with `sudo`.
- `route` and `prune` need Transmission RPC access. The hook runs as the
  Transmission service account.
- `mover` needs read access to source files and write access to the affected directories.

## Transmission

`raspbibi route` moves newly added torrents via RPC.

### Installation

Go 1.26+. Choose one build.

```sh
# Native
CGO_ENABLED=0 go build -tags osusergo -o bin/raspbibi .

# Linux ARM64
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags osusergo -o bin/raspbibi-arm64 .

# Linux ARMv7
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -tags osusergo -o bin/raspbibi-armv7 .
```

Replace `bin/raspbibi` below if you cross-built.

```sh
sudo install -m 0755 bin/raspbibi /usr/local/bin/raspbibi
```

#### Hook

For Transmission 4.1.0 beta2, stop the daemon and edit its active `settings.json`.

```sh
sudo systemctl stop transmission-daemon
sudoedit /etc/transmission-daemon/settings.json
```

Merge these settings into the file.

```json
{
  "rpc-enabled": true,
  "script-torrent-added-enabled": true,
  "script-torrent-added-filename": "/usr/local/bin/raspbibi"
}
```

- The binary runs as the Transmission service account.
- Mount the media filesystems and create writable destination directories.
- RPC defaults to `http://127.0.0.1:9091/transmission/rpc` without authentication.

#### RPC

Set `TRANSMISSION_RPC_URL` for a remote endpoint. Supply RPC settings as
environment variables for each invocation, including any prune cron job.
For the Transmission service, put the variables in
`/etc/raspbibi/transmission.env` (root-owned, mode `0600`).

```ini
TRANSMISSION_RPC_URL=https://transmission.example.com/transmission/rpc
TRANSMISSION_RPC_USERNAME=your-user
TRANSMISSION_RPC_PASSWORD=your-password
```

- Set the username and original password only when the server requires authentication.
  Authenticated RPC requires HTTPS outside loopback.

#### Startup

For shared media, configure [ownership and permissions](#chown) before starting
Transmission. If you configured an RPC environment file, add it with
`sudo systemctl edit transmission-daemon`.

```ini
[Service]
EnvironmentFile=/etc/raspbibi/transmission.env
```

```sh
sudo systemctl start transmission-daemon
```

### Routing

Edit the [built-in rules](internal/transmission/rules.go) and rebuild to change routing.

| Priority | Torrent and file match | Destination |
| --- | --- | --- |
| 1 | Name starts with `Plus.belle.la.vie.encore.plus.belle.S03E` followed by a three-digit episode and contains a supported video file | `/mnt/sdb/mylen/Plus.belle.la.vie.encore.plus.belle/s03` |
| 2 | Name contains a series marker such as `S01E02`, `S02`, or `1x02` and contains a supported video file | `/mnt/sda/series` |
| 3 | Name contains a year such as `1999` or `2024` and contains a supported video file | `/mnt/sdb/movies-hd` |
| 4 | Contains a supported ebook file and no supported video file | `/mnt/sda/ebooks` |

| File type | Supported extensions, ignoring case |
| --- | --- |
| Video | `.avi`, `.flv`, `.m2ts`, `.m4v`, `.mkv`, `.mov`, `.mp4`, `.mpeg`, `.mpg`, `.webm`, `.wmv` |
| Ebook | `.epub`, `.pdf`, `.mobi`, `.azw`, `.azw3`, `.fb2`, `.djvu` |

Video rules use the first matching name rule. A matching rule with an empty
destination keeps the torrent in place. A torrent containing both video and ebook
files follows a matching video rule, or stays in place if its name matches none.
All files in a qualifying torrent move together. Put exceptions before general
rules and use absolute destinations.

### Preview

```sh
TR_TORRENT_NAME='Example.Show.S01E02.1080p' \
TR_TORRENT_HASH='<torrent-info-hash>' \
./bin/raspbibi route -dry-run
```

- Dry-run reads the torrent file list over RPC to preview the destination without
  moving data. Use the hash of a torrent available to the configured daemon.
- The hook runs once metadata is available. It checks the final download directory
  before skipping a torrent whose current directory matches the destination.
- Relocation moves partial data immediately. Active torrents resume after the move.
- **Requested relocation** means Transmission accepted the request. Check Transmission
  before retrying after a timeout.
- Set `[route]` `timeout` in TOML or override it with `-timeout`. The default is `30s`.

### Prune

`raspbibi prune` removes completed torrent entries after ten days
(864,000 seconds) of cumulative seeding. It keeps downloaded files in place.
Transmission's ratio and idle limits can pause a torrent before it reaches the
threshold.

```sh
/usr/local/bin/raspbibi prune -dry-run
/usr/local/bin/raspbibi prune -dry-run=false
```

Set the scheduled job's timeout and dry-run mode in `[prune]`.

> daily cron at 03:00

```cron
0 3 * * * /usr/local/bin/raspbibi prune
```

## Chown

Apply shared ownership and permissions to media trees. Jellyfin can read media
and delete entries from writable parent directories.

Set the target in `/etc/raspbibi/config.toml`.

```toml
[chown]
path = "/srv/media"
```

```sh
sudo /usr/local/bin/raspbibi chown -dry-run
```

- Set `user` and `group` in `[chown]` to change the default `jellyfin` ownership.
- With `user = "jellyfin"`, regular `.part` files belong to `debian-transmission` so
  Transmission can rename them on completion. Keep `"rename-partial-files": true`
  in Transmission's `settings.json` for trees that mix active and completed downloads.
- For a dedicated incomplete directory, run
  `sudo /usr/local/bin/raspbibi chown -path /path/to/incomplete -user debian-transmission`
  separately and keep it outside the Jellyfin ownership sweep.
- Files get owner and group read/write access. Directories also get search access
  and setgid so new entries inherit the group.
- Use `-dry-run=false` to apply changes regardless of the configured dry-run mode.
- Give `debian-transmission` access through the `jellyfin` group. If needed, use
  `sudo systemctl edit transmission-daemon` to add `SupplementaryGroups=jellyfin`
  under `[Service]`.
- Set `"umask": "002"` in Transmission's `settings.json` for group-writable
  downloads. If Jellyfin creates shared files, set `UMask=0002` in its service.

Set the `[chown]` target before adding this job to root's crontab.

> daily cron at 04:00

```cron
0 4 * * * /usr/local/bin/raspbibi chown
```

## Mover

```toml
[mover]
src = "/mnt/sda/downloads"
dst = "/mnt/sdb/movies-hd"
```

```sh
raspbibi mover -dry-run
```

- Finds `.mkv` and `.mp4` files recursively, ignoring case and skipping names
  with season markers such as `S01`.
- Moves files directly into the destination and sanitizes names. `Movie Name (2024).mkv`
  becomes `Movie.Name.2024.mkv`.
- Set `algo = "full"` for full-file checksums. The default is `sampling`.
- Keep the destination outside the source tree. On a collision, the mover removes
  a duplicate source after byte-for-byte verification. Differing files overwrite
  the destination. A failed comparison leaves both files in place.
- Use `-dry-run=false` to apply moves regardless of the configured dry-run mode.

## SMART

Install `smartmontools`, then run the command below.

```sh
sudo raspbibi smart
```

The default disks are `/dev/sda` and `/dev/sdb`. Set `devices` and the per-disk
`timeout` in `[smart]`.
