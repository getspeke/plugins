package tab_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/getspeke/plugins/tab"
)

func ExampleManifest_DecodeResponse() {
	m := tab.Manifest{
		Version: tab.Version, Kind: tab.Kind, ID: "orders", Name: "Orders",
		Periods: []tab.Period{{Value: "7d", Label: "Last week"}},
		Blocks:  []tab.Block{{Type: tab.KPI, Key: "orders", Title: "Paid orders", Format: tab.Integer}},
	}
	data := []byte(`{"version":1,"period":"7d","metrics":{"orders":42},"tables":{}}`)
	r, err := m.DecodeResponse(data, "7d")
	fmt.Println(r.Metrics["orders"], err)
	// Output: 42 <nil>
}

func starter(t *testing.T) tab.Manifest {
	t.Helper()
	m, err := tab.Parse(tab.StarterManifest())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRevenue(t *testing.T) {
	m := starter(t)
	if !m.ValidPeriod("30d") || m.ValidPeriod("7D") || m.ValidPeriod("") {
		t.Fatal("undeclared period")
	}
	if err := m.TestFixture(tab.StarterFixture()); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`{"period":"7d"}`, `{"response":{}}`,
		strings.Replace(string(tab.StarterFixture()), "7d", "30d", 1),
		strings.Replace(string(tab.StarterFixture()), "7d", "90d", 2),
		strings.Repeat(" ", tab.MaxFixtureBytes) + string(tab.StarterFixture()),
	} {
		if m.TestFixture([]byte(bad)) == nil {
			t.Error("accepted bad fixture")
		}
	}
}

func TestManifest(t *testing.T) {
	for name, change := range map[string]func(*tab.Manifest){
		"kind":           func(m *tab.Manifest) { m.Kind = "card" },
		"version":        func(m *tab.Manifest) { m.Version++ },
		"id":             func(m *tab.Manifest) { m.ID = "x/y" },
		"missing period": func(m *tab.Manifest) { m.Periods = nil },
		"duplicates":     func(m *tab.Manifest) { m.Periods[1].Value = "7d" },
		"query":          func(m *tab.Manifest) { m.Periods[0].Value = "7d&x=1" },
		"format":         func(m *tab.Manifest) { m.Blocks[1].Format = tab.PlainText },
		"html":           func(m *tab.Manifest) { m.Blocks[0].Text = "<img>" },
		"control":        func(m *tab.Manifest) { m.Name = "tab\u202Ename" },
		"invalid UTF-8":  func(m *tab.Manifest) { m.Name = "\xff" },
		"too long":       func(m *tab.Manifest) { m.Name = strings.Repeat("ø", 49) },
		"static":         func(m *tab.Manifest) { m.Blocks = m.Blocks[:1] },
		"binding":        func(m *tab.Manifest) { m.Blocks[1].Key = "daily" },
		"selector":       func(m *tab.Manifest) { m.Blocks[1].Key = "nested.key" },
		"unknown":        func(m *tab.Manifest) { m.Blocks[1].Type = "script" },
		"mixed":          func(m *tab.Manifest) { m.Blocks[1].Text = "hello" },
		"chart order":    func(m *tab.Manifest) { m.Blocks[4].Columns[0].Format = tab.USD },
		"table":          func(m *tab.Manifest) { m.Blocks[5].Columns = nil },
		"column label":   func(m *tab.Manifest) { m.Blocks[5].Columns[0].Label = " " },
	} {
		t.Run(name, func(t *testing.T) {
			m := starter(t)
			change(&m)
			if m.Validate() == nil {
				t.Error("accepted invalid typed manifest")
			}
			data, _ := json.Marshal(m)
			if _, err := tab.Parse(data); err == nil {
				t.Error("accepted invalid JSON manifest")
			}
		})
	}
}

func TestBlockLimit(t *testing.T) {
	m := starter(t)
	note := tab.Block{Type: tab.Text, Text: "Notes"}
	for len(m.Blocks) < 12 {
		m.Blocks = append(m.Blocks, note)
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("12 valid blocks: %v", err)
	}
	m.Blocks = append(m.Blocks, note)
	if m.Validate() == nil {
		t.Fatal("accepted 13 blocks")
	}
}

func TestStrictJSON(t *testing.T) {
	raw := string(tab.StarterManifest())
	for _, bad := range []string{
		raw + raw, raw + "!", strings.Repeat(" ", tab.MaxManifestBytes) + raw,
		strings.Replace(raw, `"id"`, `"ID"`, 1),
		strings.Replace(raw, `"version"`, `"verſion"`, 1),
		strings.Replace(raw, `"id"`, `"i\u0064":"double","id"`, 1),
		strings.Replace(raw, `"text":`, `"key":null,"text":`, 1),
		strings.Replace(raw, `"text":`, `"key":"","text":`, 1),
		strings.Replace(raw, `"text":`, `"html":"hidden","text":`, 1),
		strings.Replace(raw, `"Revenue"`, `"\ud800"`, 1),
		strings.Replace(raw, "Revenue", "\xff", 1),
		strings.Replace(raw, "{", `{"endpoint":"https://example.com",`, 1),
		strings.Repeat("[", 12) + raw + strings.Repeat("]", 12),
	} {
		if _, err := tab.Parse([]byte(bad)); err == nil {
			t.Errorf("accepted malformed manifest %.80q", bad)
		}
	}
}

func TestResponse(t *testing.T) {
	m := starter(t)
	raw := `{"version":1,"period":"30d","metrics":{"total":-5.5,"average":0,"payments":0},"tables":{"daily":[["Day",0]],"plans":[]}}`
	r, err := m.DecodeResponse([]byte(raw), "30d")
	if err != nil || r.Tables["daily"][0][0] != "Day" {
		t.Fatal(err)
	}
	if _, err = m.DecodeResponse([]byte(raw), "7d"); err == nil {
		t.Error("accepted stale data")
	}
	padded := append([]byte(raw), bytes.Repeat([]byte(" "), tab.MaxResponseBytes-len(raw))...)
	if _, err = m.DecodeResponse(padded, "30d"); err != nil {
		t.Fatal(err)
	}
	if _, err = m.DecodeResponse(append(padded, ' '), "30d"); err == nil {
		t.Error("accepted oversized data")
	}
	for from, to := range map[string]string{
		`"version":1`: `"version":2`, `"period"`: `"PERIOD"`, `"tables"`: `"extra":42,"tables"`,
		`"total":-5.5`: `"total":1e500`, `"average":0`: `"average":1000000000001`,
		`"payments":0`: `"payments":1.5`, `"payments"`: `"payments":1,"payments"`,
		`"average"`: `"other"`, `"total"`: `"extra":1,"total"`,
		`"plans"`: `"other":[],"plans"`, `"plans":[]`: `"plans":null`,
		`["Day",0]`: `["Day"]`, `"Day"`: `"<script>"`, `"Day",0`: `"Day","0"`,
		`[["Day",0]]`: `[` + strings.Repeat(`["a",1],`, 100) + `["a",1]]`,
	} {
		data := []byte(strings.Replace(raw, from, to, 1))
		_, err := m.DecodeResponse(data, "30d")
		if err == nil {
			t.Errorf("accepted %s", data)
			continue
		}
		_, again := m.DecodeResponse(data, "30d")
		if again == nil || again.Error() != err.Error() {
			t.Errorf("inconsistent error for %s", from)
		}
	}
}
