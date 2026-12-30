# Nobu14 Stabilizer — workspace contract

This file holds project instructions for contributors and agents: layout, build,
test, CI, style, and background facts that are not part of the user-facing usage
document in `README.md`.

## Layout

```
cmd/nobu14-stabilizer/          CLI entry point and display-settings logic
cmd/nobu14-stabilizer/winres/   Icon (Lucide SVG + PNG), version info, manifest
internal/win32/                 Win32 process/registry wrappers and unit tests
docs/                           Win32 implementation notes
CONTRIBUTING.md                 Build/testing, bug and false-positive templates
.github/workflows/              CI build and tag-triggered release workflows
.agents/                        Workspace contract, skills, and gitignored memory
dist/                           Ignored build output (executable and checksums)
```

## Build and test

The project targets Windows and Go only (standard library, no third-party
runtime modules).

```powershell
go install github.com/tc-hib/go-winres@v0.3.3
cd cmd/nobu14-stabilizer
go-winres make
cd ../..
go build -ldflags="-s -w" -o "dist/Nobu14 Stabilizer.exe" ./cmd/nobu14-stabilizer
go vet ./...
go test ./...
```

`go-winres make` generates ignored `*.syso` resource files from
`cmd/nobu14-stabilizer/winres/`. Keep the console (omit `-H=windowsgui`),
because the interactive menu needs a console.

Toolchain is Go 1.27.5 on Windows (amd64), pinned in `go.mod`. Win32 calls use
`syscall.SyscallN`, the non-deprecated replacement for the `syscall.Syscall*`
family. See `docs/win32.md` for dependency, syscall, registry, and conversion
details.

## CI and releases

`.github/workflows/ci.yml` runs on every push and pull request on
`windows-latest`: format check, `go vet`, `go test`, build into `dist/`, and
upload the executable as a workflow artifact.

`.github/workflows/release.yml` runs on `v*` tags: same checks, build, writes
`dist/checksums.txt`, and publishes both files via `softprops/action-gh-release`
(requires `contents: write` permission).

## Game path resolution

`gameExe` is resolved at startup instead of being hard-coded. Priority order:

1. `--game <path>` command-line override.
2. `NOBU14_GAME_PATH` environment variable.
3. Steam library discovery: `SteamPath` from HKCU/HKLM, then
   `steamapps/libraryfolders.vdf` and `appmanifest_292990.acf`.
4. The default `C:\Program Files (x86)\Steam\steamapps\common\Nobunaga's Ambition Souzou\NOBU14PK.exe`.

`requireGameExe` exits with a clear error when the resolved path is missing.
The launcher watcher still matches `n14pklauncher.exe` by process name and is
independent of the resolved game path.

## Documentation and comments

- `README.md` is bilingual zh/en and holds only the problem statement and usage.
- `docs/win32.md` holds Win32 implementation details.
- `.agents/skills/distribution/SKILL.md` holds the Windows distribution and
  signing procedure.
- `CONTRIBUTING.md` holds contributor templates.
- Source comments stay limited to document pointers, API/function contracts,
  and brief feature-coupling notes.

## Background: stable settings

`N14PKLauncher.exe` overwrites five display values with defaults (windowed,
1280x720, CG quality 1, software cursor) about 2.4 s after it starts. `apply`
waits for that reset, then writes and verifies:

| Setting         | Value           |
| --------------- | --------------- |
| WINDOW_MODE     | 1 (windowed)    |
| WIDTH x HEIGHT  | 1920 x 1080     |
| CG_QUALITY      | 2 (highest)     |
| HW_CURSOR       | 1 (hardware)    |

Value encoding: `WINDOW_MODE` 0 = fullscreen, 1 = windowed; `CG_QUALITY` 2 =
highest; `HW_CURSOR` 1 = hardware. Timing: `apply` waits until 3.5 s after
launcher start (reset occurs at about 2.4 s), polls every 0.3 s while waiting up
to 180 s, and re-verifies 0.8 s after writing.

Both registry keys are written in the 64-bit view:
`HKCU\Software\TecmoKoei\NOBU14PK_TC\Configs` and
`HKCU\Software\TecmoKoei\NOBU14_TC\Configs`.

## Background: startup crash

The crash happens only when the game **starts** in fullscreen: a NULL write at
`NOBU14PK.exe+0x7a73a` in the CG→3D hand-off, caused by an uninitialized static
structure. Once the menu is reached the game runs stably, and switching to
fullscreen in-game does not crash.

Ruled out: key-press timing (waiting for the logo still crashed), `CG_QUALITY`,
and resolution (windowed 720p and 1080p both work). Machine-wide experiments also
failed: global DX overrides, GPU pinning, removing `HIGHDPIAWARE`, and
`MOVIE_PLAY=0` (which moves the crash to `+0x8d2136` with a black screen and
audio). The underlying engine defect remains.

`clean` restores these experiments to their original values: global DX
`SwapEffectUpgradeEnable=1;AutoHDREnable=1;`, no GPU pin, `HIGHDPIAWARE`, and
`MOVIE_PLAY=1`. Original values are backed up at
`Documents\TecmoKoei\NOBU14PK_TC\stability-backup.json`.

## Distribution procedure

Windows distribution and signing are handled by the project skill at
`.agents/skills/distribution/SKILL.md`. Keep the README free of that procedure;
the skill is the authoritative, repeatable process.

## Contributing

See `CONTRIBUTING.md` for local build and test steps, the bug report template,
and the antivirus false-positive report template.
