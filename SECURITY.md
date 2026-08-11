# Security policy

## Supported versions

Security fixes are provided for the latest released minor version. Version 0.x has no stable data schema guarantee; release notes will call out report-schema changes.

## Report privately

Use [GitHub private vulnerability reporting](https://github.com/CAOShurong/contact-preflight/security/advisories/new). Do not open a public issue for a vulnerability before a coordinated fix is available.

Include the affected version, platform, minimal command, observed result, and impact. Use synthetic fixtures only. Never attach a real address book, a report derived from one, or a screenshot containing personal data.

Expected acknowledgment is best effort within seven days. This volunteer project offers no guaranteed response or remediation time.

## Scope

Security-relevant defects include reading outside explicitly supplied files, modifying a source file, network access during a scan, report value leakage, bypass of the 512 MiB input bound, unsafe output replacement, archive/package tampering, and exploitable parser failures.

Provider import behavior, false duplicate signals, malicious content later executed by another contact application, and incomplete source exports are product limitations rather than proof of a Contact Preflight vulnerability, though reproducible fail-open behavior is still worth reporting.
