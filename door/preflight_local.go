package door

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

type localProbe struct{}

// StatDir requires the path to identify an existing directory.
func (localProbe) StatDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("not a directory")
	}
	return nil
}

// CheckReadable checks that the directory can be opened and read.
func (localProbe) CheckReadable(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	_, err = dir.Readdirnames(1)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return errors.Join(err, dir.Close())
}

// CheckWritable probes creation and removal of a temporary file in the directory.
func (localProbe) CheckWritable(path string) error {
	file, err := os.CreateTemp(path, ".slayer-pre-flight-")
	if err != nil {
		return err
	}
	return errors.Join(file.Close(), os.Remove(file.Name()))
}

// preflightSettings gathers the effective paths and selection sources used by preflight.
func (env Env) preflightSettings() PreflightSettings {
	given := PreflightSettings{
		Shelf:   env.resolved("SLAYER_SHELF"),
		Data:    env.resolved("SLAYER_DATA"),
		Cache:   env.resolved("SLAYER_CACHE"),
		Renders: env.resolved(rendersVariable),
		Sets:    env.resolved("SLAYER_SETS"),
		Team:    env.resolved(teamVariable),
	}
	if given.Renders.Source == SourceUnset {
		given.Renders.Value = defaultRenderRoot(env.directory, given.Cache.Value)
		given.Renders.Source = SourceDefault
	}
	return given
}

// resolved returns an effective environment value with its origin.
func (env Env) resolved(name string) ResolvedSetting {
	value, present := env.environment(name)
	source := SourceUnset
	if present {
		source = SourceEnv
		if env.settingSources[name] == SourceConfig {
			source = SourceConfig
		}
	}
	return ResolvedSetting{Name: name, Value: value, Source: source}
}

// defaultRenderRoot uses the shared render root when the configured cache identifies one.
func defaultRenderRoot(directory, cache string) string {
	if root, ok := sharedRenderRoot(cache); ok {
		return root
	}
	return filepath.Join(directory, outFolder)
}

// sharedRenderRoot recognizes the render root above a configured cache directory.
func sharedRenderRoot(cache string) (string, bool) {
	if filepath.IsAbs(cache) && filepath.Base(cache) == "cache" {
		parent := filepath.Dir(cache)
		if (localProbe{}).StatDir(filepath.Join(parent, stillsFolder)) == nil {
			return parent, true
		}
	}
	return "", false
}
