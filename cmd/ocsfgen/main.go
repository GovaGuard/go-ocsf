// Command ocsfgen generates Go models from a local ocsf-schema checkout.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/govaguard/go-ocsf/internal/schema"
)

func main() {
	source := flag.String("schema", "", "path to an ocsf-schema checkout (required)")
	output := flag.String("out", ".", "output directory; schema paths are preserved beneath it")
	flag.Parse()
	if *source == "" {
		fmt.Fprintln(os.Stderr, "ocsfgen: -schema is required")
		os.Exit(2)
	}
	files, err := schema.Generate(*source)
	if err == nil {
		for path, data := range files {
			target := filepath.Join(*output, filepath.FromSlash(path))
			if err = os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				break
			}
			if err = os.WriteFile(target, data, 0644); err != nil {
				break
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ocsfgen:", err)
		os.Exit(1)
	}
}
