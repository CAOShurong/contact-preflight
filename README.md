# Contact Preflight

[![CI](https://github.com/CAOShurong/contact-preflight/actions/workflows/ci.yml/badge.svg)](https://github.com/CAOShurong/contact-preflight/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/CAOShurong/contact-preflight)](https://github.com/CAOShurong/contact-preflight/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Know what can break **before** importing a contact export.

Contact Preflight is a local, read-only command-line tool for people and small teams moving vCard (`.vcf`) address books into Google Contacts, iCloud Contacts, new Outlook, or classic Outlook. It checks every supplied card, applies a documented target profile, reports exact duplicate signals without merging anyone, and produces a deterministic batch plan.

It does not upload, import, convert, edit, merge, delete, or fetch remote photos. It also cannot prove that a provider exported every contact; it proves only what is present in the bytes you scan.

## Why this exists

Contact imports fail in expensive ways. A large file can be rejected after export, a target can require a different bulk format, or repeated imports can create duplicates. The official provider boundaries are not interchangeable:

- Google documents a 3,000-contact import batch limit and a 25,000-contact account limit.
- iCloud documents 50,000 cards, 256 KiB per vCard, and 224 KiB per photo.
- New Outlook documents CSV as its bulk-import path; Microsoft's vCard-to-CSV workaround warns that large migrations become a one-by-one process.

Converters and vCard libraries already exist. Contact Preflight deliberately occupies the step before them: a privacy-preserving, provider-aware decision report that makes uncertainty explicit. See [the research record](docs/research.md) for alternatives and selection evidence.

## Quick start

Download a release archive for Windows, Linux, or macOS from [GitHub Releases](https://github.com/CAOShurong/contact-preflight/releases). Each archive contains the binary, license, README, and third-party notices.

Windows PowerShell:

```powershell
gh release download v0.1.0 -R CAOShurong/contact-preflight -p '*windows-amd64.zip'
Expand-Archive .\contact-preflight_v0.1.0_windows_amd64.zip .\contact-preflight
.\contact-preflight\contact-preflight.exe scan --target icloud .\contacts.vcf
```

Linux or macOS with Go installed:

```bash
go install github.com/CAOShurong/contact-preflight/cmd/contact-preflight@v0.1.0
contact-preflight scan --target google contacts.vcf
```

Or build the exact checkout:

```bash
go build -trimpath -o contact-preflight ./cmd/contact-preflight
./contact-preflight scan --target generic fixtures/ready.vcf
```

The command prints one of three readiness states and exits with the matching code:

| Exit | Status | Meaning |
|---:|---|---|
| `0` | `ready` | No blocking or review finding was observed. This is not a guarantee that the real import will succeed. |
| `2` | `review_required` | The bytes are parseable, but a human decision or staged import is needed. |
| `3` | `blocked` | A structural or documented target constraint must be resolved first. |
| `64` | — | Invalid command usage. |
| `73` | — | Report output could not be written. |
| `74` | — | Input or other I/O failed. |

## What it checks

- Complete `BEGIN:VCARD` / `END:VCARD` structure and valid UTF-8 input.
- vCard 2.1, 3.0, and 4.0 version boundaries and required formatted names for 3.0/4.0.
- Folded lines, malformed properties, legacy charsets, quoted-printable values, embedded photo base64, remote photo references, contact groups, and extension properties.
- Target-specific documented count, card-size, photo-size, and import-format constraints.
- Exact normalized email, telephone, and UID duplicate candidates. Reports contain only a field-domain-separated SHA-256 identifier and card IDs, not the values.
- A stable card order and batch plan for importers with a documented batch limit.

The parser is the maintained MIT-licensed [`emersion/go-vcard`](https://github.com/emersion/go-vcard) package. Contact Preflight adds bounded file admission, raw-structure checks, provider profiles, privacy-preserving reports, and conservative duplicate signals.

## Commands

```text
contact-preflight scan [options] FILE.vcf [FILE.vcf ...]
contact-preflight profiles [--format text|json]
contact-preflight version
```

`scan` options:

```text
--target generic|google|icloud|outlook-new|outlook-classic
--format text|json|markdown
--output REPORT        write to a new file instead of stdout
--force                replace an existing report, never an input file
```

Examples:

```bash
# Human-readable result
contact-preflight scan --target icloud contacts.vcf

# Stable machine-readable result; exit 2 and 3 still produce the full report
contact-preflight scan --target google --format json contacts.vcf > preflight.json

# Explicit report file, created with owner-only permissions where supported
contact-preflight scan --target outlook-new --format markdown --output outlook-plan.md contacts.vcf

# Review the profile facts and their official source URLs
contact-preflight profiles --format json
```

Multiple input paths are sorted by their resolved path before card IDs are assigned. For the same bytes, paths, profile, and tool version, JSON and Markdown output are deterministic; no current timestamp is injected.

## Privacy boundary

By default reports include filenames, byte counts, property names/counts, card ordinals, versions, input SHA-256 hashes, and duplicate-signal hashes. They do **not** include names, email addresses, phone numbers, postal addresses, notes, photos, UIDs, or raw property values.

Filenames and hashes can still be sensitive: a filename may contain a person's name, and a hash can show that two reports came from identical bytes. Store reports as carefully as the export. Contact Preflight makes no network requests at runtime, but installation and provider documentation links naturally require network access.

Read [SECURITY.md](SECURITY.md) and [the threat model](docs/threat-model.md) before scanning untrusted exports.

## Limitations

- The tool cannot see the source account, target account, existing duplicates, used quota, organization policy, or the result of a real import.
- Target profiles are versioned documentation snapshots, not emulators. Provider behavior can drift.
- vCard 2.1 is inspected but not transcoded; legacy encodings require a staged visual comparison.
- Extension properties and contact groups are reported for review because cross-provider preservation is not proven.
- Exact duplicate signals are not identity proof. Common household addresses, shared phones, recycled numbers, or reused UIDs can create false positives.
- Remote photos are never fetched, and embedded files are not antivirus-scanned.
- The 512 MiB input ceiling bounds memory use; files are currently scanned in memory.
- No CSV conversion is included. A converter requires field-mapping and loss decisions that should not be hidden inside a validator.

## Verification and releases

Every pull request runs formatting, race-enabled tests, vet, native builds, black-box success/review/failure paths, packaging, and `govulncheck` on Windows, Linux, and macOS where applicable. Tag releases repeat native acceptance, generate archives, a CycloneDX SBOM and `SHA256SUMS`, and request GitHub build-provenance attestations.

After downloading the archive for your platform and `SHA256SUMS`, verify the
archive's GitHub provenance and its published checksum. For Linux or macOS:

```bash
gh attestation verify contact-preflight_v0.1.1_linux_amd64.tar.gz \
  --repo CAOShurong/contact-preflight \
  --signer-workflow CAOShurong/contact-preflight/.github/workflows/release.yml
grep '  contact-preflight_v0.1.1_linux_amd64.tar.gz$' SHA256SUMS | sha256sum -c -
```

For Windows PowerShell:

```powershell
gh attestation verify contact-preflight_v0.1.1_windows_amd64.zip `
  --repo CAOShurong/contact-preflight `
  --signer-workflow CAOShurong/contact-preflight/.github/workflows/release.yml
$expected = (Select-String -Path SHA256SUMS -Pattern '  contact-preflight_v0.1.1_windows_amd64.zip$').Line.Split()[0]
$actual = (Get-FileHash -Algorithm SHA256 contact-preflight_v0.1.1_windows_amd64.zip).Hash.ToLowerInvariant()
if ($actual -ne $expected) { throw 'SHA-256 mismatch' }
```

Exact validation evidence and the public re-download procedure live in [docs/validation.md](docs/validation.md).

## Support and feedback

- Reproducible defect: [open a bug report](https://github.com/CAOShurong/contact-preflight/issues/new?template=bug_report.yml).
- Provider documentation changed: [report profile drift](https://github.com/CAOShurong/contact-preflight/issues/new?template=profile_drift.yml).
- Security issue: use [GitHub private vulnerability reporting](https://github.com/CAOShurong/contact-preflight/security/advisories/new).

Never attach a real address book. Reduce a defect to a fictional vCard using reserved `example.com`, `example.org`, or `example.net` addresses and clearly fictional phone numbers. See [SUPPORT.md](SUPPORT.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Contact Preflight is released under the [MIT License](LICENSE). Third-party license notices are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
