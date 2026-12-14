// Package tab validates the data-only Speke channel tab contract.
package tab

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	Version          = 1
	Kind             = "channelTab"
	MaxManifestBytes = 16 << 10
	MaxResponseBytes = 256 << 10
)

// Manifest declares the layout and bindings. The first period is the default.
type Manifest struct {
	Version int      `json:"version"`
	Kind    string   `json:"kind"`
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Periods []Period `json:"periods"`
	Blocks  []Block  `json:"blocks"`
}

type Period struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type BlockType string

const (
	Text     BlockType = "text"
	KPI      BlockType = "kpi"
	BarChart BlockType = "barChart"
	Table    BlockType = "table"
)

// Block is one of text (Text), kpi (Title, Key, Format), or
// barChart/table (Title, Key, Columns). Keys are unique across the tab.
type Block struct {
	Type    BlockType `json:"type"`
	Text    string    `json:"text,omitempty"`
	Title   string    `json:"title,omitempty"`
	Key     string    `json:"key,omitempty"`
	Format  Format    `json:"format,omitempty"`
	Columns []Column  `json:"columns,omitempty"`
}

type Column struct {
	Label  string `json:"label"`
	Format Format `json:"format"`
}

type Format string

const (
	PlainText Format = "text"
	Integer   Format = "integer"
	Decimal   Format = "decimal"
	Percent   Format = "percent"
	USD       Format = "USD"
	EUR       Format = "EUR"
	GBP       Format = "GBP"
	ZAR       Format = "ZAR"
)

func (f Format) numeric() bool {
	switch f {
	case Integer, Decimal, Percent, USD, EUR, GBP, ZAR:
		return true
	}
	return false
}

var (
	idPattern     = regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)
	periodPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	keyPattern    = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
)

func plain(s string, max int) bool {
	if !utf8.ValidString(s) || strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > max {
		return false
	}
	for _, r := range s {
		if r == '<' || r == '>' || r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

// Parse checks a single untrusted JSON manifest before use.
func Parse(data []byte) (Manifest, error) {
	var m Manifest
	if err := decode(data, MaxManifestBytes, &m); err != nil {
		return Manifest{}, err
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// ValidPeriod checks an explicit selection against a validated manifest.
func (m Manifest) ValidPeriod(value string) bool {
	for _, p := range m.Periods {
		if p.Value == value {
			return true
		}
	}
	return false
}

// Validate checks a programmatically constructed manifest, including wire size.
func (m Manifest) Validate() error {
	if m.Version != Version || m.Kind != Kind {
		return errors.New("expected channelTab version 1")
	}
	if !idPattern.MatchString(m.ID) || !plain(m.Name, 48) {
		return errors.New("invalid tab id or name")
	}
	if len(m.Periods) < 1 || len(m.Periods) > 8 {
		return errors.New("expected 1–8 periods")
	}
	seen := map[string]bool{}
	for i, p := range m.Periods {
		if !periodPattern.MatchString(p.Value) || seen[p.Value] || !plain(p.Label, 32) {
			return fmt.Errorf("periods[%d]: expected unique period value and plain label", i)
		}
		seen[p.Value] = true
	}
	if len(m.Blocks) < 1 || len(m.Blocks) > 12 {
		return errors.New("expected 1–12 blocks")
	}
	keys := map[string]bool{}
	for i, b := range m.Blocks {
		if err := b.validate(); err != nil {
			return fmt.Errorf("blocks[%d]: %w", i, err)
		}
		if b.Type != Text {
			if keys[b.Key] {
				return fmt.Errorf("blocks[%d]: duplicate binding key", i)
			}
			keys[b.Key] = true
		}
	}
	if len(keys) == 0 {
		return errors.New("expected at least one data block")
	}
	if data, err := json.Marshal(m); err != nil || len(data) > MaxManifestBytes {
		return errors.New("encoded manifest exceeds 16 KiB")
	}
	return nil
}

func (b Block) validate() error {
	if b.Type == Text {
		if !plain(b.Text, 512) || b.Title != "" || b.Key != "" || b.Format != "" || b.Columns != nil {
			return errors.New("text requires only plain text")
		}
		return nil
	}
	if b.Text != "" || !plain(b.Title, 64) || !keyPattern.MatchString(b.Key) {
		return errors.New("expected a title and binding key")
	}
	switch b.Type {
	case KPI:
		if !b.Format.numeric() || b.Columns != nil {
			return errors.New("kpi requires a numeric format and no columns")
		}
		return nil
	case BarChart:
		if len(b.Columns) != 2 || b.Columns[0].Format != PlainText || !b.Columns[1].Format.numeric() {
			return errors.New("barChart requires a text column followed by a numeric column")
		}
	case Table:
		if len(b.Columns) < 1 || len(b.Columns) > 8 {
			return errors.New("table requires 1–8 columns")
		}
	default:
		return errors.New("unknown block type")
	}
	if b.Format != "" {
		return errors.New("set format on columns")
	}
	for i, c := range b.Columns {
		if !plain(c.Label, 48) || (c.Format != PlainText && !c.Format.numeric()) {
			return fmt.Errorf("columns[%d]: invalid label or format", i)
		}
	}
	return nil
}
