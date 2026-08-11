# Selection research

Checked on 2026-08-12. This record explains why Contact Preflight was built and where the novelty claim stops.

## Chosen user and trigger

The user is a person, volunteer organization, or small team that has exported an address book and is about to import it into another provider. The trigger is the short interval between receiving a `.vcf` export and committing to an import, account cleanup, or source-account deletion.

The direct cost of failure is not theoretical: an importer may reject a large file, accept only a different bulk format, omit fields, or create duplicates that must be cleaned up manually. A backup that cannot be interpreted at the moment of migration has less practical value.

## Candidate comparison

| Candidate | Existing coverage | Decision |
|---|---|---|
| Cross-platform archive restore check | PeaZip, 7-Zip, libarchive, and safe-extraction libraries already test and extract many archive formats. Security research also covers traversal and archive-bomb failure modes. | Rejected. A new general archive checker would duplicate mature free tools unless it had a much narrower artifact contract. |
| iCalendar migration preflight | RFC validators and actively maintained calendar libraries already cover syntax, recurrence, and time zones. | Rejected. The remaining provider-loss problem is real but would require a larger compatibility corpus than this first release could verify honestly. |
| Generic account-export completeness proof | Many providers issue ZIP or tar exports, but most do not include a trusted expected-object manifest. | Rejected. Without source-side inventory, a local tool cannot prove semantic completeness and could create false confidence. |
| vCard contact migration preflight | Mature parsers and converters exist, but provider limits differ and public support reports show late rejection, field mapping trouble, duplicate cleanup, and tedious vCard-to-CSV workarounds. | Selected. A read-only, provider-aware report is a narrow gap that can be tested without importing or uploading personal data. |

## Primary evidence

- [Google Contacts import help](https://support.google.com/contacts/answer/15147365?hl=en-GB) documents vCard/CSV import, a 3,000-contact batch boundary, and the 25,000-contact account limit.
- [Google Contacts limits](https://support.google.com/contacts/answer/148779?hl=en) documents per-contact and account constraints.
- [Apple iCloud Contacts limits](https://support.apple.com/en-us/103188) documents 50,000 cards, 256 KiB per vCard, 224 KiB per contact photo, aggregate data limits, and supported image types.
- [Apple's iCloud import/export guide](https://support.apple.com/guide/icloud/mmfba748b2/icloud) confirms that one vCard can contain multiple contacts and that each becomes a separate entry.
- [Microsoft's new Outlook CSV guide](https://support.microsoft.com/office/export-contacts-from-outlook-for-windows-10f09abd-643c-4495-bb80-543714eca73f) documents CSV as the bulk import path and warns about UTF-8 handling.
- [Microsoft's iCloud-vCard-to-Outlook guide](https://support.microsoft.com/en-us/outlook/import-contacts-from-icloud-vcard-vcf-file-to-outlook) documents the conversion path and notes the one-by-one burden for more than roughly 50 contacts.
- [RFC 6350](https://www.rfc-editor.org/rfc/rfc6350) and the [IANA vCard registry](https://www.iana.org/assignments/vcard-elements/vcard-elements.xhtml) define vCard 4.0 syntax and registered elements.

## User and practitioner evidence

Support threads are weaker than official specifications but expose failure cost and confusing behavior:

- [Apple Community: large Google vCard rejected as invalid](https://discussions.apple.com/thread/253891840) describes a 9,000-contact migration failing at import.
- [Microsoft Community: new Outlook custom fields and duplicate handling](https://answers.microsoft.com/en-us/outlook_com/forum/all/cant-get-map-custom-fields-in-outlook/08b6edf0-5a32-4ad1-b7e7-6e8dd613701c) describes hours spent on field mapping and cleanup limitations.
- [Google Contacts community import failures](https://support.google.com/mail/thread/12329488/importing-contacts-from-excel-csv-into-google-contacts-not-working?hl=en) shows repeated header and partial-field problems. These reports are anecdotal and do not define product behavior.

## Reuse and alternatives

- [`emersion/go-vcard`](https://github.com/emersion/go-vcard) is an active, MIT-licensed parser and serializer. Contact Preflight uses it rather than creating a new parser.
- [`sabre-io/vobject`](https://github.com/sabre-io/vobject) is a mature BSD-licensed PHP vCard/iCalendar library with hundreds of stars and frequent releases. It is a library, not this provider-aware preflight workflow.
- [`init0-lux/vcf-toolkit`](https://github.com/init0-lux/vcf_toolkit) converts, normalizes, and automatically merges duplicate candidates. It is useful prior art, but Contact Preflight is deliberately read-only and refuses to infer identity merges.
- [`0klochok/crm-migration-validation-workbench`](https://github.com/0klochok/crm-migration-validation-workbench) validates one fictional CRM CSV contract and explicitly says not to use personal data. It neither accepts vCard nor claims real provider profiles.
- [VCF Contacts Viewer](https://community.obsidian.md/plugins/vcf-contacts-viewer) provides read-only inspection inside Obsidian. It is not a standalone CLI with documented Google/iCloud/Outlook profiles, stable exit codes, or release provenance.

## Differentiation and non-claims

The product contribution is the composition of a maintained parser with bounded raw-file checks, official target-profile facts, redacted deterministic reports, exact-signal duplicate candidates, and observable readiness exit codes. It does not claim a new vCard parser, complete standards validation, perfect provider emulation, safe automatic deduplication, or proof that an export is complete.
