package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"testing"
)

func TestTabCommand(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "revenue")
	file := filepath.Join(dir, "plugin.json")
	fixture := filepath.Join(dir, "fixture.json")
	for _, args := range [][]string{{"init", dir}, {"validate", file}, {"test", file, fixture}} {
		if err := tabCommand(args, io.Discard); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	for _, args := range [][]string{nil, {"init", dir}, {"validate", fixture}, {"test", file, file}, {"schema", "other"}} {
		if err := tabCommand(args, io.Discard); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	for _, args := range [][]string{{"schema"}, {"schema", "response"}} {
		var out bytes.Buffer
		if err := tabCommand(args, &out); err != nil || !json.Valid(out.Bytes()) {
			t.Fatalf("invalid schema: %v", err)
		}
	}
}
