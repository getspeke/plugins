// Command speke-plugin validates v1 manifests and exercises them offline.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/getspeke/plugins"
)

type fixture struct {
	URL, Site, Lookup, Path string
	Response                json.RawMessage
	Expect                  plugins.Card
}

func (f fixture) check(m plugins.Manifest) error {
	id, scope := m.MatchScope(f.URL)
	if !m.ValidID(id) || (f.Lookup != "" && m.Lookup(f.Lookup) != id) {
		return errors.New("URL or reference did not match")
	}
	if strings.Replace(m.Get, "{id}", id, 1) != f.Path {
		return errors.New("unexpected GET path")
	}
	var doc map[string]any
	if len(f.Response) > 512<<10 || json.Unmarshal(f.Response, &doc) != nil {
		return errors.New("expected a JSON response object up to 512 KiB")
	}
	card, err := plugins.Project(doc, m, nil)
	if err != nil {
		return err
	}
	if scope != "" && m.Card.Link != "" {
		if _, actual := m.MatchScope(card.Link); actual != scope {
			return errors.New("permalink scope did not match")
		}
	}
	if card != f.Expect {
		return errors.New("unexpected card")
	}
	return nil
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "init" {
		return plugins.InitStarter(args[1])
	}
	if (len(args) != 2 || args[0] != "validate") && (len(args) != 3 || args[0] != "test") {
		return errors.New("usage: speke-plugin init NEW_DIR | validate MANIFEST | test MANIFEST FIXTURE | tab ...")
	}
	data, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	m, err := plugins.Parse(data)
	if err != nil {
		return err
	}
	var f fixture
	if args[0] == "test" {
		data, err = os.ReadFile(args[2])
		if err != nil {
			return err
		}
		if json.Unmarshal(data, &f) != nil {
			return errors.New("invalid fixture")
		}
	} else {
		f.Site = "sample"
	}
	resolved, official, err := plugins.Resolve(m, f.Site)
	if err != nil {
		return err
	}
	if official {
		for _, shipped := range plugins.Catalog() {
			if m.ID == shipped.ID && !reflect.DeepEqual(m, shipped) {
				return errors.New("reserved catalog ID")
			}
		}
	}
	if args[0] == "validate" {
		return nil
	}
	return f.check(resolved)
}

func main() {
	args := os.Args[1:]
	var err error
	if len(args) > 0 && args[0] == "tab" {
		err = tabCommand(args[1:], os.Stdout)
		if err == nil && len(args) > 1 && args[1] == "schema" {
			return
		}
	} else {
		err = run(args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("OK")
}
