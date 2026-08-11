package preflight

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	vcard "github.com/emersion/go-vcard"
)

const maxInputBytes = 512 * 1024 * 1024

type parsedCard struct {
	report CardReport
	card   vcard.Card
	file   string
	raw    []byte
}

func Scan(opts ScanOptions) (Report, error) {
	profile, ok := ProfileByID(opts.Target)
	if !ok {
		return Report{}, fmt.Errorf("unknown target %q", opts.Target)
	}
	report := Report{
		SchemaVersion:   "1",
		ToolVersion:     opts.Version,
		Target:          profile,
		Status:          StatusReady,
		Inputs:          []InputReport{},
		Cards:           []CardReport{},
		Findings:        []Finding{},
		DuplicateGroups: []DuplicateGroup{},
		Batches:         []Batch{},
		Limitations: []string{
			"This scan proves properties of the supplied bytes, not that a provider exported every contact.",
			"Importer behavior can change after the profile references were published.",
			"Existing contacts, quotas, organization policies, and the result of a real import are not observable offline.",
			"Duplicate signals are candidates only; no identities are merged or deleted.",
		},
	}

	inputs := append([]string(nil), opts.Inputs...)
	sort.SliceStable(inputs, func(i, j int) bool {
		ai, _ := filepath.Abs(inputs[i])
		aj, _ := filepath.Abs(inputs[j])
		return strings.ToLower(filepath.Clean(ai)) < strings.ToLower(filepath.Clean(aj))
	})

	var cards []parsedCard
	for fileIndex, input := range inputs {
		fileID := fmt.Sprintf("file-%04d", fileIndex+1)
		parsed, inputReport, findings, err := scanFile(input, fileID)
		if err != nil {
			return Report{}, err
		}
		report.Inputs = append(report.Inputs, inputReport)
		report.Findings = append(report.Findings, findings...)
		cards = append(cards, parsed...)
	}

	for i := range cards {
		oldID := cards[i].report.ID
		cards[i].report.ID = fmt.Sprintf("card-%06d", i+1)
		for findingIndex := range report.Findings {
			if report.Findings[findingIndex].Card == oldID {
				report.Findings[findingIndex].Card = cards[i].report.ID
			}
		}
		report.Cards = append(report.Cards, cards[i].report)
		report.Findings = append(report.Findings, analyzeCard(cards[i], profile)...)
	}

	report.DuplicateGroups = findDuplicates(cards)
	for _, group := range report.DuplicateGroups {
		report.Findings = append(report.Findings, Finding{
			Code:        "duplicate_candidate",
			Severity:    SeverityWarning,
			Message:     fmt.Sprintf("%d cards share an exact normalized %s", len(group.Cards), group.Basis),
			Evidence:    group.ID,
			Remediation: "Review these cards in the source and target address books; do not merge on this signal alone.",
		})
	}

	report.Findings = append(report.Findings, analyzeProfile(cards, profile)...)
	report.Batches = makeBatches(cards, profile)
	sortFindings(report.Findings)
	finalize(&report)
	return report, nil
}

