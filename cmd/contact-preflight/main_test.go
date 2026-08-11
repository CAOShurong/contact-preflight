package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "fixtures", name)
}

func TestCLIReadinessExitCodes(t *testing.T) {
	tests := []struct {
		args []string
		want int
	}{
		{[]string{"scan", "--target", "generic", fixture(t, "ready.vcf")}, exitReady},
		{[]string{"scan", "--target", "generic", fixture(t, "review.vcf")}, exitReview},
		{[]string{"scan", "--target", "generic", fixture(t, "blocked.vcf")}, exitBlocked},
		{[]string{"scan", "--target", "outlook-new", fixture(t, "ready.vcf")}, exitBlocked},
	}
	for _, tt := range tests {
		var out, errOut bytes.Buffer
		if got := run(tt.args, &out, &errOut); got != tt.want {
			t.Errorf("run(%v)=%d want %d; stdout=%s stderr=%s", tt.args, got, tt.want, out.String(), errOut.String())
		}
	}
}

func TestCLIJSONDoesNotPrintContactValues(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"scan", "--format", "json", "--target", "generic", fixture(t, "ready.vcf")}, &out, &errOut)
	if code != exitReady {
		t.Fatalf("code=%d stderr=%s", code, errOut.String())
	}
	for _, value := range []string{"Example Person", "example.person@example.com", "+1-202-555-0142"} {
		if strings.Contains(out.String(), value) {
			t.Fatalf("JSON leaked %q", value)
		}
	}
}

func TestCLIRefusesInputAsOutputAndExistingOutput(t *testing.T) {
	path := fixture(t, "ready.vcf")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"scan", "--output", path, path}, &out, &errOut); code != exitOutput {
		t.Fatalf("same output code=%d stderr=%s", code, errOut.String())
	}
	temp := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(temp, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"scan", "--format", "json", "--output", temp, path}, &out, &errOut); code != exitOutput {
		t.Fatalf("existing output code=%d stderr=%s", code, errOut.String())
	}
	data, _ := os.ReadFile(temp)
	if string(data) != "keep" {
		t.Fatalf("existing output changed: %q", data)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("source fixture changed during scans")
	}
}

func TestProfilesAndUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"profiles", "--format", "json"}, &out, &errOut); code != exitReady || !strings.Contains(out.String(), "outlook-new") {
		t.Fatalf("profiles code=%d out=%s err=%s", code, out.String(), errOut.String())
	}
	if code := run(nil, &out, &errOut); code != exitUsage {
		t.Fatalf("empty usage code=%d", code)
	}
}
