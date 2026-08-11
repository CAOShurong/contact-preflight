# Threat model

## Assets

The vCard export can contain names, personal email addresses, phone numbers, home addresses, birthdays, notes, photos, organization data, private URLs, and stable identifiers. It should be treated as sensitive personal data.

## Trusted and untrusted inputs

The CLI, its release archive, and the explicitly selected target profile are trusted only after the release checksum or GitHub attestation is verified. vCard bytes, filenames, embedded photos, property parameters, and remote URIs are untrusted.

## Implemented controls

- Only regular files up to 512 MiB are admitted.
- The process makes no runtime network request and never follows PHOTO URLs.
- Source files are opened read-only. `--output` is rejected when it resolves to any input path.
- Reports omit raw contact values by design. Duplicate identifiers hash a normalized value together with its field basis.
- Embedded base64 photos are decoded only in memory to measure size; they are not rendered or executed.
- Structural errors, missing required fields, provider format mismatches, and documented hard limits fail closed with exit 3.
- Output files are new by default and use owner-only permissions where the operating system honors them.

## Residual risks

- The whole admitted file and decoded photo are held in memory. The 512 MiB input bound limits but does not eliminate memory pressure.
- The parser is not an antivirus engine. A target application could later mishandle an embedded object that this tool only measured.
- Filenames, sizes, counts, and SHA-256 hashes in the report are metadata and can still be sensitive or linkable.
- Unicode confusables and intentionally misleading contact text are not identity-verified.
- Exact emails, phones, and UIDs can be shared or recycled; duplicate findings can be false positives.
- Provider behavior can change without notice. A clean report does not replace a staged import and post-import count/field comparison.
- Go and the `emersion/go-vcard` dependency may have future vulnerabilities. CI runs `govulncheck`, Dependabot, native tests, and release attestations, but those controls do not prove absence of vulnerabilities.

## Non-goals

The project does not upload contacts, authenticate to providers, scan source accounts, prove export completeness, compare against the target account, import contacts, convert to CSV, merge identities, delete duplicates, render photos, or sanitize a vCard for execution by another program.
