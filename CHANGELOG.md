# Changelog

All notable changes are documented here. The project follows semantic versioning while report schema version 1 remains explicitly versioned inside JSON.

## [Unreleased]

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

[Unreleased]: https://github.com/CAOShurong/contact-preflight/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/CAOShurong/contact-preflight/releases/tag/v0.1.0
