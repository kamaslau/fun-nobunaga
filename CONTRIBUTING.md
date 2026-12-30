# Contributing

Thanks for contributing to Nobu14 Stabilizer. This document covers how to build
and test locally, and how to report issues. The most important section for
Windows users is [Antivirus false positive report](#antivirus-false-positive-report).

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

`go-winres make` generates the ignored `*.syso` resource files from
`cmd/nobu14-stabilizer/winres/`. Keep the console (omit `-H=windowsgui`),
because the interactive menu needs a console. See [README.md](README.md) for
the full build and release workflow.

## Reporting bugs

Open a new issue with:

```markdown
**Environment**
- OS: (e.g. Windows 11 23H2, x64)
- Nobu14 Stabilizer version: (e.g. v0.1.1)
- Game: (Steam app 292990, Nobunaga's Ambition: Souzou + Power Up Kit)

**What happened**

**Expected behavior**

**Actual behavior**

**Steps to reproduce**
1.
2.
3.
```

Please include the exact command or menu option used, and any `ERROR:` or
`MISMATCH` lines printed by the tool.

## Antivirus false positive report

If Windows Defender, SmartScreen, or another antivirus blocks, quarantines, or
deletes `Nobu14 Stabilizer.exe`, open an issue using the template below. The
more exact the details, the faster the cause can be confirmed and reported to
Microsoft. Fill every field you can; leave unknown fields as `UNKNOWN` rather
than guessing.

The maintainer uses
[.agents/skills/distribution/SKILL.md](.agents/skills/distribution/SKILL.md) and
the free Microsoft Security Intelligence portal to report false positives. You do
not need to submit to Microsoft yourself.

### Template

Copy and paste this block, then replace the placeholders:

```markdown
**Antivirus false positive report**

**Detection name**
- (Exact name from Windows Security -> Protection history, or PowerShell
  `Get-MpThreat`. Include suffixes such as `!ml`. Example: Trojan:Win32/XXX.A!ml)

**Defender definition version (recommended)**
- (Windows Security -> Virus & threat protection -> Protection history, or
  PowerShell `Get-MpComputerStatus | Select SignatureVersion`)

**File hash (SHA256)**
- (Right-click the file -> Properties -> Details, or PowerShell
  `Get-FileHash "Nobu14 Stabilizer.exe" -Algorithm SHA256`)

**Product that flagged the file**
- [ ] Microsoft Defender Antivirus
- [ ] Microsoft Defender SmartScreen
- [ ] Other: ______

**Action taken by the product**
- [ ] Blocked / warned on first run
- [ ] Quarantined / deleted
- [ ] Other: ______

**How you obtained the file**
- [ ] GitHub Release download
- [ ] ZIP extracted with Explorer right-click
- [ ] ZIP extracted with Expand-Archive / tar.exe
- [ ] Unblocked manually (Unblock-File / Properties -> Unblock)
- [ ] Other: ______

**Operating system**
- OS: ______
- Build: ______ (Settings -> System -> About)

**Exact error message shown**
- (Screenshot or paste the full text, including "Windows protected your PC" or
  the Defender detection name)

**Additional context**
- (Anything else useful: first time run, specific version, whether the file
  was re-downloaded, links to screenshots or logs)
```

### Getting the hash

In PowerShell, with the file in the current directory:

```powershell
Get-FileHash "Nobu14 Stabilizer.exe" -Algorithm SHA256
```

### Getting the detection name and definition version

1. Open **Windows Security** -> **Virus & threat protection**.
2. Under **Protection history**, open the flagged item and copy the exact
   detection name.
3. The Defender signature version is shown at the bottom of **Virus & threat
   protection**, or run:

   ```powershell
   Get-MpComputerStatus | Select SignatureVersion
   ```

For SmartScreen, the "Windows protected your PC" message is the relevant
symptom; SmartScreen is reputation-based and does not report a threat name the
same way Defender does.

## Submitting changes

- Keep one logical change per pull request.
- Follow the repository's English documentation and comment conventions.
- Run `gofmt`, `go vet ./...`, and `go test ./...` before opening a pull
  request.
- Do not add UPX packing or local PowerShell self-signing; see
  [.agents/skills/distribution/SKILL.md](.agents/skills/distribution/SKILL.md).
