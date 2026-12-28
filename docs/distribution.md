# Distribution and trust plan

This document records how the Windows executable is distributed without
triggering SmartScreen warnings or antivirus false positives, and the
trade-offs behind each decision.

## Scope

`Nobu14 Stabilizer.exe` is a small, self-contained Go executable (standard
library only) distributed as a GitHub Release artifact. The goal is to reduce
first-run friction for unknown users while keeping distribution costs at zero.

## Root cause: Mark-of-the-Web

The same binary is clean on the build machine but can warn or be blocked after
download because Windows attaches a hidden NTFS alternate data stream named
`Zone.Identifier` with `ZoneId=3` (downloaded from the internet). This is the
Mark-of-the-Web (MOTW). It can be inspected with:

```go
raw, err := os.ReadFile(exePath + ":Zone.Identifier")
```

MOTW explains two distinct outcomes:

- **SmartScreen** (the "Windows protected your PC" screen) is driven by file
  reputation and publisher trust.
- **Microsoft Defender Antivirus** (silent quarantine or deletion) is driven by
  heuristic/ML detections and cloud reputation.

Packaging alone does not fix either. Explore-right-click extraction preserves
`ZoneId=3` on the extracted executable; `Expand-Archive` / `tar.exe` and
`Unblock-File` remove it. Users typically extract with Explorer, so relying on
command-line extraction is not a viable mitigation.

## Adopted zero-cost mitigations

- `go-winres` embeds the Lucide `shield-check` icon, version info `0.1.1.0`,
  and an `asInvoker` manifest. It does not change the signature state
  (`NotSigned`), but it reduces heuristic false positives on a resource-less Go
  console executable.
- No UPX packing. UPX materially raises false-positive rates and is
  deliberately avoided for user-facing builds.
- No free PowerShell self-signing. The generated root certificate is not
  trusted on other machines, so it does not help public distribution.
- No ZIP-only workaround. It cannot remove MOTW for the common extraction
  path.

If a user still hits a SmartScreen block on a downloaded copy, remove the tag
with `Unblock-File`, right-click Properties -> Unblock, or extract the ZIP with
`Expand-Archive` / `tar.exe`.

## Microsoft Defender false-positive report

When Defender flags the binary, submit it to the free Microsoft Security
Intelligence sample submission portal: <https://www.microsoft.com/en-us/wdsi/filesubmission>.

Procedure:

1. Sign in (required to track the case).
2. Submit as a **software developer**.
3. Upload the exact flagged file (a rebuild from the same commit is acceptable
   if the original was quarantined).
4. Answer **No** to "Do you believe this file contains malware?".
5. Select the Defender product that produced the detection
   (`Microsoft Defender Antivirus`).
6. Fill the required `Detection name` with the exact threat name from Windows
   Security -> Protection history, or from PowerShell:

   ```powershell
   Get-MpThreatDetection | Format-List
   Get-MpThreat | Where-Object { $_.ThreatID -eq <ThreatID> }
   ```

   Keep the name verbatim, including suffixes such as `!ml`.
7. Add the Defender definition version (recommended) and background notes to
   `Additional information`.

Results are tracked at <https://www.microsoft.com/en-us/wdsi/submissionhistory>.
If the determination is disputed, use the developer contact form on the
submission results page.

## Signing automation in GitHub Actions

Signing can be fully automated in `release.yml`. The false-positive report
itself has no public API for individual/open-source submissions: the WDSI
portal is interactive and requires sign-in. The practical split is:

- **Automated:** build, `go-winres` resources, signing, hash calculation,
  release upload.
- **Semi-automated:** produce `submission-info.txt` (hash, file name, version,
  detection name, definition version) and keep the final WDSI upload as one
  human step.

For enterprise subscriptions (Defender for Endpoint Plan 2 / Defender XDR),
file submissions are also available through Microsoft Graph
(`security.fileThreatSubmission`) with an Entra app registration and the
`ThreatSubmission.ReadWrite.All` permission.

## SignPath Foundation (adopted)

SignPath Foundation provides free Authenticode signing for qualifying
open-source projects: the certificate is issued by SignPath Foundation and
signing is performed by SignPath.io. It requires no Azure subscription and no
paid certificate.

An application was submitted through <https://signpath.org/apply> on
2026-12-28. Eligibility requires: an OSI-approved license without commercial
dual licensing, no proprietary components, an actively maintained public
project with an existing release, documented functionality and privacy
behaviour, reproducible GitHub-hosted builds, manual approval for every signing
request, MFA for GitHub and SignPath accounts, and a repository code signing
policy page.

Post-approval configuration and release flow:

1. Accept the SignPath.io Open Source subscription invitation and enable MFA.
2. Add the predefined GitHub.com trusted build system, a project, an artifact
   configuration, and a signing policy using the SignPath Foundation release
   certificate with manual approval.
3. Create a CI user with the Submitter role and copy its API token.
4. Set repository Actions variables/secrets: `SIGNPATH_API_TOKEN`,
   `SIGNPATH_ORGANIZATION_ID`, `SIGNPATH_PROJECT_SLUG`,
   `SIGNPATH_SIGNING_POLICY_SLUG`, and optionally
   `SIGNPATH_ARTIFACT_CONFIGURATION_SLUG`.
5. Submit each release with
   `signpath/github-action-submit-signing-request`, approve the request in
   `app.signpath.io`, then publish the signed artifact.

The repository code signing policy lives in `README.md` ("Windows distribution
and trust") and states the required SignPath attribution.

## Azure Trusted Signing vs SignPath Foundation

Azure Trusted Signing (renamed Azure Artifact Signing in 2026) is the paid
alternative: Basic tier is USD 9.99/month with 5,000 signatures included,
Premium is USD 99.99/month. It requires a paid Azure subscription (no free,
trial, or sponsored subscriptions) and identity validation. Public Trust
certificates for individuals are limited to the USA and Canada; organizations
are supported in the USA, Canada, the EU, and the UK.

SignPath Foundation was chosen because the project is open source and qualifies
for the free program. Azure Trusted Signing is only the fallback if the
SignPath application is not approved or eligibility cannot be met.

## Caveat: SmartScreen reputation

Neither service provides instant SmartScreen trust. Non-EV signatures build
reputation per publisher and per file over weeks of clean downloads. Early
signed releases can still show "Windows protected your PC" until reputation
accumulates. Signing primarily removes the "Unknown publisher" state and
reduces Defender false positives.
