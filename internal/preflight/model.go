package preflight

type Status string

const (
	StatusReady   Status = "ready"
	StatusReview  Status = "review_required"
	StatusBlocked Status = "blocked"
)

type Severity string

const (
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

type Finding struct {
	Code        string   `json:"code"`
	Severity    Severity `json:"severity"`
	File        string   `json:"file,omitempty"`
	Card        string   `json:"card,omitempty"`
	Message     string   `json:"message"`
	Evidence    string   `json:"evidence,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
}

type InputReport struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Bytes     int64  `json:"bytes"`
	SHA256    string `json:"sha256"`
	CardCount int    `json:"card_count"`
}

type CardReport struct {
	ID            string         `json:"id"`
	File          string         `json:"file"`
	Ordinal       int            `json:"ordinal"`
	Version       string         `json:"version,omitempty"`
	Kind          string         `json:"kind"`
	Bytes         int            `json:"bytes"`
	PhotoBytes    int            `json:"photo_bytes,omitempty"`
	PropertyCount map[string]int `json:"property_count"`
}

type DuplicateGroup struct {
	ID      string   `json:"id"`
	Basis   string   `json:"basis"`
	Cards   []string `json:"cards"`
	Comment string   `json:"comment"`
}

type Batch struct {
	Number    int      `json:"number"`
	CardCount int      `json:"card_count"`
	FirstCard string   `json:"first_card"`
	LastCard  string   `json:"last_card"`
	Cards     []string `json:"cards"`
}

type Summary struct {
	InputFiles      int `json:"input_files"`
	Cards           int `json:"cards"`
	Errors          int `json:"errors"`
	Warnings        int `json:"warnings"`
	Information     int `json:"information"`
	DuplicateGroups int `json:"duplicate_groups"`
	Batches         int `json:"batches"`
}

type Report struct {
	SchemaVersion   string           `json:"schema_version"`
	ToolVersion     string           `json:"tool_version"`
	Target          Profile          `json:"target"`
	Status          Status           `json:"status"`
	Summary         Summary          `json:"summary"`
	Inputs          []InputReport    `json:"inputs"`
	Cards           []CardReport     `json:"cards"`
	Findings        []Finding        `json:"findings"`
	DuplicateGroups []DuplicateGroup `json:"duplicate_groups"`
	Batches         []Batch          `json:"batches"`
	Limitations     []string         `json:"limitations"`
}

type ScanOptions struct {
	Target  string
	Inputs  []string
	Version string
}
