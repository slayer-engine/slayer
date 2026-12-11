package main

import (
	"fmt"
	"path/filepath"

	"github.com/slayer-engine/scrith/slayerconfig"
	"github.com/slayer-engine/slayer/door"
)

// resolveSettings checks the settings file, which stops the command when
// the file is refused, and says which of its settings the file gives and
// the environment does not. An explicit environment value, including an
// empty value, always wins over the file. Nothing is copied into the
// environment: every part reads a setting through slayerconfig.
func resolveSettings() (map[string]door.SettingSource, error) {
	if err := slayerconfig.Check(); err != nil {
		return nil, err
	}
	sources := make(map[string]door.SettingSource)
	for _, variable := range (slayerconfig.Settings{}).Variables() {
		_, source, err := slayerconfig.Find(variable.Name)
		if err != nil {
			return nil, err
		}
		if source == slayerconfig.FromFile {
			sources[variable.Name] = door.SourceConfig
		}
	}
	return sources, nil
}

// validateConfiguredPaths preserves the path refusals for existing commands.
// The diagnostics report their own setting results in order.
func validateConfiguredPaths(sources map[string]door.SettingSource) error {
	for _, key := range []string{"SLAYER_SHELF", "SLAYER_CACHE", "SLAYER_RENDERS"} {
		if sources[key] == door.SourceConfig && !filepath.IsAbs(slayerconfig.Getenv(key)) {
			return fmt.Errorf("%s must be an absolute path", key)
		}
	}
	return nil
}
