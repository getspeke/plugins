// Package plugins implements Speke's versioned, data-only HTTPS card contract.
package plugins

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// Auth names the authentication scheme expected by the provider.
type Auth string

// Identifier selects the accepted record ID format.
type Identifier string

const (
	AuthBasic  Auth = "basic"
	AuthBearer Auth = "bearer"

	IdentifierNumber       Identifier = "number"
	IdentifierAlphanumeric Identifier = "alphanumeric"
)

func (a Auth) Valid() bool {
	switch a {
	case AuthBasic, AuthBearer:
		return true
	default:
		return false
	}
}

func (id Identifier) Valid() bool {
	switch id {
	case IdentifierNumber, IdentifierAlphanumeric:
		return true
	default:
		return false
	}
}

// Manifest describes a v1 plugin. Use Parse to validate custom definitions.
type Manifest struct {
	Version    int               `json:"version"`
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Host       string            `json:"host"`
	APIHost    string            `json:"apiHost"`
	Auth       Auth              `json:"auth"`
	Links      []Link            `json:"links"`
	Identifier Identifier        `json:"identifier"`
	Prefix     string            `json:"prefix,omitempty"`
	Get        string            `json:"get"`
	Require    map[string]string `json:"require,omitempty"`
	Card       CardSelectors     `json:"card"`
	Create     *Create           `json:"create,omitempty"`
}

// Link captures one identifier from a path or query parameter.
type Link struct {
	Path  string `json:"path"`
	Query string `json:"query,omitempty"`
}

// CardSelectors are JSON paths in the provider response. Card is the rendered output.
type CardSelectors struct {
	Title     string `json:"title"`
	Reference string `json:"reference,omitempty"`
	Status    string `json:"status,omitempty"`
	Severity  string `json:"severity,omitempty"`
	Link      string `json:"link,omitempty"`
}

// Card contains only the selected, displayable fields of a response.
type Card struct {
	Title     string `json:"title"`
	Reference string `json:"reference,omitempty"`
	Status    string `json:"status,omitempty"`
	Severity  string `json:"severity,omitempty"`
	Link      string `json:"link,omitempty"`
}

// Create describes an optional, explicitly confirmed write.
type Create struct {
	Label string            `json:"label"`
	Path  string            `json:"path"`
	Body  map[string]string `json:"body"`
}

var (
	slug         = regexp.MustCompile("^[a-z][a-z0-9-]{1,39}$")
	label        = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9 ._-]{0,47}$")
	site         = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
	field        = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,47}$")
	segment      = regexp.MustCompile("^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,79}$")
	prefix       = regexp.MustCompile("^[A-Z]{1,12}-$")
	number       = regexp.MustCompile("^[0-9]{1,32}$")
	alphanumeric = regexp.MustCompile("^[a-zA-Z0-9]{1,64}$")
)

func validHost(host string) bool {
	labels := strings.Split(host, ".")
	if len(host) > 253 || len(labels) < 2 || number.MatchString(labels[len(labels)-1]) {
		return false
	}
	for _, s := range labels {
		if !site.MatchString(s) {
			return false
		}
	}
	return true
}

func validPath(path string, capture, wild bool) bool {
	if !strings.HasPrefix(path, "/") || len(path) > 256 {
		return false
	}
	parts := strings.Split(path[1:], "/")
	for i, p := range parts {
		switch {
		case p == "{id}" && capture:
			capture = false
		case wild && (p == "*" || p == "**" && i == len(parts)-1):
		case !segment.MatchString(p):
			return false
		}
	}
	return !capture
}

func validSelector(s string) bool {
	if len(s) > 128 {
		return false
	}
	for _, k := range strings.Split(s, ".") {
		if !field.MatchString(k) {
			return false
		}
	}
	return true
}

