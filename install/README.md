# Docxer Installer

Cross-platform installer scripts for [Docxer](https://github.com/neowspack/docxer). Installs
all 5 binaries (`crawl`, `index`, `ctl`, `serve`, `mcp`) system-wide.

## Quick Install

### Linux / macOS (bash)

```sh
curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh
```

With options:

```sh
# Custom prefix
curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh -s -- --prefix /opt/docxer

# Build from Go source (requires Go)
curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh -s -- --from-source

# Pin a specific version
curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh -s -- --version v1.0.0

# Uninstall
curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh -s -- --uninstall
```

### Windows (PowerShell)

```powershell
powershell -c "iwr -useb https://raw.githubusercontent.com/neowspack/docxer/main/install/install.ps1 | iex"
```

With options:

```powershell
# Custom prefix
powershell -c "iwr -useb https://raw.githubusercontent.com/neowspack/docxer/main/install/install.ps1 | iex" -Args "-Prefix C:\tools\docxer"

# Build from Go source
powershell -c "iwr -useb https://raw.githubusercontent.com/neowspack/docxer/main/install/install.ps1 | iex" -Args "-FromSource"

# Uninstall
powershell -c "iwr -useb https://raw.githubusercontent.com/neowspack/docxer/main/install/install.ps1 | iex" -Args "-Uninstall"
```

## Manual Build

If you have Go installed:

```sh
go install github.com/neowspack/docxer/cmd/...@latest
```

Or from a local clone:

```sh
git clone https://github.com/neowspack/docxer.git
cd docxer
make build
```

Binaries are placed in `./bin/`. Copy them anywhere on your `PATH`.

## Configuration

Default config location: `$HOME/.config/docxer/config.json` (or `%APPDATA%\docxer\config.json` on Windows).

```json
{
  "data_dir": "/home/user/.local/share/docxer",
  "cache_size": 10,
  "ai": {
    "base_url": "https://opencode.ai/zen/v1/chat/completions",
    "model": "mimo-v2.5-free",
    "api_key": "public",
    "max_retries": 3,
    "batch_size": 5
  },
  "serve": {
    "host": "0.0.0.0",
    "port": 8080
  }
}
```

Default sites are imported from `sites.json` in the same directory. All settings
can be overridden via environment variables (see `core/config/config.go`).

## Running as a Daemon

### Linux (systemd)

The installer creates `/etc/systemd/system/docxer.service` automatically.

```sh
sudo systemctl start docxer
sudo systemctl enable docxer   # start at boot
sudo systemctl status docxer
```

### Windows (Scheduled Task)

The installer may optionally create a scheduled task that starts `serve.exe`
at user logon. Manage it via Task Scheduler or PowerShell:

```powershell
Start-ScheduledTask -TaskName "DocxerServe"
Stop-ScheduledTask  -TaskName "DocxerServe"
```

### macOS (launchd)

For macOS, create a LaunchAgent plist manually:

```sh
cat > ~/Library/LaunchAgents/com.docxer.serve.plist << PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.docxer.serve</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/docxer/serve</string>
        <string>--config</string>
        <string>$HOME/.config/docxer/config.json</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
</dict>
</plist>
PLIST
launchctl load ~/Library/LaunchAgents/com.docxer.serve.plist
```

## Files Installed

| Path | Description |
|---|---|
| `/usr/local/bin/docxer/{crawl,index,ctl,serve,mcp}` | Binaries |
| `/usr/local/bin/{crawl,index,ctl,serve,mcp}` | Symlinks |
| `$HOME/.config/docxer/config.json` | Server configuration |
| `$HOME/.config/docxer/sites.json` | Default site definitions |
| `/etc/systemd/system/docxer.service` | systemd unit (Linux only) |
| `$env:LOCALAPPDATA\docxer\*.exe` | Binaries (Windows) |
| `%APPDATA%\docxer\config.json` | Configuration (Windows) |
| `%APPDATA%\docxer\sites.json` | Site definitions (Windows) |

## Uninstall

```sh
# Linux / macOS
curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh -s -- --uninstall

# Windows
powershell -c "iwr -useb https://raw.githubusercontent.com/neowspack/docxer/main/install/install.ps1 | iex" -Args "-Uninstall"
```

Or run the script locally: `./install/install.sh --uninstall`.
