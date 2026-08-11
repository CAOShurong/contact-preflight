# Contributing

Contributions are welcome when they preserve the project's read-only and evidence-first boundary.

## Development

Use the Go version declared by `go.mod`.

```bash
go test ./... -count=1
# Run go test -race ./... -count=1 when a C toolchain is available.
go vet ./...
gofmt -w cmd internal scripts
git diff --exit-code
go build -trimpath -o contact-preflight ./cmd/contact-preflight
go run ./scripts/acceptance --binary ./contact-preflight --root .
```

On Windows, add `.exe` to the binary path.

## Pull requests

- Open an issue for behavior or profile changes.
- Keep provider claims tied to an official source and an observation date.
- Add a synthetic regression fixture and assert the real exit code.
- Preserve deterministic output and default value redaction.
- Do not add telemetry, runtime network access, automatic merging, or source mutation.
- Do not commit a real contact, export, report, screenshot, or hash derived from personal data.
- Explain any new dependency's license, maintenance, security, and binary-size cost.

By contributing, you agree that your contribution is licensed under the MIT License.
