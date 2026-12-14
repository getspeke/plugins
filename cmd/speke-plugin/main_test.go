package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getspeke/plugins"
)

func TestToolchain(t *testing.T) {
	for _, m := range plugins.Catalog() {
		file := "../../catalog/" + m.ID + ".json"
		if err := run([]string{"validate", file}); err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"test", file, "../../fixtures/" + m.ID + ".json"}); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(t.TempDir(), "tracker")
	if err := run([]string{"init", dir}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"init", dir}); err == nil {
		t.Error("init overwrote an existing directory")
	}
	manifest := dir + "/plugin.json"
	if err := run([]string{"validate", manifest}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"test", manifest, dir + "/fixture.json"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"test", manifest, "../../fixtures/confluence.json"}); err == nil {
		t.Error("accepted mismatched fixture")
	}
	changed := strings.Replace(string(plugins.StarterManifest()), `"issues"`, `"incident-io"`, 1)
	if err := os.WriteFile(manifest, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"validate", manifest}); err == nil {
		t.Error("accepted a reserved ID")
	}
}

func TestFixtureChecks(t *testing.T) {
	m, _, err := plugins.Resolve(plugins.Manifest{ID: "incident-io"}, "")
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{
		URL:    "https://app.incident.io/team/incidents/INC-123",
		Lookup: "INC-123", Path: "/v2/incidents/123",
		Response: json.RawMessage(`{"incident":{"visibility":"public","name":"Demo","permalink":"https://app.incident.io/team/incidents/123"}}`),
		Expect:   plugins.Card{Title: "Demo", Link: "https://app.incident.io/team/incidents/123"},
	}
	if err := f.check(m); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*fixture){
		"scope":  func(f *fixture) { f.URL = "https://app.incident.io/other/incidents/123" },
		"lookup": func(f *fixture) { f.Lookup = "INC-321" },
		"path":   func(f *fixture) { f.Path += "/extra" },
		"card":   func(f *fixture) { f.Expect.Title = "Wrong" },
		"response": func(f *fixture) {
			f.Response = json.RawMessage(strings.Replace(string(f.Response), "public", "private", 1))
		},
		"size": func(f *fixture) {
			f.Response = json.RawMessage(strings.Replace(string(f.Response), "{", "{"+strings.Repeat(" ", 512<<10), 1))
		},
	} {
		bad := f
		change(&bad)
		if err := bad.check(m); err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
}
