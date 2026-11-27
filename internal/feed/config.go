package feed

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"rsscli/internal/jsonfile"
)

type sourceConfig struct {
	Readme  string   `json:"_readme"`
	Sources []Source `json:"sources"`
}

func ConfigPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "rsscli", "sources.json"), nil
}

func LoadCatalog() ([]Source, error) {
	sources, err := LoadAllSources()
	if err != nil {
		return nil, err
	}
	enabled := make([]Source, 0, len(sources))
	for _, source := range sources {
		if !source.Disabled {
			enabled = append(enabled, source)
		}
	}
	if len(enabled) == 0 {
		return nil, fmt.Errorf("enable at least one source")
	}
	return enabled, nil
}

func LoadAllSources() ([]Source, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	return loadSourcesAt(path)
}

func loadSourcesAt(path string) ([]Source, error) {
	var config sourceConfig
	err := jsonfile.Read(path, &config)
	if os.IsNotExist(err) {
		sources := BuiltinCatalog()
		if err := writeSourceConfig(path, sources); err != nil {
			return nil, fmt.Errorf("create source configuration: %w", err)
		}
		return sources, nil
	}
	if err != nil {
		return nil, err
	}
	if config.Sources == nil {
		return nil, jsonfile.BackupCorrupt(path, fmt.Errorf("missing sources array"))
	}
	if err := validateSources(config.Sources); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", path, err)
	}
	return config.Sources, nil
}

func SaveSources(sources []Source) error {
	if err := validateSources(sources); err != nil {
		return err
	}
	enabled := 0
	for _, source := range sources {
		if !source.Disabled {
			enabled++
		}
	}
	if enabled == 0 {
		return fmt.Errorf("enable at least one source")
	}
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return writeSourceConfig(path, sources)
}

func writeSourceConfig(path string, sources []Source) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	config := sourceConfig{
		Readme:  "Press e in rsscli to manage sources in the app, or E to edit this JSON directly. IDs must be unique; URLs are tried in order.",
		Sources: sources,
	}
	return jsonfile.WriteIndented(path, config)
}

func validateSources(sources []Source) error {
	seen := map[string]bool{}
	for index, source := range sources {
		if strings.TrimSpace(source.ID) == "" || strings.TrimSpace(source.Name) == "" {
			return fmt.Errorf("source %d needs a non-empty id and name", index+1)
		}
		if seen[source.ID] {
			return fmt.Errorf("duplicate id %q", source.ID)
		}
		seen[source.ID] = true
		if len(source.URLs) == 0 {
			return fmt.Errorf("%s needs at least one URL", source.ID)
		}
		for _, rawURL := range source.URLs {
			parsed, err := url.Parse(rawURL)
			if err != nil || parsed.Host == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
				return fmt.Errorf("%s has invalid URL %q", source.ID, rawURL)
			}
		}
	}
	return nil
}
