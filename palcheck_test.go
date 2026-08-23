package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"A man, a plan, a canal: Panama", "amanaplanacanalpanama"},
		{"No lemon, no melon", "nolemonnomelon"},
		{"was it a car or a cat i saw?", "wasitacaroracatisaw"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := Normalize(tc.input); got != tc.want {
			t.Fatalf("Normalize(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{"A man, a plan, a canal: Panama", true},
		{"No lemon, no melon", true},
		{"palcheck", false},
		{"", true},
		{"0", true},
		{"10", false},
	}
	for _, tc := range cases {
		if got := IsPalindrome(tc.input); got != tc.want {
			t.Fatalf("IsPalindrome(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestRunSingleCandidate(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"A man, a plan, a canal: Panama"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("run returned %d, stderr %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "palindrome") {
		t.Fatalf("unexpected output %q", out.String())
	}
}

func TestRunNotPalindrome(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"palcheck"}, strings.NewReader(""), &out, &errOut)
	if code != 1 {
		t.Fatalf("run returned %d, stderr %q", code, errOut.String())
	}
}

func TestRunUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, strings.NewReader(""), &out, &errOut); code != 2 {
		t.Fatalf("run returned %d, want 2", code)
	}
}

func TestRunStdinQuiet(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-stdin", "-quiet"}, strings.NewReader("No lemon, no melon\npalcheck\n"), &out, &errOut)
	if code != 1 {
		t.Fatalf("run returned %d, stderr %q", code, errOut.String())
	}
	if got, want := out.String(), "yes\nno\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRunJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-json", "Racecar"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("run returned %d, stderr %q", code, errOut.String())
	}
	var got result
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if !got.Palindrome || got.Normalized != "racecar" {
		t.Fatalf("unexpected result %+v", got)
	}
}

func TestRunFileMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "candidates.txt")
	if err := os.WriteFile(path, []byte("Racecar\npalcheck\n"), 0o600); err != nil {
		t.Fatalf("write candidates: %v", err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"-file", path, "-quiet"}, strings.NewReader(""), &out, &errOut)
	if code != 1 {
		t.Fatalf("run returned %d, stderr %q", code, errOut.String())
	}
	if got, want := out.String(), "yes\nno\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
