package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/CAOShurong/contact-preflight/internal/preflight"
)

const (
	exitReady   = 0
	exitReview  = 2
	exitBlocked = 3
	exitUsage   = 64
	exitOutput  = 73
	exitIO      = 74
)

var version = "0.1.2"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return exitUsage
	}

	switch args[0] {
	case "scan":
		return runScan(args[1:], stdout, stderr)
	case "profiles":
		return runProfiles(args[1:], stdout, stderr)
	case "version", "--version", "-version":
		fmt.Fprintf(stdout, "contact-preflight %s\n", version)
		return exitReady
	case "help", "--help", "-h":
		printUsage(stdout)
		return exitReady
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		printUsage(stderr)
		return exitUsage
	}
}

func runScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	target := fs.String("target", "generic", "target profile: generic, google, icloud, outlook-new, outlook-classic")
	format := fs.String("format", "text", "report format: text, json, markdown")
	output := fs.String("output", "", "write the report to a new file instead of stdout")
	force := fs.Bool("force", false, "replace an existing report file (never replaces an input)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: contact-preflight scan [options] FILE.vcf [FILE.vcf ...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return exitUsage
	}
	if !preflight.ValidFormat(*format) {
		fmt.Fprintf(stderr, "unsupported format %q\n", *format)
		return exitUsage
	}
	if _, ok := preflight.ProfileByID(*target); !ok {
		fmt.Fprintf(stderr, "unknown target profile %q\n", *target)
		return exitUsage
	}

	inputs := fs.Args()
	if *output != "" {
		if err := ensureOutputIsNotInput(*output, inputs); err != nil {
			fmt.Fprintln(stderr, err)
			return exitOutput
		}
	}

	report, err := preflight.Scan(preflight.ScanOptions{
		Target:  *target,
		Inputs:  inputs,
		Version: version,
	})
	if err != nil {
		fmt.Fprintf(stderr, "scan failed: %v\n", err)
		return exitIO
	}
	payload, err := preflight.Render(report, *format)
	if err != nil {
		fmt.Fprintf(stderr, "render failed: %v\n", err)
		return exitOutput
	}
	if *output == "" {
		if _, err := stdout.Write(payload); err != nil {
			fmt.Fprintf(stderr, "write report: %v\n", err)
			return exitOutput
		}
	} else if err := writeReport(*output, payload, *force); err != nil {
		fmt.Fprintf(stderr, "write report: %v\n", err)
		return exitOutput
	}

	switch report.Status {
	case preflight.StatusReady:
		return exitReady
	case preflight.StatusReview:
		return exitReview
	default:
		return exitBlocked
	}
}

func runProfiles(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profiles", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "text", "output format: text or json")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 0 || (*format != "text" && *format != "json") {
		fmt.Fprintln(stderr, "usage: contact-preflight profiles [--format text|json]")
		return exitUsage
	}
	payload, err := preflight.RenderProfiles(*format)
	if err != nil {
		fmt.Fprintf(stderr, "render profiles: %v\n", err)
		return exitOutput
	}
	_, _ = stdout.Write(payload)
	return exitReady
}

func ensureOutputIsNotInput(output string, inputs []string) error {
	out, err := filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolve output: %w", err)
	}
	for _, input := range inputs {
		in, err := filepath.Abs(input)
		if err != nil {
			return fmt.Errorf("resolve input %q: %w", input, err)
		}
		if strings.EqualFold(filepath.Clean(out), filepath.Clean(in)) {
			return errors.New("refusing to replace an input file with a report")
		}
		outInfo, outErr := os.Stat(out)
		inInfo, inErr := os.Stat(in)
		if outErr == nil && inErr == nil && os.SameFile(outInfo, inInfo) {
			return errors.New("refusing to replace an input file reached through another path")
		}
	}
	return nil
}

func writeReport(path string, payload []byte, force bool) error {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return errors.New("refusing to write a report through a symbolic link")
	}
	flag := os.O_WRONLY | os.O_CREATE
	if force {
		flag |= os.O_TRUNC
	} else {
		flag |= os.O_EXCL
	}
	f, err := os.OpenFile(path, flag, 0o600)
	if err != nil {
		return err
	}
	name := f.Name()
	createdNew := !force
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		if createdNew {
			_ = os.Remove(name)
		}
		return err
	}
	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		if createdNew {
			_ = os.Remove(name)
		}
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		if createdNew {
			_ = os.Remove(name)
		}
		return err
	}
	return f.Close()
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `contact-preflight inspects vCard exports locally before an import.

usage:
  contact-preflight scan [options] FILE.vcf [FILE.vcf ...]
  contact-preflight profiles [--format text|json]
  contact-preflight version

Readiness exit codes: 0 ready, 2 review required, 3 blocked.
Operational exit codes: 64 usage, 73 output, 74 input/I/O.`)
}
