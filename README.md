# bygit

bygit is a quiet, local text editor and Git change manager for macOS and
Windows. Open one Project per window, edit text and Markdown, review Diff View,
and commit through the system Git CLI. It has no accounts, AI, telemetry,
plugins, background sync, automatic fetch, or automatic updates.

> **Development status:** bygit is not yet a production-ready release. The
> archives described below are ad-hoc-signed or unsigned development artifacts.
> macOS installation and Gatekeeper acceptance, Developer ID signing and
> notarization, Windows signing and installation, accessibility, Chinese IME,
> large-file frame response, and real Windows core workflows remain
> release-validation gates. A successful cross-build is not platform evidence.

## Quickstart from source

Prerequisites: Go 1.27.3 or newer and Git on **PATH**. MyGo is pure Go and does
not require cgo. Dependencies use the versions pinned in **go.mod** and **go.sum**.

~~~sh
cd /path/to/bygit
go test ./...
go run ./cmd/bygit
~~~

To open a Project immediately:

~~~sh
go run ./cmd/bygit /path/to/project
~~~

Use **Open Project** to choose a folder instead. Text edits are unsaved until
**Save** (**Cmd+S** on macOS, **Ctrl+S** on Windows). Source Control stages and
commits saved changes with your installed Git, SSH configuration, credentials,
and hooks. Remote-capable operations must be started explicitly.

## Build a runnable application

The MyGo CLI is pinned as a Go tool. Build for the current machine:

~~~sh
go tool mygo build -sign - -skip-notarize -platform "$(go env GOOS)/$(go env GOARCH)"
~~~

On Windows PowerShell, select the architecture explicitly:

~~~powershell
go tool mygo build -sign - -skip-notarize -platform windows/amd64
~~~

Outputs are written under **build/<os>-<arch>/** (for example,
**build/darwin-arm64/bygit.app**). On macOS, open the **bygit.app** bundle; on
Windows, run **bygit.exe**. These local builds are ad-hoc or unsigned and are
not verified for distribution to other machines.

## Development archives

From the repository root, build a committed-source Windows archive:

~~~sh
go run ./cmd/bygit-release -version 0.1.0 -platform windows/amd64 -output dist
~~~

The ZIP contains the runnable application (the macOS app bundle or the Windows
executable), this README, and the MIT LICENSE.
See [docs/releasing.md](docs/releasing.md) for all targets, verification, and
signing boundaries. The [release status](docs/release-status.md) separates
automated build evidence from validation that still requires real machines.

## Checks

~~~sh
go test -race ./...
go vet ./...
~~~

Release tests create real temporary Git repositories and compile actual
artifacts; **go test -short ./...** skips those expensive archive builds.

## License

[MIT](LICENSE). Copyright 2026 bygit contributors.
