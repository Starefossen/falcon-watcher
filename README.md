# Falcon Watcher

A Go-based macOS daemon and CLI dashboard to observe CrowdStrike Falcon Sensor activity. It monitors CPU/RAM usage and pulls internal stats via `falconctl` to prove whether the sensor is blocking processes or simply observing.

## Features
- **Daemon Mode**: Runs in the background as a root macOS `LaunchDaemon`, polling stats every 5 minutes and writing them to a local SQLite database (`/Library/Application Support/falcon-watcher/falcon_watcher.db`).
- **UI Mode**: A live terminal dashboard updating every 5 seconds.
- **Metrics**: Tracks inspected executions, killed processes, files scanned, events sent, and system extension CPU/RAM usage.

## Prerequisites
- **macOS** with CrowdStrike Falcon installed.
*(Note: No `visudo` configuration is needed because the background service runs natively as a root system daemon).*

## Development
This project uses [mise](https://mise.jdx.dev/) for toolchain and task management.

### Common Commands
- `mise build` - Build the binary
- `mise test` - Run unit tests
- `mise lint` - Run `golangci-lint`
- `mise sec` - Run `gosec` security scanner
- `mise check` - Run tests, linter, and security checks together
- `mise all` - Build and run all checks

## Installation
You can install the binary and load the background `LaunchDaemon` system service in one step:

```bash
mise run install
```

To run the UI dashboard manually (requires sudo to see memory usage):
```bash
sudo falcon-watcher -mode ui
```

**Example Output:**
```text
==========================================
🦅 CrowdStrike Falcon Live Watcher (Go)
⌚ Time: 2026-08-27 09:42:57
==========================================

--- 💻 Resource Usage ---
 %CPU %MEM    RSS COMM
  0.0  0.0      0 /Library/SystemExtensions/.../FalconAgent

--- 📊 Live Statistics ---
Executions Inspected : 18772
Processes Killed     : 0
Files Scanned        : 1222
PR2 Events (1m)      : 184
```

## Querying Data
To query historical data collected by the daemon, use query mode:
```bash
falcon-watcher -mode query -limit 5
```

**Example Output:**
```text
Fetching last 5 records...
[2026-08-27T09:45:35Z] Execs: 20354 | Kills: 0 | Scans: 1432 | PR2: 129
[2026-08-27T09:43:57Z] Execs: 19432 | Kills: 0 | Scans: 1330 | PR2: 291
[2026-08-27T09:42:57Z] Execs: 18772 | Kills: 0 | Scans: 1222 | PR2: 184
```
*(This text format is designed to be easily parseable by other agents and bash scripts).*

You can also query the SQLite database directly:
```bash
sqlite3 "/Library/Application Support/falcon-watcher/falcon_watcher.db" "SELECT * FROM falcon_stats ORDER BY timestamp DESC LIMIT 5;"
```

## Uninstallation
```bash
mise run uninstall
```

## Technical Details & Resource Footprint
**Falcon Watcher Daemon (This Tool)**
- **CPU:** Uses `0.0%` CPU while sleeping. It takes roughly `0.01s` of compute time every 5 minutes to poll and record the data.
- **RAM:** The Go daemon maintains a tiny footprint of `~4.5 MB` while running in the background.
- **Querying:** Reading from the database (`-mode query`) does not require `sudo`.

**CrowdStrike Falcon (The Sensor)**
- **macOS System Extensions:** Because the Falcon Agent runs as a protected macOS System Extension (Endpoint Security), Apple's kernel entirely isolates its memory pool. The background system daemon runs as `root` in order to track its memory via protected `ps` channels.
