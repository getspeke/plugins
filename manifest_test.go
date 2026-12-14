package plugins

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestEmbeddedCopies(t *testing.T) {
	data := StarterManifest()
	data[0] = 0
	if _, err := Parse(StarterManifest()); err != nil {
		t.Fatal(err)
	}
	if len(Catalog()) < 2 {
		t.Fatal("missing catalog plugins")
	}
	for _, m := range Catalog() {
		raw, err := os.ReadFile("catalog/" + m.ID + ".json")
		if err != nil {
			t.Fatal(err)
		}
		want, err := Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		resolved, official, err := Resolve(m, "team")
		if !official || err != nil {
			t.Fatalf("resolve %s: %v", m.ID, err)
		}
		for _, result := range []Manifest{m, resolved} {
			result.Links[0].Path = "/changed"
			if result.Require != nil {
				result.Require["key"] = "changed"
			}
			if result.Create != nil {
				result.Create.Body["name"] = "changed"
				result.Create.Label = "changed"
			}
		}
		found := false
		for _, fresh := range Catalog() {
			if m.ID == fresh.ID {
				found = reflect.DeepEqual(fresh, want)
			}
		}
		if !found {
			t.Errorf("mutating a copy changed %s", m.ID)
		}
	}
}

func TestParseSectionErrors(t *testing.T) {
	for _, tc := range []struct {
		key   string
		value any
		want  string
	}{
		{"id", "Issues", "expected a v1 JSON manifest up to 16 KiB with a lowercase ID and display name"},
		{"auth", "digest", "auth must be basic or bearer"},
		{"host", "not a host", "host must be a DNS name, optionally with a {site} prefix"},
		{"identifier", "uuid", "identifier must be number or alphanumeric"},
		{"get", "/tickets", "GET path must include {id}"},
		{"card", CardSelectors{}, "cards need a title selector"},
		{"card", CardSelectors{Title: "name"}, "lookup and create actions need a card link selector"},
		{"card", CardSelectors{Title: "name[0]", Link: "url"}, "invalid card selector"},
		{"create", Create{Label: "Create", Path: "/create", Body: map[string]string{"name": "{title}"}}, "create needs a label, static path, {title} and {key}"},
	} {
		var doc map[string]any
		if err := json.Unmarshal(StarterManifest(), &doc); err != nil {
			t.Fatal(err)
		}
		doc[tc.key] = tc.value
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(raw); err == nil || err.Error() != tc.want {
			t.Errorf("%s: got %v, want %q", tc.key, err, tc.want)
		}
	}
}

func TestManifestBounds(t *testing.T) {
	for _, path := range []string{"/a/../{id}", "//host.com/{id}", "/a/{id}?x", "/{id}/{id}", "/{id}/%2f"} {
		if validPath(path, true, false) {
			t.Errorf("accepted GET path %q", path)
		}
	}
	raw := StarterManifest()
	limit := append(raw, bytes.Repeat([]byte(" "), 16384-len(raw))...)
	if _, err := Parse(limit); err != nil {
		t.Fatal(err)
	}
	for reason, data := range map[string][]byte{
		"missing fields": []byte("{}"),
		"version":        bytes.Replace(raw, []byte(`"version": 1`), []byte(`"version": 2`), 1),
		"size":           append(limit, ' '),
		"extra document": append(StarterManifest(), "{}"...),
		"unknown field":  bytes.Replace(raw, []byte("{"), []byte(`{"script":"run()",`), 1),
	} {
		if _, err := Parse(data); err == nil {
			t.Errorf("accepted invalid manifest: %s", reason)
		}
	}
	m, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	m.APIHost = "api.example.com"
	if _, _, err := Resolve(m, ""); err == nil {
		t.Error("accepted split destinations for custom plugin")
	}
	m.APIHost, m.Host = "{site}.example.com", "{site}.example.com"
	if _, _, err := Resolve(m, "team"); err == nil {
		t.Error("accepted custom site template")
	}
}

func TestAuthIdentifier(t *testing.T) {
	if !AuthBasic.Valid() || !AuthBearer.Valid() || Auth("digest").Valid() {
		t.Error("unexpected auth validity")
	}
	if !IdentifierNumber.Valid() || !IdentifierAlphanumeric.Valid() || Identifier("uuid").Valid() {
		t.Error("unexpected identifier validity")
	}
}

func TestPluginMatch(t *testing.T) {
	wiki, _, err := Resolve(Manifest{ID: "confluence"}, "team")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Resolve(Manifest{ID: "confluence"}, "team.example.com"); err == nil {
		t.Error("accepted invalid site")
	}
	for _, p := range []string{"/wiki/spaces/ABC/pages/123", "/wiki/spaces/~example/pages/123/a+b?share=1", "/wiki/pages/viewpage.action?a=1&pageId=123"} {
		if wiki.Match("https://team.atlassian.net"+p) != "123" {
			t.Errorf("no match for %s", p)
		}
	}
	for _, url := range []string{"http://team.atlassian.net", "https://team.atlassian.net.example.com", "https://@team.atlassian.net", "https://other.atlassian.net", "https://team.atlassian.net:8443"} {
		if wiki.Match(url+"/wiki/spaces/A/pages/123") != "" {
			t.Errorf("accepted %s", url)
		}
	}
	if wiki.Match("https://team.atlassian.net/wiki/viewpage.action?pageId=123&pageId=456") != "" {
		t.Error("accepted duplicate query ID")
	}
	inc, _, err := Resolve(Manifest{ID: "incident-io"}, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"123", "INC-123", "01FCNDV6P870EA6S7TK1DSYDG0"} {
		id, scope := inc.MatchScope("https://app.incident.io/team/incidents/" + raw)
		if scope != "/team" || id != strings.TrimPrefix(raw, "INC-") || !inc.ValidID(id) {
			t.Errorf("unexpected ID/scope %q %q", id, scope)
		}
	}
	for _, id := range []string{"", "../create", "%2e%2e", "1/abc", "INC-me", strings.Repeat("a", 65)} {
		if inc.ValidID(id) || inc.Match("https://app.incident.io/incidents/"+id) != "" {
			t.Errorf("accepted ID %q", id)
		}
	}
	if inc.Lookup("inc-123") != "123" || inc.ValidID("INC-123") || inc.Lookup("123") != "" {
		t.Error("incorrect lookup normalization")
	}
}
