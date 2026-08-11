package preflight

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"unicode"

	vcard "github.com/emersion/go-vcard"
)

var standardProperties = map[string]bool{
	"VERSION": true, "SOURCE": true, "KIND": true, "XML": true, "FN": true, "N": true,
	"NICKNAME": true, "PHOTO": true, "BDAY": true, "ANNIVERSARY": true, "GENDER": true,
	"ADR": true, "TEL": true, "EMAIL": true, "IMPP": true, "LANG": true, "TZ": true,
	"GEO": true, "TITLE": true, "ROLE": true, "LOGO": true, "ORG": true, "MEMBER": true,
	"RELATED": true, "CATEGORIES": true, "NOTE": true, "PRODID": true, "REV": true,
	"SOUND": true, "UID": true, "CLIENTPIDMAP": true, "URL": true, "KEY": true,
	"FBURL": true, "CALADRURI": true, "CALURI": true, "AGENT": true, "LABEL": true,
	"MAILER": true, "CLASS": true, "SORT-STRING": true,
}

func analyzeCard(parsed parsedCard, profile Profile) []Finding {
	card := parsed.card
	ref := parsed.report.ID
	var findings []Finding
	version := strings.TrimSpace(card.Value(vcard.FieldVersion))
	if version == "" {
		findings = append(findings, Finding{Code: "missing_version", Severity: SeverityError, File: parsed.file, Card: ref, Message: "VERSION is missing"})
	} else if version != "2.1" && version != "3.0" && version != "4.0" {
		findings = append(findings, Finding{Code: "unsupported_version", Severity: SeverityError, File: parsed.file, Card: ref, Message: fmt.Sprintf("vCard version %q is outside the inspected 2.1/3.0/4.0 set", version)})
	} else if version == "2.1" {
		findings = append(findings, Finding{
			Code: "legacy_vcard_21", Severity: SeverityWarning, File: parsed.file, Card: ref,
			Message:     "vCard 2.1 uses legacy encoding and parameter conventions",
			Remediation: "Keep the original export and test a small import before converting the whole address book.",
		})
	}
	if strings.TrimSpace(card.Value(vcard.FieldFormattedName)) == "" {
		severity := SeverityWarning
		if version == "3.0" || version == "4.0" {
			severity = SeverityError
		}
		findings = append(findings, Finding{Code: "missing_formatted_name", Severity: severity, File: parsed.file, Card: ref, Message: "FN (formatted name) is missing or empty"})
	}

	var extensions []string
	for property := range card {
		upper := strings.ToUpper(property)
		if !standardProperties[upper] {
			extensions = append(extensions, upper)
		}
		for _, field := range card[property] {
			charset := strings.ToUpper(strings.TrimSpace(field.Params.Get("CHARSET")))
			if charset != "" && charset != "UTF-8" && charset != "US-ASCII" {
				findings = append(findings, Finding{
					Code: "legacy_charset", Severity: SeverityWarning, File: parsed.file, Card: ref,
					Message:     fmt.Sprintf("%s declares legacy charset %s", upper, charset),
					Remediation: "Verify the displayed characters in a staged import; this release does not transcode legacy charsets.",
				})
			}
			encoding := strings.ToUpper(strings.TrimSpace(field.Params.Get("ENCODING")))
			if encoding == "QUOTED-PRINTABLE" {
				findings = append(findings, Finding{
					Code: "quoted_printable_value", Severity: SeverityWarning, File: parsed.file, Card: ref,
					Message:     fmt.Sprintf("%s uses quoted-printable encoding", upper),
					Remediation: "Stage-import this card and compare non-ASCII text; the scan preserves but does not rewrite encoded values.",
				})
			}
		}
	}
	if len(extensions) > 0 {
		sort.Strings(extensions)
		findings = append(findings, Finding{
			Code: "extension_properties", Severity: SeverityWarning, File: parsed.file, Card: ref,
			Message:     "card contains extension or unregistered properties",
			Evidence:    strings.Join(extensions, ","),
			Remediation: "Check these fields after a staged import; target behavior is not claimed.",
		})
	}
	if card.Kind() == vcard.KindGroup || len(card[vcard.FieldMember]) > 0 {
		findings = append(findings, Finding{
			Code: "contact_group", Severity: SeverityWarning, File: parsed.file, Card: ref,
			Message:     "card represents or references a contact group",
			Remediation: "Verify group/list membership separately after import; provider group models differ.",
		})
	}
	if profile.ID == "icloud" {
		for _, photo := range card[vcard.FieldPhoto] {
			mediaType := strings.ToLower(strings.TrimSpace(photo.Params.Get("MEDIATYPE")))
			if mediaType == "" {
				mediaType = strings.ToLower(strings.TrimSpace(photo.Params.Get("TYPE")))
			}
			mediaType = strings.TrimPrefix(mediaType, "image/")
			if mediaType != "" && mediaType != "jpeg" && mediaType != "jpg" && mediaType != "png" && mediaType != "gif" && mediaType != "bmp" {
				findings = append(findings, Finding{
					Code: "icloud_photo_type", Severity: SeverityWarning, File: parsed.file, Card: ref,
					Message:     fmt.Sprintf("PHOTO declares %q; Apple's documented iCloud types are JPEG, BMP, PNG, and GIF", mediaType),
					Remediation: "Keep the original photo and stage-test or convert a copy to a documented image type.",
				})
			}
		}
	}

	if profile.MaxCardBytes > 0 && parsed.report.Bytes > profile.MaxCardBytes {
		findings = append(findings, Finding{
			Code: "card_size_limit", Severity: SeverityError, File: parsed.file, Card: ref,
			Message:     fmt.Sprintf("card is %d bytes; %s documents a %d-byte card limit", parsed.report.Bytes, profile.Name, profile.MaxCardBytes),
			Remediation: "Reduce or separately preserve large embedded data before attempting import.",
		})
	}
	if profile.MaxPhotoBytes > 0 && parsed.report.PhotoBytes > profile.MaxPhotoBytes {
		findings = append(findings, Finding{
			Code: "photo_size_limit", Severity: SeverityError, File: parsed.file, Card: ref,
			Message:     fmt.Sprintf("decoded photo is %d bytes; %s documents a %d-byte photo limit", parsed.report.PhotoBytes, profile.Name, profile.MaxPhotoBytes),
			Remediation: "Keep the original image, then resize a copy before import.",
		})
	}
	return findings
}

