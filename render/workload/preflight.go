package workload

// The preflight: the work behind `slayer workload-preflight`. It reads
// an identity file, looks its stored profile up in a cache opened for
// reading only, compares the profile's peak with the host numbers the
// caller gave, and writes the estimate as one JSON line.
//
// Evidence it cannot find stays unknown, with a reason and no numbers.
// It admits no work and changes no render setting.

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"
)

// preflightLockWait is how long the read-only store waits for a lock
// another process holds on the profile file.
const preflightLockWait = 2 * time.Second

// Host is what the caller says of the machine and the work to come.
// Nothing here is measured by this package.
type Host struct {
	// CapacityBytes is the host's memory.
	CapacityBytes uint64
	// CurrentUseBytes is the host's use now, including running work.
	CurrentUseBytes uint64
	// Processes is how many more independent copies are considered.
	Processes uint64
	// FramesPerProcess is reported and never multiplied.
	FramesPerProcess uint64
	// HeadroomBytes is an extra margin the caller asks for.
	HeadroomBytes uint64
}

// unknownReport is the estimate written when no profile can be had: a
// status and the reasons, and no numbers.
type unknownReport struct {
	Status  EstimateStatus `json:"status"`
	Unknown []string       `json:"unknown"`
}

// Preflight writes to out the estimate for the identity in the file at
// identityPath, compared with host, as one JSON line.
//
// The profile is looked up in the cache folder cacheHome, opened for
// reading: a missing folder or file is never made. A file that holds no
// complete identity, a cache that cannot be opened or read, and a
// profile that is not there each give an unknown estimate and a nil
// error; only a write to out can fail.
func Preflight(cacheHome, identityPath string, host Host,
	out io.Writer) error {
	identity, err := readIdentity(identityPath)
	if err != nil {
		return writeUnknown(out,
			"cannot read complete workload identity: "+err.Error())
	}
	profile, err := storedProfile(cacheHome, *identity)
	if err != nil {
		return writeUnknown(out, err.Error())
	}
	inputs := EstimateInputs{
		Identity:            *identity,
		HostCapacityBytes:   &host.CapacityBytes,
		CurrentUseBytes:     &host.CurrentUseBytes,
		AdditionalProcesses: host.Processes,
		FramesPerProcess:    host.FramesPerProcess,
		HeadroomBytes:       &host.HeadroomBytes,
	}
	return json.NewEncoder(out).Encode(Estimate(*profile, inputs))
}

// storedProfile is the profile kept for the identity, or an empty one
// that holds the identity where none is kept. It is nil, with the
// reason, where the cache cannot be opened or read.
func storedProfile(cacheHome string, identity Identity) (*Profile, error) {
	store, err := OpenReadOnly(cacheHome, preflightLockWait)
	if err != nil {
		return nil, errors.New("cannot open workload profile cache " +
			"read-only: " + err.Error())
	}
	profile, found, err := store.Lookup(identity)
	if err != nil {
		return nil, errors.New("workload profile lookup failed: " +
			err.Error())
	}
	if !found {
		profile = Profile{Identity: identity}
	}
	return &profile, nil
}

// readIdentity is the one JSON identity object in the file at path,
// with every field known and its key complete. It is nil, with the
// reason, where the file is missing, empty, holds an unknown field or
// a second value, or the key is not complete.
func readIdentity(path string) (*Identity, error) {
	if path == "" {
		return nil, errors.New("--identity-file is required")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var identity Identity
	if err := decoder.Decode(&identity); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("identity file has multiple JSON values")
		}
		return nil, err
	}
	if _, err := identity.Key(); err != nil {
		return nil, err
	}
	return &identity, nil
}

// writeUnknown writes an unknown estimate that gives reason and no
// numbers.
func writeUnknown(out io.Writer, reason string) error {
	return json.NewEncoder(out).Encode(unknownReport{
		Status: EstimateUnknown, Unknown: []string{reason}})
}
