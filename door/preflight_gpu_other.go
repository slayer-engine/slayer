//go:build !darwin

package door

type localGPU struct{}

// DeviceName reports that the local Metal device probe is unavailable on this platform.
func (localGPU) DeviceName() (string, bool) { return "", false }
