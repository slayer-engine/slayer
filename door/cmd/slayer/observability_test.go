package main

import (
	"bytes"
	"net"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

func TestObservabilityListenerFailureDoesNotRefuseTheCommand(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_METRICS_ADDR").Return(listener.Addr().String(), nil)
	reader.EXPECT().Lookup("SLAYER_PPROF_ADDR").Return("", nil)
	var output bytes.Buffer
	stop := startObservability(reader, &output)
	stop()
	if !strings.Contains(output.String(), "observability unavailable") {
		t.Fatalf("listener failure was not reported: %q", output.String())
	}
}
