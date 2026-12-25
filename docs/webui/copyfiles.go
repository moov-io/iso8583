//go:build ignore

// copyfiles refreshes the files that the web UI embeds from their originals:
// samples from test/testdata and specfiles from examples/specs. Run it with
// "go generate ./docs/webui" after one of the originals changes.
package main

import (
	"log"
	"os"
	"path/filepath"
)

func main() {
	copies := map[string]string{
		"samples":   filepath.Join("..", "..", "test", "testdata"),
		"specfiles": filepath.Join("..", "..", "examples", "specs"),
	}
	for dir, origin := range copies {
		entries, err := os.ReadDir(dir)
		if err != nil {
			log.Fatal(err)
		}
		for _, e := range entries {
			b, err := os.ReadFile(filepath.Join(origin, e.Name()))
			if err != nil {
				log.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, e.Name()), b, 0o644); err != nil {
				log.Fatal(err)
			}
		}
	}
}
