# go-raspbibi

<p align="center">
  <img width="600" height="600" alt="raspbibi-600-600" src="https://github.com/user-attachments/assets/5a1550d9-a75f-489e-92b3-912c7dc8a073" />
</p>

## User configuration

The optional configuration file is `~/.config/raspbibi/config.toml` on Debian.
If `XDG_CONFIG_HOME` is set, the path is
`$XDG_CONFIG_HOME/raspbibi/config.toml`. To start with the built-in defaults,
copy [config.example.toml](config.example.toml) to that location.

```sh
config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/raspbibi"
mkdir -p "$config_dir"
cp config.example.toml "$config_dir/config.toml"
```

If you previously created a JSON configuration, transfer your settings to the
corresponding tables in `config.toml`. Omitted settings use built-in defaults. Command-line flags override file values
where a flag is available. SMART devices are configured as direct paths under
`/dev`, and the SMART timeout applies to each disk. Relative directory settings
are resolved from the working directory. When running via sudo or as a service,
put the configuration in the directory used by that invocation. Transmission
RPC connection settings continue to come from the environment variables below.

## Transmission

`raspbibi route` moves newly added torrents via RPC.

### Build and install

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

#### Enable the hook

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

#### Optional remote RPC

Set `TRANSMISSION_RPC_URL` for a remote endpoint. For a systemd service, put the
variables in `/etc/raspbibi/transmission.env` (root-owned, mode `0600`).

```ini
TRANSMISSION_RPC_URL=https://transmission.example.com/transmission/rpc
TRANSMISSION_RPC_USERNAME=your-user
TRANSMISSION_RPC_PASSWORD=your-password
```

- Set the username and original password only when the server requires authentication.
  Authenticated RPC requires HTTPS outside loopback.

#### Start Transmission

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

### Routing rules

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
  before retrying after a timeout. The default is 30 seconds, adjustable with `-timeout`.

### Prune

`raspbibi prune` removes completed torrent entries after ten days
(864,000 seconds) of cumulative seeding. It keeps downloaded files in place.
Transmission's ratio and idle limits can pause a torrent before it reaches the
threshold.

```sh
/usr/local/bin/raspbibi prune -dry-run
/usr/local/bin/raspbibi prune
```

> daily cron at 03:00

```cron
0 3 * * * /usr/local/bin/raspbibi prune
```

## Chown

Apply shared ownership and permissions to media trees. Jellyfin can read media
and delete entries from writable parent directories.

```sh
sudo /usr/local/bin/raspbibi chown -path /srv/media -dry-run
```

- Defaults are `-path .`, `-user jellyfin`, and `-group jellyfin`.
- With `-user jellyfin`, regular `.part` files belong to `debian-transmission` so
  Transmission can rename them on completion. Keep `"rename-partial-files": true`
  in Transmission's `settings.json` for trees that mix active and completed downloads.
- For a dedicated incomplete directory, run
  `sudo /usr/local/bin/raspbibi chown -path /path/to/incomplete -user debian-transmission`
  separately and keep it outside the Jellyfin ownership sweep.
- Files get owner and group read/write access. Directories also get search access
  and setgid so new entries inherit the group.
- Remove `-dry-run` to apply changes. Runs report changes and errors.
- Give `debian-transmission` access through the `jellyfin` group. If needed, use
  `sudo systemctl edit transmission-daemon` to add `SupplementaryGroups=jellyfin`
  under `[Service]`.
- Set `"umask": "002"` in Transmission's `settings.json` for group-writable
  downloads. If Jellyfin creates shared files, set `UMask=0002` in its service.

> daily cron at 04:00

```cron
0 4 * * * /usr/local/bin/raspbibi chown -path /srv/media
```

## Mover

```sh
raspbibi mover -src /mnt/sda/downloads -dst /mnt/sdb/movies-hd -dry-run
```

- Finds `.mkv` and `.mp4` files recursively, ignoring case and skipping names
  with season markers such as `S01`.
- Moves files directly into the destination and sanitizes names. `Movie Name (2024).mkv`
  becomes `Movie.Name.2024.mkv`.
- Defaults are `-src .`, `-dst /mnt/sdb/movies-hd`, and `-algo sampling`.
  Use `-algo full` for full-file checksums.
- Keep the destination outside the source tree. On a collision, the mover removes
  a duplicate source after byte-for-byte verification. Differing files overwrite
  the destination. A failed comparison leaves both files in place.
- Remove `-dry-run` to apply moves.

## SMART disk health

On Debian, install `smartmontools` and run the overview with permission to
read the drives.

```sh
sudo apt install smartmontools
sudo /usr/local/bin/raspbibi smart
```

By default the report covers `/dev/sda` and `/dev/sdb`. It reads disk presence and
capacity from sysfs and queries each detected disk once with `smartctl` for
health, temperature, power-on hours, and selected ATA error counters when
available. Missing disks and incomplete SMART queries are reported per disk.
The command exits nonzero when the overview is incomplete. Drive health
warnings appear in the report.
