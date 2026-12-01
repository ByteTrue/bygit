# Building and verifying release archives

bygit currently produces **development archives that are ad-hoc signed on macOS
and unsigned on Windows**, not approved public releases. The command builds from
a Git archive of HEAD, so editor changes, untracked files, and local build
output cannot silently enter an artifact.

## Prerequisites

- Go 1.27.3 or newer and Git on PATH.
- The module cache or network access needed by the versions pinned in go.mod
  and go.sum.
- macOS to create and ad-hoc sign a universal macOS app. Windows executables
  can be cross-compiled without cgo. Compilation alone is not Windows runtime
  validation.

Use semantic versions without a leading v, for example 0.1.0 or 0.1.0-rc.1.
The version is injected into the temporary MyGo configuration; the source
checkout is not rewritten.

## Check, build, and verify

From a clean repository at the intended release commit:

~~~sh
go test -race ./...
go vet ./...
go run ./cmd/bygit-release \
  -version 0.1.0 \
  -platform darwin/universal,windows/amd64,windows/arm64 \
  -output dist
~~~

The same command works in PowerShell; write it on one line or use PowerShell's
backtick line continuation. Supported targets are darwin/universal,
darwin/amd64, darwin/arm64, windows/amd64, and windows/arm64.

The output directory contains:

- bygit-0.1.0-macos-universal.zip (or the selected macOS architecture)
- bygit-0.1.0-windows-amd64.zip
- bygit-0.1.0-windows-arm64.zip
- SHA256SUMS

On macOS, verify the published files before extraction:

~~~sh
cd dist
shasum -a 256 -c SHA256SUMS
~~~

On Windows, compare each line with the actual lowercase SHA-256:

~~~powershell
Get-FileHash -Algorithm SHA256 .\bygit-0.1.0-windows-amd64.zip
Get-Content .\SHA256SUMS
~~~

To check reproducibility, run the identical release command into dist-second
and compare SHA256SUMS files. With the same commit, Go/MyGo versions, target,
and packaging platform, the ZIP archives are byte-for-byte stable.
Their timestamps come from the Git commit, paths are relative, entries are
sorted, and build paths/VCS metadata are trimmed. A different signing identity
or packaging platform is a different build environment; do not claim that its
output must match these ad-hoc archives.

## Run an archive

### macOS

Extract with Archive Utility or:

~~~sh
ditto -x -k dist/bygit-0.1.0-macos-universal.zip ./bygit-app
open ./bygit-app/bygit.app
~~~

The app requires macOS 12 or newer. Ad-hoc signing is suitable only for local
development on the building Mac. It is not Developer ID signing, notarization,
or evidence that Gatekeeper accepts the app on another Mac. Do not publish it
as an approved release or instruct users to disable security checks.

### Windows

Extract the ZIP and run bygit.exe. PowerShell:

~~~powershell
Expand-Archive .\dist\bygit-0.1.0-windows-amd64.zip .\bygit-app
.\bygit-app\bygit.exe
~~~

Use the arm64 archive on Windows ARM64 and amd64 on x64. These Windows archives
are unsigned portable applications, not installers. SmartScreen, installation,
uninstallation, IME, accessibility, and real Git interactions have not been
validated by producing the executable.

## Official publishing boundary

An official release still requires a publisher-controlled stable application
identifier, Developer ID signing and Apple notarization, Windows signing and
installer verification, and the manual platform/performance/accessibility
matrix in release-status.md. Signing credentials belong in the publisher's
environment, never in Git. MyGo's signed DMG/installer flow is separate from
these ZIPs; see its distribution documentation before enabling it.

Record evidence by exact artifact SHA-256, source commit, OS/machine, toolchain,
test procedure, and result. Never promote cross-compilation or automated view
tests to "manual platform validation passed."

The application has no account, AI, telemetry, plugin, background-sync,
automatic-fetch, or automatic-update facility. Updates are notify only: the
explicit Check for Updates command may query the configured release feed and
report a newer version, but bygit never downloads, installs, or self-replaces.
Opening the release page remains an explicit user action.
