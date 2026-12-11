package door

// FSProbe checks paths without leaving files behind.
type FSProbe interface {
	StatDir(path string) error
	CheckReadable(path string) error
	CheckWritable(path string) error
}

// GPUProbe reports the default rendering device.
type GPUProbe interface {
	DeviceName() (name string, ok bool)
}