func scanFile(path, fileID string) ([]parsedCard, InputReport, []Finding, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return nil, InputReport{}, nil, fmt.Errorf("stat %q: %w", path, err)
	}
	if !stat.Mode().IsRegular() {
		return nil, InputReport{}, nil, fmt.Errorf("input %q is not a regular file", path)
	}
	if stat.Size() > maxInputBytes {
		return nil, InputReport{}, nil, fmt.Errorf("input %q exceeds the %d-byte safety limit", path, maxInputBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, InputReport{}, nil, fmt.Errorf("read %q: %w", path, err)
	}
	hash := sha256.Sum256(data)
	input := InputReport{ID: fileID, Name: filepath.Base(path), Bytes: int64(len(data)), SHA256: hex.EncodeToString(hash[:])}
	var findings []Finding
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		data = data[3:]
		findings = append(findings, Finding{Code: "utf8_bom", Severity: SeverityInfo, File: fileID, Message: "UTF-8 byte-order mark was ignored"})
	}
	if !utf8.Valid(data) {
		findings = append(findings, Finding{
			Code: "invalid_utf8", Severity: SeverityError, File: fileID,
			Message:     "input is not valid UTF-8",
			Remediation: "Re-export as UTF-8 or convert from a known source encoding without replacing undecodable bytes.",
		})
		return nil, input, findings, nil
	}
	if bytes.Contains(data, []byte{'\n'}) && !bytes.Contains(data, []byte{'\r', '\n'}) {
		findings = append(findings, Finding{
			Code: "non_crlf_line_endings", Severity: SeverityInfo, File: fileID,
			Message:     "file uses LF line endings instead of the vCard CRLF form",
			Remediation: "Confirm the target importer accepts LF-only files or re-export without editing contact values.",
		})
	}

	segments, structural := segmentCards(data, fileID)
	findings = append(findings, structural...)
	input.CardCount = len(segments)
	if len(segments) == 0 {
		findings = append(findings, Finding{Code: "no_cards", Severity: SeverityError, File: fileID, Message: "no complete BEGIN:VCARD/END:VCARD block was found"})
		return nil, input, findings, nil
	}

	parsed := make([]parsedCard, 0, len(segments))
	for i, raw := range segments {
		cardRef := fmt.Sprintf("%s-card-%06d", fileID, i+1)
		dec := vcard.NewDecoder(bytes.NewReader(raw))
		card, err := dec.Decode()
		if err != nil {
			findings = append(findings, Finding{Code: "parse_error", Severity: SeverityError, File: fileID, Card: cardRef, Message: err.Error()})
			continue
		}
		if extra, err := dec.Decode(); err != io.EOF || extra != nil {
			findings = append(findings, Finding{Code: "multiple_cards_in_segment", Severity: SeverityError, File: fileID, Card: cardRef, Message: "parser observed unexpected data after the card"})
		}
		propertyCount := make(map[string]int, len(card))
		for name, fields := range card {
			propertyCount[name] = len(fields)
		}
		photoBytes, photoFindings := inspectPhotos(card, fileID, cardRef)
		findings = append(findings, photoFindings...)
		findings = append(findings, validateLogicalLines(raw, fileID, cardRef)...)
		findings = append(findings, compareParsedProperties(raw, card, fileID, cardRef)...)
		kind := string(card.Kind())
		if kind == "" {
			kind = "individual"
		}
		parsed = append(parsed, parsedCard{
			card: card, file: fileID, raw: raw,
			report: CardReport{
				ID: cardRef, File: fileID, Ordinal: i + 1, Version: strings.TrimSpace(card.Value(vcard.FieldVersion)),
				Kind: kind, Bytes: len(raw), PhotoBytes: photoBytes, PropertyCount: propertyCount,
			},
		})
	}
	return parsed, input, findings, nil
}

func segmentCards(data []byte, fileID string) ([][]byte, []Finding) {
	normalized := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	normalized = bytes.ReplaceAll(normalized, []byte("\r"), []byte("\n"))
	lines := bytes.Split(normalized, []byte("\n"))
	var segments [][]byte
	var findings []Finding
	var current bytes.Buffer
	inCard := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(string(line))
		upper := strings.ToUpper(trimmed)
		switch upper {
		case "BEGIN:VCARD":
			if inCard {
				findings = append(findings, Finding{Code: "nested_begin", Severity: SeverityError, File: fileID, Message: fmt.Sprintf("nested BEGIN:VCARD at line %d", i+1)})
				current.Reset()
			}
			inCard = true
			current.Write(line)
			current.WriteString("\r\n")
		case "END:VCARD":
			if !inCard {
				findings = append(findings, Finding{Code: "orphan_end", Severity: SeverityError, File: fileID, Message: fmt.Sprintf("END:VCARD without BEGIN at line %d", i+1)})
				continue
			}
			current.Write(line)
			current.WriteString("\r\n")
			segments = append(segments, append([]byte(nil), current.Bytes()...))
			current.Reset()
			inCard = false
		default:
			if inCard {
				current.Write(line)
				current.WriteString("\r\n")
			} else if trimmed != "" {
				findings = append(findings, Finding{Code: "data_outside_card", Severity: SeverityError, File: fileID, Message: fmt.Sprintf("non-empty data outside a vCard at line %d", i+1)})
			}
		}
	}
	if inCard {
		findings = append(findings, Finding{Code: "missing_end", Severity: SeverityError, File: fileID, Message: "final vCard has no END:VCARD"})
	}
	return segments, findings
}

