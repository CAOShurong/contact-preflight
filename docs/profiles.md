# Target profiles

Profiles are documentation snapshots, not provider emulators. Run `contact-preflight profiles --format json` to inspect the machine-readable limits and source URLs compiled into a release.

## Generic

Checks structural vCard concerns without making a provider-compatibility claim. It has no batch or account limit.

## Google Contacts

- Accepts vCard or CSV according to Google support.
- Batch plan uses at most 3,000 cards.
- A supplied set over 25,000 cards is blocked because it alone exceeds the documented account total.
- A set over 3,000 but at or below 25,000 requires review and is divided deterministically.
- Existing target contacts and used quota remain unknown; the tool never signs in.

## iCloud Contacts

- Accepts a vCard containing one or multiple contacts.
- Checks the documented 50,000-card total, 256 KiB card size, and 224 KiB decoded photo size.
- Does not claim the input will fit if the account already contains contacts or other contact data.
- Does not fetch URI photos or inspect image payloads for malware.

## New Outlook

Microsoft documents CSV as the bulk import path. Therefore a VCF scan against `outlook-new` is intentionally `blocked`, even when every card is structurally valid. This release does not silently convert fields: conversion needs a visible mapping and an explicit policy for multi-valued fields, groups, photos, notes, custom properties, and duplicates.

## Classic Outlook

Microsoft documents direct vCard handling one contact at a time and a vCard-to-CSV workaround for bulk migration. Multiple cards therefore require review. Contact Preflight does not automate the lossy conversion or claim that all fields will survive it.

## Updating a profile

A profile change requires:

1. an official provider source with a stable URL;
2. the date observed and the exact changed boundary;
3. a regression fixture and expected status/exit code;
4. updated limitations and release notes;
5. a real black-box run of the released binary.

Provider community replies can motivate investigation but cannot alone define a hard limit.
