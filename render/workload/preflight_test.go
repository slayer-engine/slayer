package workload

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// preflightHost is the host numbers the preflight tests give: 1000
// bytes of memory, 500 in use, two more processes of eight frames, 50
// of headroom.
func preflightHost() Host {
	return Host{CapacityBytes: 1000, CurrentUseBytes: 500, Processes: 2,
		FramesPerProcess: 8, HeadroomBytes: 50}
}

// preflightFixture is a cache folder and a file holding the tests'
// identity.
func preflightFixture(t *testing.T) (string, string) {
	t.Helper()
	cache, path := t.TempDir(), filepath.Join(t.TempDir(), "identity.json")
	raw, err := json.Marshal(identityForTest())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return cache, path
}

// preflighted is the estimate Preflight writes, or the test's failure.
func preflighted(t *testing.T, cache, path string) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := Preflight(cache, path, preflightHost(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// unknownOf is the estimate read as the unknown form: its status and
// its reasons.
func unknownOf(t *testing.T, raw []byte) unknownReport {
	t.Helper()
	var got unknownReport
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// hasReason is whether any reason holds the fragment.
func hasReason(reasons []string, fragment string) bool {
	for _, reason := range reasons {
		if strings.Contains(reason, fragment) {
			return true
		}
	}
	return false
}

// TestPreflightLoadsExactStoredProfileWithExplicitHostInputs checks
// that a stored peak is compared with the host numbers as given.
func TestPreflightLoadsExactStoredProfileWithExplicitHostInputs(t *testing.T) {
	cache, path := preflightFixture(t)
	store, err := Open(cache, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	physical, peak := uint64(100), uint64(120)
	sample := Observation{Run: "preflight-run", Sample: "cold", Frame: 0,
		At: time.Unix(1_700_000_000, 0), Cache: "cold", Wall: time.Second,
		Physical: &physical, PhysicalPeak: &peak}
	observed := []Observation{sample}
	if err := store.Record(identityForTest(), observed); err != nil {
		t.Fatal(err)
	}
	var got EstimateReport
	if err := json.Unmarshal(preflighted(t, cache, path), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != EstimateWithinCapacity || got.RequiredBytes == nil ||
		*got.RequiredBytes != 790 || got.PerProcessBytes == nil ||
		*got.PerProcessBytes != peak || got.Identity != identityForTest() ||
		got.AdditionalProcesses != 2 || got.FramesPerProcess != 8 {
		t.Fatalf("report = %+v", got)
	}
}

// TestPreflightMissAndInvalidIdentityStayUnknown checks that a profile
// not stored, and an identity file that is not JSON, give no number.
// anti-test of TestPreflightLoadsExactStoredProfileWithExplicitHostInputs
func TestPreflightMissAndInvalidIdentityStayUnknown(t *testing.T) {
	cache, path := preflightFixture(t)
	var missing EstimateReport
	said := preflighted(t, cache, path)
	if err := json.Unmarshal(said, &missing); err != nil {
		t.Fatal(err)
	}
	if missing.Status != EstimateUnknown || missing.RequiredBytes != nil ||
		!hasReason(missing.Unknown, "no observations") {
		t.Fatalf("cache miss produced a number: %+v", missing)
	}
	if err := os.WriteFile(path, []byte("not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	invalid := unknownOf(t, preflighted(t, cache, path))
	if invalid.Status != EstimateUnknown || !hasReason(invalid.Unknown,
		"cannot read complete workload identity") {
		t.Fatalf("invalid identity metadata was hidden: %+v", invalid)
	}
}

// TestPreflightRefusesAnIdentityNotWhole checks that a file with no
// path, an unknown field, a second value or a short key is unknown.
// anti-test of TestPreflightLoadsExactStoredProfileWithExplicitHostInputs
func TestPreflightRefusesAnIdentityNotWhole(t *testing.T) {
	cache, path := preflightFixture(t)
	whole, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"unknown field": strings.Replace(string(whole), "{", `{"x":1,`, 1),
		"second value":  string(whole) + string(whole),
		"short key":     `{"source_sha256":"abc"}`,
		"empty":         "",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		got := unknownOf(t, preflighted(t, cache, path))
		if got.Status != EstimateUnknown || len(got.Unknown) == 0 {
			t.Errorf("%s: an identity not whole gave %+v", name, got)
		}
	}
	got := unknownOf(t, preflighted(t, cache, ""))
	if !hasReason(got.Unknown, "--identity-file is required") {
		t.Errorf("no identity file gave %+v", got)
	}
}

// TestPreflightCorruptProfileStaysUnknown checks that a cache file
// that is not a database is said, not hidden.
// anti-test of TestPreflightLoadsExactStoredProfileWithExplicitHostInputs
func TestPreflightCorruptProfileStaysUnknown(t *testing.T) {
	cache, path := preflightFixture(t)
	bad := filepath.Join(cache, "workload-profiles.bolt")
	notBolt := []byte("not a bolt database")
	if err := os.WriteFile(bad, notBolt, 0o600); err != nil {
		t.Fatal(err)
	}
	got := unknownOf(t, preflighted(t, cache, path))
	if got.Status != EstimateUnknown || len(got.Unknown) == 0 {
		t.Fatalf("corrupt profile metadata was hidden: %+v", got)
	}
}

// TestPreflightMissCreatesNoCache checks that asking about a cache
// folder that is not there does not make it.
// anti-test of TestPreflightLoadsExactStoredProfileWithExplicitHostInputs
func TestPreflightMissCreatesNoCache(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "not-created")
	_, path := preflightFixture(t)
	got := unknownOf(t, preflighted(t, cache, path))
	if got.Status != EstimateUnknown {
		t.Fatalf("a missing cache gave %+v", got)
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatalf("read-only preflight miss created the cache; stat: %v", err)
	}
}
