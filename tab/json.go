package tab

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"unicode/utf8"
)

var memberPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// encoding/json accepts duplicate members, nulls and case-insensitive
// struct tags. Check the token stream before decoding any typed fields.
// All v1 member names (including dynamic keys) are lowercase.
func decode(data []byte, limit int, dst any) error {
	if len(data) > limit {
		return fmt.Errorf("JSON exceeds %d bytes", limit)
	}
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if err := checkValue(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("expected one JSON document")
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return errors.New("unexpected field or JSON type")
	}
	return nil
}

func checkValue(d *json.Decoder, depth int) error {
	if depth > 10 {
		return errors.New("JSON nested too deeply")
	}
	token, err := d.Token()
	if err != nil {
		return errors.New("invalid JSON or number")
	}
	switch token {
	case nil, "":
		return errors.New("null and empty strings are not supported")
	case json.Delim('{'), json.Delim('['):
		keys := map[string]bool{}
		for d.More() {
			if token == json.Delim('{') {
				k, err := d.Token()
				key, ok := k.(string)
				if err != nil || !ok || keys[key] || !memberPattern.MatchString(key) {
					return errors.New("expected unique lowercase JSON keys")
				}
				keys[key] = true
			}
			if err := checkValue(d, depth+1); err != nil {
				return err
			}
		}
		if _, err := d.Token(); err != nil {
			return errors.New("invalid JSON")
		}
	}
	return nil
}