// Parse validates one v1 document. Call Resolve before matching URLs or projecting cards.
func Parse(data []byte) (Manifest, error) {
	var m Manifest
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if len(data) > 16384 || decoder.Decode(&m) != nil || decoder.Decode(new(any)) != io.EOF {
		return Manifest{}, errors.New("expected a v1 JSON manifest up to 16 KiB with a lowercase ID and display name")
	}
	if err := validateHeader(m); err != nil {
		return Manifest{}, err
	}
	if err := validateHosts(m); err != nil {
		return Manifest{}, err
	}
	if err := validateLinks(m); err != nil {
		return Manifest{}, err
	}
	if err := validateCard(m); err != nil {
		return Manifest{}, err
	}
	if err := validateCreate(m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func validateHeader(m Manifest) error {
	if m.Version != 1 || !slug.MatchString(m.ID) || !label.MatchString(m.Name) {
		return errors.New("expected a v1 JSON manifest up to 16 KiB with a lowercase ID and display name")
	}
	return nil
}

func validateHosts(m Manifest) error {
	if !validHost(strings.Replace(m.Host, "{site}.", "sample.", 1)) {
		return errors.New("host must be a DNS name, optionally with a {site} prefix")
	}
	if !validHost(strings.Replace(m.APIHost, "{site}.", "sample.", 1)) {
		return errors.New("apiHost must be a DNS name, optionally with a {site} prefix")
	}
	if !m.Auth.Valid() {
		return errors.New("auth must be basic or bearer")
	}
	return nil
}

func validateLinks(m Manifest) error {
	if len(m.Links) < 1 || len(m.Links) > 6 {
		return errors.New("add between 1 and 6 link patterns")
	}
	if !m.Identifier.Valid() {
		return errors.New("identifier must be number or alphanumeric")
	}
	if m.Prefix != "" && !prefix.MatchString(m.Prefix) {
		return errors.New("prefix must be 1–12 uppercase letters followed by a hyphen")
	}
	if !validPath(m.Get, true, false) {
		return errors.New("GET path must include {id}")
	}
	for _, l := range m.Links {
		if !validPath(l.Path, l.Query == "", true) || (l.Query != "" && !field.MatchString(l.Query)) {
			return errors.New("each link needs a path with {id} or a query key")
		}
	}
	return nil
}

func validateCard(m Manifest) error {
	if m.Card.Title == "" {
		return errors.New("cards need a title selector")
	}
	if (m.Create != nil || m.Prefix != "") && m.Card.Link == "" {
		return errors.New("lookup and create actions need a card link selector")
	}
	for _, s := range []string{m.Card.Title, m.Card.Reference, m.Card.Status, m.Card.Severity, m.Card.Link} {
		if s != "" && !validSelector(s) {
			return errors.New("invalid card selector")
		}
	}
	for k, v := range m.Require {
		if !validSelector(k) || !label.MatchString(v) {
			return errors.New("invalid required field")
		}
	}
	return nil
}

func validateCreate(m Manifest) error {
	c := m.Create
	if c == nil {
		return nil
	}
	var title, key bool
	for k, v := range c.Body {
		if !field.MatchString(k) || (v != "{title}" && v != "{key}" && !label.MatchString(v)) {
			return errors.New("invalid create body")
		}
		title = title || v == "{title}"
		key = key || v == "{key}"
	}
	if !title || !key || !label.MatchString(c.Label) || !validPath(c.Path, false, false) {
		return errors.New("create needs a label, static path, {title} and {key}")
	}
	return nil
}

// Resolve uses the shipped definition for catalog IDs. Custom plugins have a
// single literal host, so a pasted manifest can't silently split destinations.
func Resolve(m Manifest, tenant string) (Manifest, bool, error) {
	for _, builtIn := range catalogManifests {
		if m.ID == builtIn.ID {
			if strings.Contains(builtIn.Host, "{site}") || strings.Contains(builtIn.APIHost, "{site}") {
				if !site.MatchString(tenant) {
					return Manifest{}, true, errors.New("enter a valid site name using lowercase letters, digits and hyphens")
				}
				builtIn.Host = strings.Replace(builtIn.Host, "{site}", tenant, 1)
				builtIn.APIHost = strings.Replace(builtIn.APIHost, "{site}", tenant, 1)
			}
			return builtIn.clone(), true, nil
		}
	}
	if m.Host != m.APIHost || !validHost(m.Host) {
		return Manifest{}, false, errors.New("custom plugins must use one fixed host")
	}
	return m, false, nil
}

func (m Manifest) identifier(raw string) string {
	if m.Prefix != "" && strings.HasPrefix(strings.ToUpper(raw), m.Prefix) {
		raw = raw[len(m.Prefix):]
		if !number.MatchString(raw) {
			return ""
		}
	}
	if number.MatchString(raw) || m.Identifier == IdentifierAlphanumeric && alphanumeric.MatchString(raw) {
		return raw
	}
	return ""
}

// ValidID reports whether id is a nonempty, already normalized identifier.
func (m Manifest) ValidID(id string) bool {
	return id != "" && m.identifier(id) == id
}

// Lookup normalizes a prefixed reference or returns an empty string on mismatch.
func (m Manifest) Lookup(input string) string {
	if m.Prefix == "" || !strings.HasPrefix(strings.ToUpper(input), m.Prefix) {
		return ""
	}
	return m.identifier(input)
}

// Match returns the normalized ID for a matching HTTPS URL, or an empty string.
func (m Manifest) Match(raw string) string {
	id, _ := m.MatchScope(raw)
	return id
}

// MatchScope also returns the single-segment wildcards as a path. Check a
// nonempty scope against the returned permalink before displaying a linked card.
func (m Manifest) MatchScope(raw string) (id, scope string) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Scheme != "https" || u.User != nil || !strings.EqualFold(u.Host, m.Host) || strings.ContainsAny(raw, "\\\r\n\t") {
		return "", ""
	}
	for _, l := range m.Links {
		rawID, group := l.extract(u)
		if id := m.identifier(rawID); id != "" {
			return id, group
		}
	}
	return "", ""
}

func (l Link) extract(u *url.URL) (id, scope string) {
	parts := strings.Split(strings.TrimSuffix(u.EscapedPath(), "/"), "/")
	path := strings.Split(l.Path, "/")
	for i, p := range path {
		if p == "**" {
			break
		}
		if i >= len(parts) {
			return "", ""
		}
		switch p {
		case "{id}":
			id = parts[i]
		case "*":
			scope += "/" + parts[i]
			if parts[i] == "" {
				return "", ""
			}
		default:
			if p != parts[i] {
				return "", ""
			}
		}
	}
	if len(parts) != len(path) && path[len(path)-1] != "**" {
		return "", ""
	}
	if l.Query != "" {
		values, err := url.ParseQuery(u.RawQuery)
		if err != nil || len(values[l.Query]) != 1 {
			return "", ""
		}
		return values.Get(l.Query), scope
	}
	return id, scope
}