func analyzeProfile(cards []parsedCard, profile Profile) []Finding {
	var findings []Finding
	count := len(cards)
	if profile.ID == "outlook-new" && count > 0 {
		findings = append(findings, Finding{
			Code: "outlook_new_requires_csv", Severity: SeverityError,
			Message:     "new Outlook documents CSV, not a multi-contact vCard, as its bulk-import format",
			Remediation: "Choose and review an explicit vCard-to-CSV field mapping; keep the VCF as the byte-original backup.",
		})
	}
	if profile.ID == "outlook-classic" && count > 1 {
		findings = append(findings, Finding{
			Code: "outlook_manual_workflow", Severity: SeverityWarning,
			Message:     fmt.Sprintf("classic Outlook's documented direct vCard workflow is one-by-one for this %d-card input", count),
			Remediation: "Use a small staged import or review Microsoft's vCard-to-CSV procedure before committing the full migration.",
		})
	}
	if profile.BatchLimit > 0 && count > profile.BatchLimit {
		severity := SeverityWarning
		if profile.TotalLimit > 0 && count > profile.TotalLimit {
			severity = SeverityError
		}
		findings = append(findings, Finding{
			Code: "batch_limit", Severity: severity,
			Message:     fmt.Sprintf("%d cards exceed %s's documented %d-card batch limit", count, profile.Name, profile.BatchLimit),
			Remediation: "Use the deterministic batch plan and import one batch at a time after testing a small sample.",
		})
	}
	if profile.TotalLimit > 0 && count > profile.TotalLimit {
		findings = append(findings, Finding{
			Code: "total_limit", Severity: SeverityError,
			Message:     fmt.Sprintf("%d supplied cards alone exceed %s's documented %d-contact total limit", count, profile.Name, profile.TotalLimit),
			Remediation: "Do not import until the target quota and the intended retained set are reconciled.",
		})
	}
	if profile.ExistingStateNeeded && count > 0 {
		findings = append(findings, Finding{
			Code: "target_state_unknown", Severity: SeverityInfo,
			Message:     "offline scan cannot see existing target contacts, quotas, duplicates, or organization policy",
			Remediation: "Record the target's current count and test the first batch before deleting any source data.",
		})
	}
	return findings
}

