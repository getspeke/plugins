package plugins

import (
	"strings"
	"testing"
)

func TestProject(t *testing.T) {
	m, _, err := Resolve(Manifest{ID: "incident-io"}, "")
	if err != nil {
		t.Fatal(err)
	}
	const link = "https://app.incident.io/incidents/123"
	incident := map[string]any{
		"visibility": "public", "name": " Developer 👩‍💻 ", "permalink": link,
		"reference": "prefix-blocked", "severity": map[string]any{"name": 37},
		"incident_status": map[string]any{"name": "Invalid\u202estatus"},
	}
	doc := map[string]any{"incident": incident}
	card, err := Project(doc, m, []string{"", "blocked"})
	if err != nil || card != (Card{Title: "Developer 👩‍💻", Link: link}) {
		t.Fatalf("unexpected card %+v, error %v", card, err)
	}
	if card, err := Project(doc, m, []string{"public"}); err != ErrDenied || card != (Card{}) {
		t.Fatalf("blocked visibility passed the required-value check: %+v, %v", card, err)
	}
	for _, tc := range []struct {
		field string
		value any
		want  error
	}{
		{"visibility", "private", ErrDenied},
		{"name", nil, ErrUnavailable},
		{"name", "contains blocked value", ErrUnavailable},
		{"name", strings.Repeat("é", 513), ErrUnavailable},
		{"permalink", "https://example.com/incidents/123", ErrUnavailable},
		{"permalink", "https://app.incident.io/blocked/incidents/123", ErrUnavailable},
	} {
		old := incident[tc.field]
		incident[tc.field] = tc.value
		card, err := Project(doc, m, []string{"blocked"})
		if err != tc.want || card != (Card{}) {
			t.Errorf("%s: got %+v, %v, want empty card, %v", tc.field, card, err, tc.want)
		}
		incident[tc.field] = old
	}
}

func TestValidTitle(t *testing.T) {
	if !ValidTitle(strings.Repeat("😀", 120)) || !ValidTitle("Developer 👩‍💻") {
		t.Error("rejected valid title")
	}
	for _, title := range []string{" ", "two\nlines", "a\u2028b", "a\u2029b", "a\u202eb", strings.Repeat("😀", 121)} {
		if ValidTitle(title) {
			t.Errorf("accepted invalid title %q", title)
		}
	}
}
