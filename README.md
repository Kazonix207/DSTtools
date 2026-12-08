# dstt — Don't Starve Together Tools

A small command-line tool that converts a **Don't Starve Together** world between **offline** and **online** mode, while keeping your save and character.

Supports `Master` and `Caves` shards. Works on Windows, Linux and macOS.

## Install / نصب

### Option 1: clone and install (builds from source, needs [Go](https://go.dev/dl/))

**Windows (PowerShell):**
```powershell
git clone https://github.com/Kazonix207/DSTtools.git
cd DSTtools
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

**Linux / macOS:**
```sh
git clone https://github.com/Kazonix207/DSTtools.git
cd DSTtools
sh install.sh
```

Then open a **new terminal** and run `dstt help` from anywhere.

### Option 2: no clone, no Go (downloads the release binary)

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/Kazonix207/DSTtools/main/install.ps1 | iex
```

**Linux / macOS:**
```sh
curl -fsSL https://raw.githubusercontent.com/Kazonix207/DSTtools/main/install.sh | sh
```

### Option 3: with Go only

```
go install github.com/Kazonix207/DSTtools@latest
```
(this installs a binary named `DSTtools`; use Option 1 or 2 to get the `dstt` command. Make sure `$(go env GOPATH)/bin` is in your `PATH`)

The installer puts `dstt` in `%LOCALAPPDATA%\dstt` (Windows) or `~/.local/bin` (Linux/macOS) and adds it to your `PATH`. Set `DSTT_INSTALL_DIR` to choose another folder.

The tool updates itself from GitHub. If GitHub is unreachable it only shows a yellow warning and keeps working.

### Uninstall / حدف

From the cloned repo:

```powershell
# Windows
powershell -ExecutionPolicy Bypass -File .\uninstall.ps1
```
```sh
# Linux / macOS
sh uninstall.sh
```

Or without the repo:

```powershell
irm https://raw.githubusercontent.com/Kazonix207/DSTtools/main/uninstall.ps1 | iex
```
```sh
curl -fsSL https://raw.githubusercontent.com/Kazonix207/DSTtools/main/uninstall.sh | sh
```

This removes the `dstt` binary (and its PATH entry when the install folder ends up empty). Your worlds and the `*_backup_*` folders created by dstt are **not** deleted. If you used `go install`, delete `dstt` from `$(go env GOPATH)/bin`.

## Usage / استفاده

```
dstt convert online              # offline world -> online world
dstt convert offline             # online world  -> offline world
dstt convert online --dry-run    # preview only, nothing is changed
dstt version
dstt help
```

### Steps (convert online)

1. **Close the game.** Make a manual backup of your world as well (dstt also makes an automatic one).
2. In game, create a **new online world** with the **same character** you used in the offline world, let it save once, then exit.
3. Run `dstt convert online`.
4. Enter the offline world folder name (game: *Manage World → Open World Folder*), e.g. `Cluster_1`.
5. Enter the new online world folder name, e.g. `Cluster_2`.
6. Start the game and load the converted world.

`dstt convert offline` works the same way, but the second world you create must be an **offline** one.

### What it changes

- `cluster.ini`: `lan_only_cluster` and `offline_cluster` (`false` = online, `true` = offline)
- `<Shard>/save/shardindex`: `online_mode`
- `<Shard>/save/session/<id>/<folder>`: renames the player save folder to match the reference world

An automatic backup `<world>_backup_<date>` is created in the same account folder before any change.

## Build / ساخت

```
go mod tidy
go build -o dstt .
```

Releases are built by GitHub Actions when you push a tag: `git tag v1.0.0 && git push origin v1.0.0`.

## License

MIT — see [LICENSE](LICENSE). Contributions and pull requests are welcome.

## Disclaimer

Not affiliated with Klei. Use at your own risk and keep backups.
