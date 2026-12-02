# ClearBoot (拨云)

A lightweight, single-binary Windows startup manager built in Go. It finds and
toggles everything that runs when your PC boots, across the three places most
tools miss.

## What it covers

- **Registry Run keys** - both `HKCU` and `HKLM`
- **Startup folders** - per-user and all-users (`Startup`)
- **Task Scheduler** - tasks triggered at boot or logon (the modern home of
  vendor updaters and "helpers")

## Build

Requires Go 1.20+ on Windows. No CGO, no external runtime.

```powershell
go build -o clearboot.exe ./cmd/clearboot/
```
<img width="1164" height="764" alt="image" src="https://github.com/user-attachments/assets/a9e7f8e1-1254-4146-9d93-4ef78f77f590" />

## Usage

```powershell
# List every startup item (registry + folders + scheduled tasks)
.\clearboot.exe list

# Machine-readable output
.\clearboot.exe list --json

# Skip the (slower) Task Scheduler scan
.\clearboot.exe list --tasks=false

# Toggle an item by ID (copy the ID from `list --json`)
.\clearboot.exe disable "HKCU:Software\Microsoft\Windows\CurrentVersion\Run:Steam"
.\clearboot.exe enable  "HKCU:Software\Microsoft\Windows\CurrentVersion\Run:Steam"
```

## GUI

The desktop GUI is built with Wails and packaged in the same Go binary. Launch:

```powershell
.\build\bin\ClearBoot.exe
```

It provides scan/filter/search controls, live enabled/disabled counters, and
safe enable/disable toggles for every source. The Windows manifest requests
administrator rights (`requireAdministrator`), so modifying HKLM and scheduled
tasks does not depend on a secondary elevation relaunch.

Build the GUI from the project root:

```powershell
wails build -o ClearBoot.exe
```

The frontend is dependency-free HTML/CSS/JS under `frontend/dist`; Wails
generates the JavaScript bindings during `wails build`.

## How disabling works (safe, reversible)

ClearBoot never deletes anything.

- **Registry:** the value moves from `...\Run` to `...\Run_Disabled` (the name
  gets a `_disabled` suffix). Enabling moves it back.
- **Startup folders:** the `.lnk`/file moves into a `Startup_Disabled`
  subfolder. Enabling moves it back.
- **Scheduled tasks:** the task's `Enabled` flag is flipped.

## Privileges

Changing `HKLM`, the all-users startup folder, or scheduled tasks requires
administrator rights. ClearBoot detects this and relaunches itself through UAC
(`runas`) when needed. If you run from an elevated prompt it acts directly.

## Layout

- `cmd/clearboot/` - CLI entry point
- `internal/scanner/` - scanning + toggle logic
  - `registry.go` / `registry_toggle.go` - HKCU/HKLM Run keys
  - `startupfolder.go` / `startupfolder_toggle.go` - Startup folders
  - `taskscheduler.go` / `taskscheduler_toggle.go` - Task Scheduler (COM, with a
    `schtasks.exe` fallback)
  - `admin.go` - elevation check + UAC relaunch

## Roadmap

- [x] Core scan + toggle for all three sources
- [x] CLI with JSON output and UAC elevation
- [x] GUI (Wails + dependency-free web frontend)
- [ ] Boot-impact weighting
