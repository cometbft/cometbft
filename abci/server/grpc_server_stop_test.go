package server

import "testing"

func TestGRPCServerOnStopWithNilServerDoesNotPanic(t *testing.T) {
	s := &GRPCServer{}
	s.OnStop()
}
