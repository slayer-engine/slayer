package door

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

// SettingSource records where a setting was resolved.
type SettingSource string

const (
	SourceUnset   SettingSource = "unset"
	SourceDefault SettingSource = "default"
	SourceConfig  SettingSource = "config"
	SourceEnv     SettingSource = "env"
)

// ResolvedSetting is a value together with its provenance.
type ResolvedSetting struct {
	Name   string
	Value  string
	Source SettingSource
}

// CheckState describes the result of checking a setting.
type CheckState string

const (
	StateConfirmed CheckState = "confirmed"
	StateMissing   CheckState = "missing"
	StateWrong     CheckState = "wrong"
)

// CheckResult holds one setting's verdict and the remedy for a failure.
type CheckResult struct {
	ResolvedSetting
	State CheckState
	Fix   string
}

// PreflightSettings are the paths and attribution checked at the door.
type PreflightSettings struct {
	Shelf, Data, Cache, Renders, Sets ResolvedSetting
	Team                              ResolvedSetting
}

// PreflightReport records checks in display order.
type PreflightReport struct {
	Checks       []CheckResult
	Note         string
	GPUAvailable bool
	GPUName      string
	OK           bool
}

// RunPreflight checks all settings and reports the rendering device.
func RunPreflight(given PreflightSettings, files FSProbe, gpu GPUProbe) PreflightReport {
	checks := []CheckResult{
		checkSetting(given.Shelf, "an absolute folder Slayer may read",
			checkDirectory(files, files.CheckReadable)),
		checkSetting(given.Data, "an existing absolute data folder",
			checkDirectory(files, nil)),
	}
	checks = append(checks, RunDrawChecks(given, files).Checks...)
	checks = append(checks, checkSetting(given.Sets,
		"an absolute folder or a repository pinned with @tag", checkSets(files)))
	if given.Team.Source != "" && given.Team.Source != SourceUnset {
		checks = append(checks, checkSetting(given.Team,
			"a name without whitespace or path separators", validTeam))
	}
	report := checkedSettings(checks)
	report.GPUName, report.GPUAvailable = gpu.DeviceName()
	if checks[0].State == StateConfirmed && checks[1].State == StateConfirmed &&
		!insideData(given.Data.Value, given.Shelf.Value) {
		report.Note = "SLAYER_SHELF is outside SLAYER_DATA"
	}
	return report
}

// RunDrawChecks checks only the two directories the clay ball needs.
func RunDrawChecks(given PreflightSettings, files FSProbe) PreflightReport {
	writable := checkDirectory(files, files.CheckWritable)
	const fix = "an absolute folder Slayer may write"
	return checkedSettings([]CheckResult{
		checkSetting(given.Cache, fix, writable),
		checkSetting(given.Renders, fix, writable),
	})
}

// checkedSettings summarizes actionability from the individual setting checks.
func checkedSettings(checks []CheckResult) PreflightReport {
	report := PreflightReport{Checks: checks, OK: true}
	for _, check := range checks {
		report.OK = report.OK && check.State == StateConfirmed
	}
	return report
}

// checkSetting validates one resolved setting and retains its source and repair guidance.
func checkSetting(setting ResolvedSetting, fix string, validate func(string) bool) CheckResult {
	if setting.Source == "" {
		setting.Source = SourceUnset
	}
	result := CheckResult{ResolvedSetting: setting, State: StateConfirmed}
	switch {
	case setting.Value == "" && setting.Source == SourceUnset:
		result.State = StateMissing
	case setting.Value == "" || !validate(setting.Value):
		result.State = StateWrong
	}
	if result.State != StateConfirmed {
		result.Fix = "set " + setting.Name + " to " + fix
	}
	return result
}

// checkDirectory requires an absolute directory that passes any additional probe.
func checkDirectory(files FSProbe, extra func(string) error) func(string) bool {
	return func(path string) bool {
		return filepath.IsAbs(path) && files.StatDir(path) == nil &&
			(extra == nil || extra(path) == nil)
	}
}

// checkSets accepts an existing absolute library directory or a checked pinned repository reference.
func checkSets(files FSProbe) func(string) bool {
	return func(value string) bool {
		if filepath.IsAbs(value) {
			return files.StatDir(value) == nil
		}
		return validPinnedRepoRef(value)
	}
}

