package set

// Reader reads a set file. DefaultReader returns the real reader backed
// by set.Read; tests supply a generated mock.
type Reader interface {
	Read(file string, source []byte) (Set, error)
}

// defaultReader implements Reader by delegating to Read.
type defaultReader struct{}

var _ Reader = defaultReader{}

// DefaultReader returns the Reader backed by set.Read.
func DefaultReader() Reader {
	return defaultReader{}
}

// Read delegates to set.Read.
func (defaultReader) Read(file string, source []byte) (Set, error) {
	return Read(file, source)
}
