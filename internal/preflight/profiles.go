package preflight

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Reference struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Profile struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	Input               string      `json:"input"`
	BatchLimit          int         `json:"batch_limit,omitempty"`
	TotalLimit          int         `json:"total_limit,omitempty"`
	MaxCardBytes        int         `json:"max_card_bytes,omitempty"`
	MaxPhotoBytes       int         `json:"max_photo_bytes,omitempty"`
	ExistingStateNeeded bool        `json:"existing_state_needed"`
	Notes               []string    `json:"notes"`
	References          []Reference `json:"references"`
}

var profiles = map[string]Profile{
	"generic": {
		ID:         "generic",
		Name:       "Generic vCard structure",
		Input:      "vCard",
		Notes:      []string{"Checks file structure and conservative duplicate signals without claiming compatibility with a specific importer."},
		References: []Reference{{Title: "RFC 6350: vCard Format Specification", URL: "https://www.rfc-editor.org/rfc/rfc6350"}},
	},
	"google": {
		ID:                  "google",
		Name:                "Google Contacts",
		Input:               "vCard or CSV",
		BatchLimit:          3000,
		TotalLimit:          25000,
		ExistingStateNeeded: true,
		Notes: []string{
			"Google documents a 3,000-contact import batch limit and a 25,000-contact account limit.",
			"The scan cannot see contacts already stored in the target account.",
		},
		References: []Reference{
			{Title: "Import contacts into Google Contacts", URL: "https://support.google.com/contacts/answer/15147365?hl=en-GB"},
			{Title: "Google Contacts limits", URL: "https://support.google.com/contacts/answer/148779?hl=en"},
		},
	},
	"icloud": {
		ID:                  "icloud",
		Name:                "iCloud Contacts",
		Input:               "vCard",
		BatchLimit:          50000,
		TotalLimit:          50000,
		MaxCardBytes:        256 * 1024,
		MaxPhotoBytes:       224 * 1024,
		ExistingStateNeeded: true,
		Notes: []string{
			"Apple documents vCard, contact-card, photo, and account limits.",
			"The scan cannot see contacts or storage already used in the target account.",
		},
		References: []Reference{
			{Title: "Limits for iCloud Contacts", URL: "https://support.apple.com/en-us/103188"},
			{Title: "Import, export, or print contacts on iCloud.com", URL: "https://support.apple.com/guide/icloud/mmfba748b2/icloud"},
		},
	},
	"outlook-new": {
		ID:                  "outlook-new",
		Name:                "New Outlook",
		Input:               "CSV for bulk import",
		ExistingStateNeeded: true,
		Notes: []string{
			"Microsoft documents CSV as the bulk-import path for new Outlook.",
			"This release does not convert vCard to CSV because conversion can discard fields and needs an explicit mapping decision.",
		},
		References: []Reference{{Title: "Import or export contacts in Outlook using CSV", URL: "https://support.microsoft.com/office/export-contacts-from-outlook-for-windows-10f09abd-643c-4495-bb80-543714eca73f"}},
	},
	"outlook-classic": {
		ID:                  "outlook-classic",
		Name:                "Classic Outlook",
		Input:               "Individual vCards or converted CSV",
		ExistingStateNeeded: true,
		Notes: []string{
			"Microsoft documents one-by-one vCard handling and a conversion-to-CSV path for bulk migration.",
			"This release reports the workflow cost but does not perform a lossy conversion.",
		},
		References: []Reference{
			{Title: "Import vCards to Outlook contacts", URL: "https://support.microsoft.com/en-us/outlook/import-vcards-to-outlook-contacts"},
			{Title: "Import contacts from iCloud vCard to Outlook", URL: "https://support.microsoft.com/en-us/outlook/import-contacts-from-icloud-vcard-vcf-file-to-outlook"},
		},
	},
}

func ProfileByID(id string) (Profile, bool) {
	p, ok := profiles[strings.ToLower(id)]
	return p, ok
}

func Profiles() []Profile {
	ids := make([]string, 0, len(profiles))
	for id := range profiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]Profile, 0, len(ids))
	for _, id := range ids {
		out = append(out, profiles[id])
	}
	return out
}

func RenderProfiles(format string) ([]byte, error) {
	if format == "json" {
		payload, err := json.MarshalIndent(Profiles(), "", "  ")
		return append(payload, '\n'), err
	}
	var b strings.Builder
	for _, p := range Profiles() {
		fmt.Fprintf(&b, "%s\t%s\tinput=%s", p.ID, p.Name, p.Input)
		if p.BatchLimit > 0 {
			fmt.Fprintf(&b, "\tbatch_limit=%d", p.BatchLimit)
		}
		b.WriteByte('\n')
	}
	return []byte(b.String()), nil
}
