package logging

import (
	"bytes"
	"testing"
)

func TestLogf(t *testing.T) {
	origOut, origQuiet := Output, Quiet
	defer func() { Output, Quiet = origOut, origQuiet }()

	var buf bytes.Buffer
	Output = &buf

	Quiet = false
	Logf("hello %s", "world")
	if got := buf.String(); got != "hello world\n" {
		t.Fatalf("expected log output, got %q", got)
	}

	buf.Reset()
	Quiet = true
	Logf("should not appear")
	if got := buf.String(); got != "" {
		t.Fatalf("expected no output when quiet, got %q", got)
	}
}
