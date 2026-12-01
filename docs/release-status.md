# Release validation status

Status date: 2026-12-01. This page distinguishes automated build evidence from
manual acceptance. It does not certify a production release.

| Area | Current evidence | Validation limit |
| --- | --- | --- |
| macOS universal archive | Automated release tests build and reopen a universal app archive on macOS arm64 with Go 1.27.3; repeated archives are compared byte-for-byte. | No fresh manual install, Gatekeeper, IME, accessibility, or performance acceptance is claimed here. |
| Windows amd64 archive | Automated release tests cross-build a PE executable and compare repeated ZIPs byte-for-byte on macOS arm64. | No Windows execution or installation has been performed. |
| Windows arm64 archive | Supported by the documented release target. | No runtime, installation, or manual interaction evidence. |
| Shared controller and MyGo view tests | The repository test suite uses real temporary files and system Git repositories. | View tests are not a substitute for OS-level input and assistive-technology testing. |
| Signing and distribution | Development archives are ad-hoc signed on macOS and unsigned on Windows; SHA256SUMS is generated. | No Developer ID, Apple notarization, Windows signature, signed installer, or SmartScreen validation. |
| Chinese IME and Unicode clipboard | Not manually validated for this release. | Build success proves neither. |
| Accessibility | Not manually validated for this release. | MyGo's capabilities are not an application acceptance result. |
| Large text and long Diff View | No release measurements recorded. | No visible frame-time, peak-memory, machine, or data-scale claim. |
| Windows core workflow | Not manually validated: open, edit, Markdown Preview, Diff View, commit, and remote sync remain unchecked. | Cross-compilation is build evidence only. |

## Evidence required before changing the release status

Run the full manual matrix on both platforms and attach dated results for the
exact source commit and artifact hashes. Include machine and OS versions,
Unicode/IME/clipboard/shortcut/selection/undo cases, basic assistive technology,
large-text and long-diff frame and memory measurements, Git success/failure and
hook diagnostics, and explicit network-operation behavior. Keep unchecked
items unchecked; do not infer them from automated tests or another platform.
