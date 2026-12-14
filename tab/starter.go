package tab

import (
	"embed"
	"encoding/json"
	"io/fs"
	"os"
)

const MaxFixtureBytes = MaxResponseBytes + 1024

//go:embed revenue/*.json *.schema.json
var assets embed.FS

func asset(name string) []byte {
	data, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}

// Schema returns the manifest JSON Schema.
func Schema() []byte { return asset("manifest.schema.json") }

// ResponseSchema returns the structural provider JSON Schema.
// Use DecodeResponse to check the bindings against the manifest.
func ResponseSchema() []byte { return asset("response.schema.json") }

// StarterManifest returns the Revenue tab definition.
func StarterManifest() []byte { return asset("revenue/plugin.json") }

// StarterFixture returns the synthetic Revenue tab fixture.
func StarterFixture() []byte { return asset("revenue/fixture.json") }

// InitStarter creates a fresh directory with the Revenue example files.
func InitStarter(dir string) error {
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	files, err := fs.Sub(assets, "revenue")
	if err != nil {
		return err
	}
	return os.CopyFS(dir, files)
}

// TestFixture checks a selected period and provider response offline.
func (m Manifest) TestFixture(data []byte) error {
	var f struct {
		Period   string          `json:"period"`
		Response json.RawMessage `json:"response"`
	}
	if err := decode(data, MaxFixtureBytes, &f); err != nil {
		return err
	}
	_, err := m.DecodeResponse(f.Response, f.Period)
	return err
}
