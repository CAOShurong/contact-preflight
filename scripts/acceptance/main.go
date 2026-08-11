package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	binary := flag.String("binary", "", "path to a built contact-preflight binary")
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if *binary == "" {
		fmt.Fprintln(os.Stderr, "--binary is required")
		os.Exit(64)
	}
	absBinary, err := filepath.Abs(*binary)
	if err != nil {
		panic(err)
	}

	run(absBinary, 0, "version")
	ready := run(absBinary, 0, "scan", "--target", "generic", "--format", "json", filepath.Join(*root, "fixtures", "ready.vcf"))
	for _, private := range []string{"Example Person", "example.person@example.com", "+1-202-555-0142"} {
		if bytes.Contains(ready, []byte(private)) {
			panic(fmt.Sprintf("default JSON leaked contact value %q", private))
		}
	}
	review := run(absBinary, 2, "scan", "--target", "generic", "--format", "json", filepath.Join(*root, "fixtures", "review.vcf"))
	if !bytes.Contains(review, []byte(`"status": "review_required"`)) || !bytes.Contains(review, []byte(`"code": "duplicate_candidate"`)) {
		panic("review fixture did not produce the expected duplicate review")
	}
	blocked := run(absBinary, 3, "scan", "--target", "outlook-new", "--format", "json", filepath.Join(*root, "fixtures", "ready.vcf"))
	if !bytes.Contains(blocked, []byte(`"code": "outlook_new_requires_csv"`)) {
		panic("Outlook failure path did not report the required CSV boundary")
	}

	dir, err := os.MkdirTemp("", "contact-preflight-acceptance-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	reportPath := filepath.Join(dir, "report.md")
	run(absBinary, 0, "scan", "--target", "generic", "--format", "markdown", "--output", reportPath, filepath.Join(*root, "fixtures", "ready.vcf"))
	data, err := os.ReadFile(reportPath)
	if err != nil || !bytes.Contains(data, []byte("Status: **ready**")) {
		panic("explicit Markdown report was not written and observed")
	}

	fmt.Println("acceptance: ready=0 review=2 blocked=3 redaction=passed report-write=passed")
}

func run(binary string, expected int, args ...string) []byte {
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "NO_COLOR=1")
	output, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			panic(err)
		}
	}
	if code != expected {
		panic(fmt.Sprintf("%s %s exited %d, expected %d\n%s", binary, strings.Join(args, " "), code, expected, output))
	}
	return output
}
