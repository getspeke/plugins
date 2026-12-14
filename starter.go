package plugins

import (
	"embed"
	"io/fs"
	"os"
)

//go:embed starter/*.json
var starter embed.FS

// StarterManifest returns a fresh copy of the example issue tracker manifest.
func StarterManifest() []byte {
	data, err := starter.ReadFile("starter/plugin.json")
	if err != nil {
		panic(err)
	}
	return data
}

// InitStarter creates a new directory containing the example manifest and fixture.
func InitStarter(dir string) error {
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	files, err := fs.Sub(starter, "starter")
	if err != nil {
		return err
	}
	return os.CopyFS(dir, files)
}
