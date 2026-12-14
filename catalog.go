package plugins

import (
	"embed"
	"maps"
	"slices"
)

//go:embed catalog/*.json
var catalog embed.FS

var catalogManifests = mustLoadCatalog()

func mustLoadCatalog() []Manifest {
	files, err := catalog.ReadDir("catalog")
	if err != nil {
		panic(err)
	}
	out := make([]Manifest, 0, len(files))
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		data, err := catalog.ReadFile("catalog/" + file.Name())
		if err != nil {
			panic(err)
		}
		m, err := Parse(data)
		if err != nil {
			panic(err)
		}
		if file.Name() != m.ID+".json" {
			panic("catalog filename must match the manifest ID: " + file.Name())
		}
		out = append(out, m)
	}
	return out
}

// Catalog returns independent copies of the shipped manifests, ordered by filename.
func Catalog() []Manifest {
	out := make([]Manifest, len(catalogManifests))
	for i, m := range catalogManifests {
		out[i] = m.clone()
	}
	return out
}

func (m Manifest) clone() Manifest {
	m.Links = slices.Clone(m.Links)
	m.Require = maps.Clone(m.Require)
	if m.Create != nil {
		c := *m.Create
		c.Body = maps.Clone(c.Body)
		m.Create = &c
	}
	return m
}
