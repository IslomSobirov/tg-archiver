package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// WriteArchive serializes the archive to a JSON file at <outputDir>/output.json.
func WriteArchive(archive *Archive, outputDir string) error {
	path := filepath.Join(outputDir, "output.json")
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer func() { _ = f.Close() }()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(archive); err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	return nil
}
