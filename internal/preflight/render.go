package preflight

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ValidFormat(format string) bool {
	return format == "text" || format == "json" || format == "markdown"
}

func Render(report Report, format string) ([]byte, error) {
	switch format {
	case "json":
		payload, err := json.MarshalIndent(report, "", "  ")
		return append(payload, '\n'), err
	case "text":
		return []byte(renderText(report)), nil
	case "markdown":
		return []byte(renderMarkdown(report)), nil
	default:
		return nil, fmt.Errorf("unknown format %q", format)
	}
}

func renderText(report Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "contact-preflight %s\n", report.ToolVersion)
	fmt.Fprintf(&b, "status: %s\n", report.Status)
	fmt.Fprintf(&b, "target: %s (%s)\n", report.Target.Name, report.Target.ID)
	fmt.Fprintf(&b, "inputs: %d  cards: %d  errors: %d  warnings: %d  duplicate groups: %d  batches: %d\n",
		report.Summary.InputFiles, report.Summary.Cards, report.Summary.Errors, report.Summary.Warnings,
		report.Summary.DuplicateGroups, report.Summary.Batches)
	for _, input := range report.Inputs {
		fmt.Fprintf(&b, "input %s: %s, %d bytes, %d cards, sha256:%s\n", input.ID, input.Name, input.Bytes, input.CardCount, input.SHA256)
	}
	if len(report.Findings) == 0 {
		b.WriteString("findings: none\n")
	} else {
		b.WriteString("findings:\n")
		for _, finding := range report.Findings {
			location := finding.File
			if finding.Card != "" {
				location = finding.Card
			}
			if location != "" {
				location = " " + location
			}
			fmt.Fprintf(&b, "- %s %s%s: %s", strings.ToUpper(string(finding.Severity)), finding.Code, location, finding.Message)
			if finding.Evidence != "" {
				fmt.Fprintf(&b, " [%s]", finding.Evidence)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func renderMarkdown(report Report) string {
	var b strings.Builder
	b.WriteString("# Contact migration preflight\n\n")
	fmt.Fprintf(&b, "- Status: **%s**\n", report.Status)
	fmt.Fprintf(&b, "- Target: %s (`%s`)\n", report.Target.Name, report.Target.ID)
	fmt.Fprintf(&b, "- Inputs: %d; cards: %d; errors: %d; warnings: %d\n", report.Summary.InputFiles, report.Summary.Cards, report.Summary.Errors, report.Summary.Warnings)
	fmt.Fprintf(&b, "- Duplicate groups: %d; planned batches: %d\n\n", report.Summary.DuplicateGroups, report.Summary.Batches)
	b.WriteString("## Inputs\n\n| ID | File | Bytes | Cards | SHA-256 |\n|---|---|---:|---:|---|\n")
	for _, input := range report.Inputs {
		fmt.Fprintf(&b, "| %s | %s | %d | %d | `%s` |\n", input.ID, escapeMarkdown(input.Name), input.Bytes, input.CardCount, input.SHA256)
	}
	b.WriteString("\n## Findings\n\n")
	if len(report.Findings) == 0 {
		b.WriteString("No findings.\n")
	} else {
		for _, finding := range report.Findings {
			location := finding.Card
			if location == "" {
				location = finding.File
			}
			fmt.Fprintf(&b, "- **%s `%s`**", strings.ToUpper(string(finding.Severity)), finding.Code)
			if location != "" {
				fmt.Fprintf(&b, " (%s)", location)
			}
			fmt.Fprintf(&b, ": %s", escapeMarkdown(finding.Message))
			if finding.Remediation != "" {
				fmt.Fprintf(&b, " Action: %s", escapeMarkdown(finding.Remediation))
			}
			b.WriteByte('\n')
		}
	}
	b.WriteString("\n## Limits of this result\n\n")
	for _, limitation := range report.Limitations {
		fmt.Fprintf(&b, "- %s\n", escapeMarkdown(limitation))
	}
	return b.String()
}

func escapeMarkdown(value string) string {
	value = strings.ReplaceAll(value, "|", "\\|")
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return value
}
