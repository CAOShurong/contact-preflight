package preflight

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeVCF(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "contacts.vcf")
	content = strings.ReplaceAll(strings.TrimSpace(content), "\n", "\r\n") + "\r\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func scanForTest(t *testing.T, target string, paths ...string) Report {
	t.Helper()
	report, err := Scan(ScanOptions{Target: target, Inputs: paths, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func hasCode(report Report, code string) bool {
	for _, finding := range report.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func TestReadyGenericCard(t *testing.T) {
	path := writeVCF(t, `BEGIN:VCARD
VERSION:3.0
FN:李雷
N:李;雷;;;
EMAIL:lei@example.com
TEL;TYPE=CELL:+852 5555 0101
END:VCARD`)
	report := scanForTest(t, "generic", path)
	if report.Status != StatusReady || report.Summary.Cards != 1 {
		t.Fatalf("unexpected report: status=%s summary=%+v findings=%+v", report.Status, report.Summary, report.Findings)
	}
	if report.Cards[0].Version != "3.0" {
		t.Fatalf("version=%q", report.Cards[0].Version)
	}
}

func TestDuplicateReportRedactsValuesAndIsDeterministic(t *testing.T) {
	path := writeVCF(t, `BEGIN:VCARD
VERSION:3.0
FN:Private Alpha
EMAIL:Very.Private@example.com
END:VCARD
BEGIN:VCARD
VERSION:3.0
FN:Private Beta
EMAIL:very.private@EXAMPLE.COM
END:VCARD`)
	first := scanForTest(t, "generic", path)
	second := scanForTest(t, "generic", path)
	if first.Status != StatusReview || !hasCode(first, "duplicate_candidate") {
		t.Fatalf("expected duplicate review: %+v", first.Findings)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if string(a) != string(b) {
		t.Fatal("same bytes and profile produced different JSON")
	}
	for _, secret := range []string{"Private Alpha", "Private Beta", "Very.Private@example.com", "very.private@EXAMPLE.COM"} {
		if strings.Contains(string(a), secret) {
			t.Fatalf("report leaked %q", secret)
		}
	}
}

func TestMalformedAndMissingRequiredFieldBlock(t *testing.T) {
	missingEnd := writeVCF(t, `BEGIN:VCARD
VERSION:4.0
FN:Broken`)
	report := scanForTest(t, "generic", missingEnd)
	if report.Status != StatusBlocked || !hasCode(report, "missing_end") || !hasCode(report, "no_cards") {
		t.Fatalf("expected structural block: %+v", report.Findings)
	}

	missingFN := writeVCF(t, `BEGIN:VCARD
VERSION:4.0
EMAIL:missing@example.com
END:VCARD`)
	report = scanForTest(t, "generic", missingFN)
	if report.Status != StatusBlocked || !hasCode(report, "missing_formatted_name") {
		t.Fatalf("expected required-field block: %+v", report.Findings)
	}

	badParameter := writeVCF(t, `BEGIN:VCARD
VERSION:3.0
FN:Broken parameter
EMAIL;TYPE="home:broken@example.com
END:VCARD`)
	report = scanForTest(t, "generic", badParameter)
	if report.Status != StatusBlocked || !hasCode(report, "unparsed_property") {
		t.Fatalf("expected malformed parameter block: %+v", report.Findings)
	}
}

func TestICloudLimitsCardAndPhoto(t *testing.T) {
	photo := base64.StdEncoding.EncodeToString(make([]byte, 225*1024))
	path := writeVCF(t, "BEGIN:VCARD\nVERSION:3.0\nFN:Large Photo\nPHOTO;ENCODING=b;TYPE=JPEG:"+photo+"\nEND:VCARD")
	report := scanForTest(t, "icloud", path)
	if report.Status != StatusBlocked || !hasCode(report, "photo_size_limit") || !hasCode(report, "card_size_limit") {
		t.Fatalf("expected iCloud size blocks: %+v", report.Findings)
	}
}

func TestGoogleBatchPlan(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 3001; i++ {
		b.WriteString("BEGIN:VCARD\nVERSION:3.0\nFN:Example ")
		b.WriteString(string(rune(0x1000 + i)))
		b.WriteString("\nEND:VCARD\n")
	}
	path := writeVCF(t, b.String())
	report := scanForTest(t, "google", path)
	if report.Status != StatusReview || len(report.Batches) != 2 || report.Batches[0].CardCount != 3000 || report.Batches[1].CardCount != 1 {
		t.Fatalf("unexpected Google batch plan: status=%s batches=%+v findings=%+v", report.Status, report.Batches, report.Findings)
	}
}

func TestOutlookNewBlocksVCardWithoutConverting(t *testing.T) {
	path := writeVCF(t, `BEGIN:VCARD
VERSION:3.0
FN:Example
END:VCARD`)
	report := scanForTest(t, "outlook-new", path)
	if report.Status != StatusBlocked || !hasCode(report, "outlook_new_requires_csv") || len(report.Batches) != 0 {
		t.Fatalf("unexpected new Outlook result: %+v", report)
	}
}

func TestLegacyEncodingAndGroupRequireReview(t *testing.T) {
	path := writeVCF(t, `BEGIN:VCARD
VERSION:2.1
FN;CHARSET=ISO-8859-1;ENCODING=QUOTED-PRINTABLE:J=F6rg
KIND:group
X-ADDRESSBOOKSERVER-MEMBER:urn:uuid:example
END:VCARD`)
	report := scanForTest(t, "generic", path)
	for _, code := range []string{"legacy_vcard_21", "legacy_charset", "quoted_printable_value", "contact_group", "extension_properties"} {
		if !hasCode(report, code) {
			t.Errorf("missing finding %s in %+v", code, report.Findings)
		}
	}
	if report.Status != StatusReview {
		t.Fatalf("status=%s", report.Status)
	}
}

func TestInputHashAndOrderAreStable(t *testing.T) {
	a := writeVCF(t, "BEGIN:VCARD\nVERSION:3.0\nFN:A\nEND:VCARD")
	dir := t.TempDir()
	b := filepath.Join(dir, "b.vcf")
	if err := os.WriteFile(b, []byte("BEGIN:VCARD\r\nVERSION:3.0\r\nFN:B\r\nEND:VCARD\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	report := scanForTest(t, "generic", b, a)
	if len(report.Inputs) != 2 || report.Inputs[0].SHA256 == "" || report.Inputs[1].SHA256 == "" {
		t.Fatalf("missing input evidence: %+v", report.Inputs)
	}
	if report.Cards[0].ID != "card-000001" || report.Cards[1].ID != "card-000002" {
		t.Fatalf("unexpected card IDs: %+v", report.Cards)
	}
}
