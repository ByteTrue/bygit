# Release validation status

Status date: 2026-12-01. This page distinguishes automated build evidence from
manual acceptance. It does not certify a production release.

This page is the release gate. The [parity matrix](vscode-git-parity.md) is a
code-behavior record: its 140 Match rows, including Match (superset), are
executable Go and headless-shell results at integration/bygit commit cd181c0.
A Match row is Level 1 evidence
only. It does not close any row below, and it does not imply a native window,
Chinese IME, accessibility, or Windows result. The Matrix link column names the
rows or sections that could otherwise be misread as evidence for each gap.

| Area | Current evidence | Validation limit | Parity-matrix link |
| --- | --- | --- | --- |
| macOS archives (universal, amd64, arm64) | Automated release tests build and reopen each archive on macOS arm64 with Go 1.27.3, inspect the Mach-O architectures, version, minimum macOS version, and bundle entries, and compare repeated universal archives byte-for-byte. | No fresh manual install, Gatekeeper, IME, accessibility, or performance acceptance is claimed here. | None: sections A-N assume a runnable build and make no packaging, Gatekeeper, or install claim. |
| Windows archives (amd64, arm64) | Automated release tests cross-build PE executables, check each machine type and injected version, and compare repeated ZIPs byte-for-byte on macOS arm64. | No Windows execution or installation has been performed. | Sections A-N are macOS-executed code evidence only; no row is a Windows run, install, or native-window result. |
| Shared controller and MyGo view tests | The repository test suite uses real temporary files and system Git repositories. | View tests are not a substitute for OS-level input and assistive-technology testing. | This is exactly the matrix's Level 1 evidence: all 140 Match rows rest on it. It satisfies no validation limit on this page. |
| Signing and distribution | Development archives are ad-hoc signed on macOS and unsigned on Windows; SHA256SUMS is generated. | No Developer ID, Apple notarization, Windows signature, signed installer, or SmartScreen validation. | None: signing and distribution are outside sections A-N. |
| Chinese IME and Unicode clipboard | Not manually validated for this release. | Build success proves neither. | No row. Input, IME, and clipboard behavior are outside sections A-N; the matrix Limits section records that no row is an IME or clipboard acceptance result. |
| Accessibility | Not manually validated for this release. | MyGo's capabilities are not an application acceptance result. | E14 (accessible diff viewer) is headless line-node and announcement evidence only and says no manual VoiceOver verification was done. No row in A-N is an assistive-technology acceptance result. |
| Large text and long Diff View | No release measurements recorded. | No visible frame-time, peak-memory, machine, or data-scale claim. | E13/E14 cover collapse, large-diff reload, and change navigation as correctness assertions. They record no frame time, memory, machine, or data scale. |
| Windows core workflow | Not manually validated: open, edit, Markdown Preview, Diff View, commit, and remote sync remain unchecked. | Cross-compilation is build evidence only. | The Git parts (commit, Diff View, remote sync) appear in sections A-N, but all rows are macOS-executed. Open, edit, and Markdown Preview have no matrix row. No row is Windows core-workflow evidence. |
| Update check (notify only) | Automated controller and headless-shell tests use a fake HTTP feed for newer and up-to-date results, 403/404/429/500 responses, timeout, cancellation, malformed JSON, an unconfigured feed, and zero feed requests on startup or Project open. | The real GitHub Releases API was not contacted manually, and native menu activation was not clicked; those remain manual smoke checks. No download, install, or self-replace path exists. | None: no parity row covers update checks. |

Update checks are notify only. Only the explicit **Check for Updates** command
may query the configured feed; startup, Project open, Git operations, and timers
never do. The result reports the current and latest numeric versions and can
open the release page in the system browser. bygit does not download, install,
replace itself, or send telemetry.

## How the two documents fit together

- A parity Match means one of two things: the cited executable test supports the
  Git semantics, or the row is Match (superset) and bygit adds an explicit option.
  Neither meaning includes installation, native rendering, IME, accessibility, or
  Windows execution.
- "Difference" and "Excluded" rows are product-scope records. They are not release
  gates and do not offset any open limit above.
- The matrix pin cd181c0 and this page's status date must be updated together. A
  later code change that alters parity evidence needs a new recount and a new pin
  before either document can cite the other.

## Evidence required before changing the release status

Run the full manual matrix on both platforms and attach dated results for the
exact source commit and artifact hashes. Include machine and OS versions,
Unicode/IME/clipboard/shortcut/selection/undo cases, basic assistive technology,
large-text and long-diff frame and memory measurements, Git success/failure and
hook diagnostics, and explicit network-operation behavior. Keep unchecked
items unchecked; do not infer them from automated tests, from a parity Match
count, or from another platform.