func validateLogicalLines(raw []byte, fileID, cardID string) []Finding {
	logical := logicalLines(raw)
	var findings []Finding
	for i, line := range logical {
		upper := strings.ToUpper(strings.TrimSpace(line))
		if upper == "BEGIN:VCARD" || upper == "END:VCARD" {
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon < 1 {
			findings = append(findings, Finding{Code: "malformed_property", Severity: SeverityError, File: fileID, Card: cardID, Message: fmt.Sprintf("logical property %d has no name/value separator", i+1)})
			continue
		}
		name := propertyName(line[:colon])
		if name == "" || strings.IndexFunc(name, func(r rune) bool { return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-') }) >= 0 {
			findings = append(findings, Finding{Code: "invalid_property_name", Severity: SeverityError, File: fileID, Card: cardID, Message: fmt.Sprintf("logical property %d has an invalid property name", i+1)})
		}
	}
	return findings
}

func logicalLines(raw []byte) []string {
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	logical := make([]string, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(logical) > 0 {
			logical[len(logical)-1] += line[1:]
			continue
		}
		if len(logical) > 0 && strings.Contains(strings.ToUpper(logical[len(logical)-1]), "ENCODING=QUOTED-PRINTABLE") && strings.HasSuffix(logical[len(logical)-1], "=") {
			logical[len(logical)-1] = strings.TrimSuffix(logical[len(logical)-1], "=") + line
			continue
		}
		logical = append(logical, line)
	}
	return logical
}

func propertyName(header string) string {
	name := header
	if semicolon := strings.IndexByte(name, ';'); semicolon >= 0 {
		name = name[:semicolon]
	}
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		name = name[dot+1:]
	}
	return strings.ToUpper(name)
}

func compareParsedProperties(raw []byte, card vcard.Card, fileID, cardID string) []Finding {
	expected := map[string]int{}
	for _, line := range logicalLines(raw) {
		upper := strings.ToUpper(strings.TrimSpace(line))
		if upper == "BEGIN:VCARD" || upper == "END:VCARD" {
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon < 1 {
			continue
		}
		name := propertyName(line[:colon])
		if name != "" {
			expected[name]++
		}
	}
	var findings []Finding
	for name, count := range expected {
		if parsed := len(card[name]); parsed < count {
			findings = append(findings, Finding{
				Code: "unparsed_property", Severity: SeverityError, File: fileID, Card: cardID,
				Message:     fmt.Sprintf("%s has %d logical occurrence(s), but the parser accepted %d", name, count, parsed),
				Remediation: "Repair malformed parameters or quoting before trusting an import.",
			})
		}
	}
	return findings
}

func inspectPhotos(card vcard.Card, fileID, cardID string) (int, []Finding) {
	maxBytes := 0
	var findings []Finding
	for _, field := range card[vcard.FieldPhoto] {
		value := strings.TrimSpace(field.Value)
		encoding := strings.ToLower(field.Params.Get("ENCODING"))
		if strings.HasPrefix(strings.ToLower(value), "data:") {
			comma := strings.IndexByte(value, ',')
			if comma < 0 || !strings.Contains(strings.ToLower(value[:comma]), ";base64") {
				findings = append(findings, Finding{Code: "photo_data_uri", Severity: SeverityWarning, File: fileID, Card: cardID, Message: "PHOTO data URI is not a base64 data URI"})
				continue
			}
			value = value[comma+1:]
			encoding = "base64"
		}
		if encoding == "b" || encoding == "base64" {
			compact := strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) {
					return -1
				}
				return r
			}, value)
			decoded, err := base64.StdEncoding.DecodeString(compact)
			if err != nil {
				findings = append(findings, Finding{Code: "invalid_photo_base64", Severity: SeverityError, File: fileID, Card: cardID, Message: "embedded PHOTO is not valid base64"})
				continue
			}
			if len(decoded) > maxBytes {
				maxBytes = len(decoded)
			}
		} else if u, err := url.Parse(value); err == nil && u.IsAbs() {
			findings = append(findings, Finding{
				Code: "remote_photo_reference", Severity: SeverityWarning, File: fileID, Card: cardID,
				Message:     "PHOTO is a remote URI; contact-preflight did not fetch it",
				Remediation: "Verify whether the target importer preserves or fetches remote photos without relying on this offline scan.",
			})
		} else if value != "" {
			findings = append(findings, Finding{Code: "unknown_photo_encoding", Severity: SeverityWarning, File: fileID, Card: cardID, Message: "PHOTO encoding could not be measured safely"})
		}
	}
	return maxBytes, findings
}
