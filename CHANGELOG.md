# Changelog

All notable changes are documented here. The project follows semantic versioning while report schema version 1 remains explicitly versioned inside JSON.

## [Unreleased]

## [0.1.2] - 2026-08-12

### Fixed

- Replaced the release-verification example with the per-asset GitHub
  attestation command that was exercised against the public release.
- Made the checksum examples validate one selected platform archive without
  requiring every release asset to be present locally.
- Made the executable's source version the authority used by CI and release
  packaging, removing repeated workflow version literals.

## [0.1.1] - 2026-08-12 [unreleased]

- The tag was rejected by the release workflow because its version did not
  match the executable's source version. No GitHub Release or assets were
  published. Use v0.1.2 or later; the tag remains only as audit evidence.

## [0.1.0] - 2026-08-12

### Added

- Offline, read-only vCard 2.1/3.0/4.0 structural preflight.
- Versioned generic, Google Contacts, iCloud Contacts, new Outlook, and classic Outlook target profiles.
- Redacted deterministic text, JSON, and Markdown reports.
- Exact email, telephone, and UID duplicate candidates without automatic merging.
- Google/iCloud batch planning, iCloud card/photo size checks, and explicit Outlook CSV boundary.
- Native Windows/Linux/macOS CI, black-box acceptance, release archives, checksums, CycloneDX SBOM, and build provenance workflow.

### Limitations

- No import, conversion, provider login, target-account comparison, or export-completeness claim.
- vCard 2.1 legacy values are reported but not transcoded.

[Unreleased]: https://github.com/CAOShurong/contact-preflight/compare/v0.1.2...HEAD
[0.1.2]: https://github.com/CAOShurong/contact-preflight/compare/v0.1.0...v0.1.2
[0.1.1]: https://github.com/CAOShurong/contact-preflight/actions/runs/31546968730
[0.1.0]: https://github.com/CAOShurong/contact-preflight/releases/tag/v0.1.0
