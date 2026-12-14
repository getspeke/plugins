package plugins

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrUnavailable = errors.New("service unavailable or response invalid")
	ErrDenied      = errors.New("check service permissions and reference")
)

// Preserve joiners for emoji and scripts that use them. Reject other format
// controls consistently before creation and when displaying service responses.
func safeText(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) || (unicode.Is(unicode.Cf, r) && r != '\u200c' && r != '\u200d')
	}) == -1
}

// ValidTitle checks a proposed create title before submission.
func ValidTitle(title string) bool {
	return strings.TrimSpace(title) != "" && utf8.RuneCountInString(title) <= 120 && safeText(title)
}

// Project selects a card from a decoded JSON response using a resolved manifest.
// Fields containing any nonempty blocked value are treated as missing.
// For scoped previews the caller must also compare scopes with MatchScope.
func Project(doc map[string]any, m Manifest, secrets []string) (Card, error) {
	get := func(selector string) string {
		if selector == "" {
			return ""
		}
		var node any = doc
		for _, part := range strings.Split(selector, ".") {
			obj, _ := node.(map[string]any)
			node = obj[part]
		}
		value, _ := node.(string)
		for _, secret := range secrets {
			if secret != "" && strings.Contains(value, secret) {
				return ""
			}
		}
		return value
	}
	for k, v := range m.Require {
		if get(k) != v {
			return Card{}, ErrDenied
		}
	}
	text := func(selector string) string {
		v := strings.TrimSpace(get(selector))
		if len(v) > 1024 || !safeText(v) {
			return ""
		}
		return v
	}
	card := Card{Title: text(m.Card.Title), Status: text(m.Card.Status), Severity: text(m.Card.Severity), Reference: text(m.Card.Reference)}
	if card.Title == "" {
		return Card{}, ErrUnavailable
	}
	if m.Card.Link != "" {
		card.Link = get(m.Card.Link)
		if m.Match(card.Link) == "" {
			return Card{}, ErrUnavailable
		}
	}
	return card, nil
}
