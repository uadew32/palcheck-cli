package main

import (
	"bufio"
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

func readLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	quiet := fs.Bool("quiet", false, "print only yes or no")
	jsonOut := fs.Bool("json", false, "emit newline-delimited JSON")
	fromStdin := fs.Bool("stdin", false, "read one candidate per line from stdin")
	file := fs.String("file", "", "read one candidate per line from a file")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: palcheck [flags] <text>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *fromStdin && *file != "" {
		fmt.Fprintln(stderr, "palcheck: choose -stdin or -file, not both")
		return 2
	}

	var inputs []string
	switch {
	case *fromStdin:
		lines, err := readLines(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "palcheck: read stdin: %v\n", err)
			return 2
		}
		inputs = lines
	case *file != "":
		f, err := os.Open(*file)
		if err != nil {
			fmt.Fprintf(stderr, "palcheck: %v\n", err)
			return 2
		}
		lines, readErr := readLines(f)
		closeErr := f.Close()
		if readErr != nil {
			fmt.Fprintf(stderr, "palcheck: read file: %v\n", readErr)
			return 2
		}
		if closeErr != nil {
			fmt.Fprintf(stderr, "palcheck: close file: %v\n", closeErr)
			return 2
		}
		inputs = lines
	default:
		if fs.NArg() == 0 {
			fs.Usage()
			return 2
		}
		inputs = []string{strings.Join(fs.Args(), " ")}
	}

	if len(inputs) == 0 {
		return 0
	}

	encoder := json.NewEncoder(stdout)
	status := 0
	for _, input := range inputs {
		normalized := Normalize(input)
		ok := IsPalindrome(input)
		switch {
		case *jsonOut:
			if err := encoder.Encode(result{Input: input, Normalized: normalized, Palindrome: ok}); err != nil {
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
			status = 1
		}
	}
	return status
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
