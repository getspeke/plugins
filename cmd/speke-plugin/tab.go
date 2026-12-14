package main

import (
	"errors"
	"io"
	"os"

	"github.com/getspeke/plugins/tab"
)

func tabCommand(args []string, out io.Writer) error {
	if len(args) == 2 && args[0] == "init" {
		return tab.InitStarter(args[1])
	}
	if len(args) == 1 && args[0] == "schema" {
		_, err := out.Write(tab.Schema())
		return err
	}
	if len(args) == 2 && args[0] == "schema" && args[1] == "response" {
		_, err := out.Write(tab.ResponseSchema())
		return err
	}
	if (len(args) != 2 || args[0] != "validate") && (len(args) != 3 || args[0] != "test") {
		return errors.New("usage: speke-plugin tab init NEW_DIR | validate MANIFEST | test MANIFEST FIXTURE | schema [response]")
	}
	data, err := readFile(args[1], tab.MaxManifestBytes)
	if err != nil {
		return err
	}
	m, err := tab.Parse(data)
	if err != nil {
		return err
	}
	if args[0] == "validate" {
		return nil
	}
	data, err = readFile(args[2], tab.MaxFixtureBytes)
	if err != nil {
		return err
	}
	return m.TestFixture(data)
}

func readFile(name string, max int64) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, max+1))
}