// validPinnedRepoRef checks the repository form and requires an explicit version reference.
func validPinnedRepoRef(value string) bool {
	repo, tag, pinned := strings.Cut(value, "@")
	if !pinned || tag == "" || strings.ContainsAny(value, "\\?#") ||
		strings.Contains(tag, "@") || strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	hostPath := strings.TrimPrefix(repo, "https://")
	parsed, err := url.Parse("https://" + hostPath)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(!strings.HasPrefix(repo, "https://") && !strings.Contains(parsed.Hostname(), ".")) {
		return false
	}
	owner, name, split := strings.Cut(strings.TrimPrefix(parsed.Path, "/"), "/")
	return split && repoPart(owner) && repoPart(name)
}

// repoPart rejects path separators, special segments and delimiters in a repository component.
func repoPart(value string) bool {
	return value != "" && value != "." && value != ".." &&
		!strings.ContainsAny(value, "/\\@?#") &&
		!strings.ContainsFunc(value, unicode.IsSpace)
}

// validTeam checks a single team directory name for use in path resolution.
func validTeam(value string) bool {
	return value != "." && value != ".." && !strings.ContainsAny(value, "/\\") &&
		!strings.ContainsFunc(value, unicode.IsSpace)
}

// insideData compares the data and shelf paths after resolving available symlinks.
func insideData(root, shelf string) bool {
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	if canonical, err := filepath.EvalSymlinks(shelf); err == nil {
		shelf = canonical
	}
	_, inside := relativeTo(root, shelf)
	return filepath.Clean(root) == filepath.Clean(shelf) || inside
}

// FormatPreflight writes the full report as plain terminal text.
func FormatPreflight(out io.Writer, report PreflightReport) error {
	if _, err := fmt.Fprintln(out, "Checking slayer config..."); err != nil {
		return err
	}
	if err := formatSettingChecks(out, report.Checks); err != nil {
		return err
	}
	if report.Note != "" {
		if _, err := fmt.Fprintln(out, "  note:", report.Note); err != nil {
			return err
		}
	}
	device := "[ ] unavailable (CPU fallback)"
	if report.GPUAvailable {
		device = fmt.Sprintf("[x] available (%s)", report.GPUName)
	}
	if _, err := fmt.Fprintf(out, "%-14s %s\n", "GPU", device); err != nil || !report.OK {
		return err
	}
	_, err := fmt.Fprintln(out, "\nYour slayer is set to slay! To test slayer, run `slayer test-slay`")
	return err
}

// formatSettingChecks writes each setting’s preflight verdict and any repair guidance.
func formatSettingChecks(out io.Writer, checks []CheckResult) error {
	for _, check := range checks {
		mark := "[ ]"
		if check.State == StateConfirmed {
			mark = "[x]"
		}
		if _, err := fmt.Fprintf(out, "%-14s %s %s (%s) [%s]\n",
			check.Name, mark, check.State, check.Value, check.Source); err != nil {
			return err
		}
		if check.Fix != "" {
			if _, err := fmt.Fprintln(out, "  fix:", check.Fix); err != nil {
				return err
			}
		}
	}
	return nil
}

// declarePreflight registers the preflight verb with its local file probes.
func declarePreflight(made verbDeclarations, env Env) {
	facts := verb.NewFacts(verb.WritesTo("temporary directory probes"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("pre-flight", verb.NoShort, "check Slayer settings and the GPU",
		"Check the resolved configuration and show how to fix invalid settings.",
		"Example_preflight", facts, func(call pzm.Call) error {
			if len(call.Args()) != 0 {
				return errors.New("pre-flight takes no arguments")
			}
			if call.DryRun() {
				_, err := fmt.Fprintln(call.Out(), "would check Slayer settings and probe the cache and render root")
				return err
			}
			report := RunPreflight(env.preflightSettings(), localProbe{}, localGPU{})
			if err := FormatPreflight(call.Out(), report); err != nil {
				return err
			}
			if !report.OK {
				return errors.New("settings need attention")
			}
			return nil
		})
}
