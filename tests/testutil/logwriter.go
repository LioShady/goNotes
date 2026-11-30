package testutil

import (
	"log"
	"testing"
)

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(string(p))
	return len(p), nil
}

func NewLogger(t *testing.T) *log.Logger {
	return log.New(testWriter{t}, "", 0)
}
