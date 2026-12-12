package set_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/set/mocks"
	"go.uber.org/mock/gomock"
)

// TestDefaultReaderParsesMinimalSetYAML
//
//	tests: DefaultReader, Reader, defaultReader.Read
//	behaviour: DefaultReader returns a Reader backed by set.Read that parses valid in-memory set YAML.
//	added: 2026-12-11
func TestDefaultReaderParsesMinimalSetYAML(t *testing.T) {
	reader := set.DefaultReader()
	source := []byte("scene:\n  light: moon\n  seed: 7\n")
	got, err := reader.Read("minimal.yaml", source)
	if err != nil {
		t.Fatalf("DefaultReader.Read returned unexpected error: %v", err)
	}
	if got.Light() != "moon" || !got.HasSeed() || got.Seed() != 7 {
		t.Fatalf("parsed set = (light=%q, hasSeed=%v, seed=%d), want (moon, true, 7)",
			got.Light(), got.HasSeed(), got.Seed())
	}
}

// TestDefaultReaderRefusesInvalidSetYAML
//
//	tests: DefaultReader, Reader, defaultReader.Read
//	behaviour: DefaultReader refuses invalid in-memory set YAML with an error.
//	added: 2026-12-11
//	anti-test of: TestDefaultReaderParsesMinimalSetYAML
func TestDefaultReaderRefusesInvalidSetYAML(t *testing.T) {
	reader := set.DefaultReader()
	source := []byte("scene:\n  unknown-key: 1\n")
	if _, err := reader.Read("invalid.yaml", source); err == nil {
		t.Fatal("DefaultReader.Read accepted invalid set YAML, want error")
	}
}

// TestMockReaderReturnsStubbedSet
//
//	tests: Reader, mocks.NewMockReader, mocks.MockReader
//	behaviour: MockReader implements Reader and returns a stubbed Set without calling set.Read.
//	added: 2026-12-11
func TestMockReaderReturnsStubbedSet(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockReader := mocks.NewMockReader(ctrl)
	var reader set.Reader = mockReader

	input := []byte("not yaml at all")
	mockReader.EXPECT().Read("stub.yaml", input).Return(set.Set{}, nil)

	got, err := reader.Read("stub.yaml", input)
	if err != nil {
		t.Fatalf("MockReader.Read returned unexpected error: %v", err)
	}
	if got.Light() != "" || got.HasSeed() {
		t.Fatalf("stubbed set = (light=%q, hasSeed=%v), want zero Set", got.Light(), got.HasSeed())
	}
}

// TestMockReaderInjectsReadRefusalError
//
//	tests: Reader, mocks.NewMockReader, mocks.MockReader
//	behaviour: MockReader returns an injected refusal error to exercise caller error paths.
//	added: 2026-12-11
//	anti-test of: TestMockReaderReturnsStubbedSet
func TestMockReaderInjectsReadRefusalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockReader := mocks.NewMockReader(ctrl)
	var reader set.Reader = mockReader

	wantErr := errors.New("injected read refusal")
	input := []byte("scene:\n  light: moon\n")
	mockReader.EXPECT().Read("refused.yaml", input).Return(set.Set{}, wantErr)

	if _, err := reader.Read("refused.yaml", input); !errors.Is(err, wantErr) {
		t.Fatalf("MockReader.Read error = %v, want %v", err, wantErr)
	}
}
