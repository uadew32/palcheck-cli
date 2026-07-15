package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type result struct {
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
	Palindrome bool   `json:"palindrome"`
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	quiet := fs.Bool("quiet", false, "print only yes or no")
	jsonOut := fs.Bool("json", false, "emit a JSON record")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: palcheck [flags] <text>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}

	input := strings.Join(fs.Args(), " ")
	normalized := Normalize(input)
	ok := IsPalindrome(input)

	switch {
	case *jsonOut:
		if err := json.NewEncoder(stdout).Encode(result{Input: input, Normalized: normalized, Palindrome: ok}); err != nil {
			fmt.Fprintf(stderr, "palcheck: write json: %v\n", err)
			return 2
		}
	case *quiet:
		if ok {
			fmt.Fprintln(stdout, "yes")
		} else {
			fmt.Fprintln(stdout, "no")
		}
	default:
		verdict := "not a palindrome"
		if ok {
			verdict = "palindrome"
		}
		fmt.Fprintf(stdout, "%q -> %s (%s)\n", input, verdict, normalized)
	}
	if !ok {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