func findDuplicates(cards []parsedCard) []DuplicateGroup {
	type signal struct{ basis, value string }
	bySignal := map[signal][]string{}
	for _, parsed := range cards {
		cardID := parsed.report.ID
		for _, email := range parsed.card.Values(vcard.FieldEmail) {
			if normalized := strings.ToLower(strings.TrimSpace(email)); normalized != "" {
				bySignal[signal{"email", normalized}] = append(bySignal[signal{"email", normalized}], cardID)
			}
		}
		for _, phone := range parsed.card.Values(vcard.FieldTelephone) {
			if normalized := normalizePhone(phone); normalized != "" {
				bySignal[signal{"telephone", normalized}] = append(bySignal[signal{"telephone", normalized}], cardID)
			}
		}
		if uid := strings.ToLower(strings.TrimSpace(parsed.card.Value(vcard.FieldUID))); uid != "" {
			bySignal[signal{"uid", uid}] = append(bySignal[signal{"uid", uid}], cardID)
		}
	}
	var groups []DuplicateGroup
	for s, ids := range bySignal {
		ids = uniqueSorted(ids)
		if len(ids) < 2 {
			continue
		}
		digest := sha256.Sum256([]byte(s.basis + "\x00" + s.value))
		groups = append(groups, DuplicateGroup{
			ID: "sha256:" + hex.EncodeToString(digest[:]), Basis: s.basis, Cards: ids,
			Comment: "Exact normalized signal only; this is not proof that the cards represent the same person.",
		})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].ID < groups[j].ID })
	return groups
}

func normalizePhone(value string) string {
	var b strings.Builder
	for _, r := range value {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		} else if r == '+' && b.Len() == 0 {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if strings.TrimPrefix(out, "+") == "" {
		return ""
	}
	return out
}

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	for _, value := range values {
		seen[value] = true
	}
	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func makeBatches(cards []parsedCard, profile Profile) []Batch {
	if len(cards) == 0 || profile.ID == "outlook-new" {
		return []Batch{}
	}
	limit := profile.BatchLimit
	if limit <= 0 || limit > len(cards) {
		limit = len(cards)
	}
	var batches []Batch
	for start := 0; start < len(cards); start += limit {
		end := start + limit
		if end > len(cards) {
			end = len(cards)
		}
		ids := make([]string, 0, end-start)
		for _, card := range cards[start:end] {
			ids = append(ids, card.report.ID)
		}
		batches = append(batches, Batch{Number: len(batches) + 1, CardCount: len(ids), FirstCard: ids[0], LastCard: ids[len(ids)-1], Cards: ids})
	}
	return batches
}

func sortFindings(findings []Finding) {
	rank := map[Severity]int{SeverityError: 0, SeverityWarning: 1, SeverityInfo: 2}
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if rank[a.Severity] != rank[b.Severity] {
			return rank[a.Severity] < rank[b.Severity]
		}
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Card != b.Card {
			return a.Card < b.Card
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
}

func finalize(report *Report) {
	report.Summary.InputFiles = len(report.Inputs)
	report.Summary.Cards = len(report.Cards)
	report.Summary.DuplicateGroups = len(report.DuplicateGroups)
	report.Summary.Batches = len(report.Batches)
	for _, finding := range report.Findings {
		switch finding.Severity {
		case SeverityError:
			report.Summary.Errors++
		case SeverityWarning:
			report.Summary.Warnings++
		case SeverityInfo:
			report.Summary.Information++
		}
	}
	if report.Summary.Errors > 0 {
		report.Status = StatusBlocked
	} else if report.Summary.Warnings > 0 {
		report.Status = StatusReview
	} else {
		report.Status = StatusReady
	}
}
