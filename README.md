# Nobu14 Stabilizer

[![License: AGPL-3.0](https://img.shields.io/github/license/kamaslau/fun-nobunaga)](LICENSE)
[![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6?logo=windows&logoColor=white)](https://www.microsoft.com/windows)
[![Language: Go](https://img.shields.io/badge/language-Go-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Release size](https://img.shields.io/badge/release%20size-2.73%20MB-blue)](https://github.com/kamaslau/fun-nobunaga/releases/latest)
[![Release](https://img.shields.io/github/v/release/kamaslau/fun-nobunaga)](https://github.com/kamaslau/fun-nobunaga/releases)
[![Last commit](https://img.shields.io/github/last-commit/kamaslau/fun-nobunaga)](https://github.com/kamaslau/fun-nobunaga/commits/main)

Version: 0.1.1.

Single self-contained Windows utility (Go standard library only, no runtime) for
*Nobunaga's Ambition: Souzou with Power Up Kit* (Traditional Chinese, Steam app
292990). It replaces the three earlier tools.

```
Nobu14 Stabilizer.exe            interactive menu
Nobu14 Stabilizer.exe apply      wait for launcher, then write stable settings
Nobu14 Stabilizer.exe clean      restore original machine-wide settings
Nobu14 Stabilizer.exe status     show current settings
Nobu14 Stabilizer.exe version    print version
Nobu14 Stabilizer.exe all        clean, then apply
```

## Stable settings

`N14PKLauncher.exe` overwrites five display values with defaults (windowed,
1280x720, CG quality 1, software cursor) about 2.4 s after it starts. `apply`
waits for that reset, then writes and verifies:

| Setting        | Value       |
| -------------- | ----------- |
| WINDOW_MODE    | 1 (windowed)|
| WIDTH x HEIGHT | 1920 x 1080 |
| CG_QUALITY     | 2 (highest) |
| HW_CURSOR      | 1 (hardware)|

Value encoding: `WINDOW_MODE` 0 = fullscreen, 1 = windowed; `CG_QUALITY`
2 = highest; `HW_CURSOR` 1 = hardware. Timing constants: `apply` waits until
3.5 s after launcher start (the reset occurs at about 2.4 s), polls every
0.3 s while waiting up to 120 s for the launcher, and re-verifies the values
after 0.8 s.

Both registry keys are written in the 64-bit view:
`HKCU\Software\TecmoKoei\NOBU14PK_TC\Configs` and
`HKCU\Software\TecmoKoei\NOBU14_TC\Configs`.

## Workflow

1. Click **Play** in Steam and wait for the launcher.
2. Run `Nobu14 Stabilizer.exe apply` (or double-click and press Enter — option 1
   is the default); wait for `SUCCESS`.
3. Start the game. It launches windowed at 1920x1080.
4. Optional: after the start menu loads, navigate **开始选单 → 各种设定 →
   环境设定 → 视窗模式 → 全视窗** (Start Menu → Settings → Display Settings →
   Window Mode → Full Window) to play in fullscreen without crashing.

The tool can be started before Steam; it waits up to 120 s for the launcher.
The launcher resets display values every start, so step 2 must be repeated each
session and the in-game fullscreen choice is lost on the next launch.

## Startup crash

The crash happens only when the game **starts** in fullscreen. The fault is a
NULL write at `NOBU14PK.exe+0x7a73a` during the CG→3D hand-off (`0xC0000005` in
`%LOCALAPPDATA%\CrashDumps\NOBU14PK.exe.*.dmp`). Once the menu is reached the
game runs stably, and switching to fullscreen in-game does not crash.

Controlled tests ruled out: key-press timing (waiting for the logo still
crashed), CG_QUALITY, and resolution (windowed 720p and 1080p both work).
Machine-wide experiments also failed: global DX overrides, GPU pinning, removing
`HIGHDPIAWARE`, and `MOVIE_PLAY=0` (which moves the crash to `+0x8d2136` with a
black screen and audio). The underlying engine defect remains.

`clean` restores these experiments to their original values: global DX
`SwapEffectUpgradeEnable=1;AutoHDREnable=1;`, no GPU pin, `HIGHDPIAWARE`, and
`MOVIE_PLAY=1`. Original values are also backed up at
`Documents\TecmoKoei\NOBU14PK_TC\stability-backup.json`.

## Project layout

```
cmd/nobu14-stabilizer/   CLI entry point and display-settings logic
cmd/nobu14-stabilizer/winres/  Icon (Lucide SVG + PNG), version info and manifest
internal/win32/          Win32 process/registry wrappers and unit tests
docs/                    Feature-level implementation notes
CONTRIBUTING.md          Build, testing, bug reporting, and antivirus false-positive template
.github/workflows/       CI build and tag-triggered release workflows
dist/                    Ignored build output (executable and checksums)
```

## Build

```
go install github.com/tc-hib/go-winres@v0.3.3
cd cmd/nobu14-stabilizer && go-winres make && cd ../..
go build -ldflags="-s -w" -o "dist/Nobu14 Stabilizer.exe" ./cmd/nobu14-stabilizer
go vet ./...
go test ./...
```

`go-winres make` embeds `winres/winres.json` (icon, version info, asInvoker
manifest) as ignored `*.syso` files in the main package directory. `-H=windowsgui`
is intentionally omitted because this tool needs a console for its menu.

Go 1.27.5 on Windows (amd64), pinned in `go.mod`, no third-party runtime modules. Win32
calls use `syscall.SyscallN`, the non-deprecated replacement for the
`syscall.Syscall*` family. See [docs/win32.md](docs/win32.md) for dependency,
syscall, registry, and conversion details.

Rationale is kept in the documentation; source comments are limited to
feature-document pointers and API/function contracts.

## CI and releases

[ci.yml](.github/workflows/ci.yml) runs on every push and pull request on
`windows-latest`: format check, `go vet`, `go test`, build into `dist/`, and
upload the executable as a workflow artifact.

[release.yml](.github/workflows/release.yml) runs on `v*` tags: it performs the
same checks, builds the executable, writes `dist/checksums.txt`, and publishes
both files as a GitHub Release via `softprops/action-gh-release` (requires
`contents: write` permission).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for local build and test steps, the bug
report template, and the antivirus false-positive report template.

## Windows distribution and trust

Downloads from a browser or chat carry an NTFS `Zone.Identifier` alternate data
stream (`ZoneId=3`, Mark-of-the-Web). Without a trusted Authenticode signature,
Windows SmartScreen may warn on first run. An unsigned release cannot bypass
that warning by packaging alone; see `os.ReadFile(exePath + ":Zone.Identifier")`
to inspect the tag. See [docs/distribution.md](docs/distribution.md) for the
full plan and trade-offs.

Adopted zero-cost mitigations:

- PE icon (derived from the Lucide `shield-check` SVG in `winres/icon.svg`),
  version info `0.1.1.0`, and an `asInvoker` manifest via `go-winres` in both
  local and CI builds. This does not change the signature state (`NotSigned`)
  but reduces heuristic false positives on a resource-less Go executable.
- If Windows blocks a downloaded copy, remove the tag with
  `Unblock-File`, right-click Properties -> Unblock, or extract the Release ZIP
  with `Expand-Archive` / `tar.exe` (Explorer's right-click extract preserves
  `ZoneId=3`).

Deliberately avoided: UPX packing (raises false-positive rates), free
PowerShell self-signing (untrusted root on other machines), and ZIP-only
packaging as a SmartScreen workaround.

If Defender still flags the binary, report the false positive to Microsoft
Security Intelligence (free, typically 1-2 days); `docs/distribution.md` has
the exact portal steps and how to find the `Detection name`.

**Code signing policy.** Free code signing for the Windows build is provided by
SignPath.io, with the certificate provided by SignPath Foundation. Only
binaries built from this repository's public source by its GitHub Actions
workflow are submitted for signing. Every signing request is approved manually
by the maintainer before release. SignPath Foundation application was submitted
on 2026-12-28. SmartScreen reputation builds over time, so even signed early
releases may show a first-run warning until reputation accumulates.
