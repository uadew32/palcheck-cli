package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunRejectsMixedSources(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-stdin", "-file", "candidates.txt", "Racecar"}, strings.NewReader(""), &out, &errOut)
	if code != 2 {
		t.Fatalf("run returned %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "choose -stdin or -file") {
		t.Fatalf("unexpected stderr %q", errOut.String())
	}
}
