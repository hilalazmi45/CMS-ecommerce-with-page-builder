// Command parity sends the same requests to the PHP and the Go server and
// reports every difference in status, redirect, headers and JSON. Both servers
// need their own copy of one database, so that IDs match. See steps.json.
//
// The steps create and delete accounts: use scratch databases only.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

//go:embed steps.json
var defaultSteps []byte

// step is one request by one visitor. Visitors keep their own cookies.
type step struct {
	Name   string         `json:"name"`
	As     string         `json:"as"`
	Method string         `json:"method"`
	Path   string         `json:"path"`
	Form   map[string]any `json:"form"`
	JSON   bool           `json:"json"`
	// File sends the form as an upload, with this file in the field "file".
	File *file `json:"file"`
	// Save keeps values of the answer for later steps, which use them as {name},
	// or as "{#name}" for a number.
	Save map[string]string `json:"save"`
	// Intended gives the reason for every difference that starts with the key.
	Intended map[string]string `json:"intended"`
}

// file has text, or anything else as base64.
type file struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Base64 []byte `json:"base64"`
}

func main() {
	phpURL := flag.String("php", "", "address of the PHP server")
	goURL := flag.String("go", "", "address of the Go server")
	files := flag.String("steps", "", "comma-separated files with steps, instead of the built-in ones")
	flag.Parse()
	if *phpURL == "" || *goURL == "" {
		fmt.Fprintln(os.Stderr, "name both servers with -php and -go")
		os.Exit(2)
	}

	steps, err := load(*files)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	unexpected := 0
	php, golang := newServer(*phpURL), newServer(*goURL)
	for _, step := range steps {
		differences, err := compare(php, golang, step)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", step.Name, err)
			os.Exit(2)
		}

		problems, reasons := sortOut(differences, step.Intended)
		switch {
		case len(problems) > 0:
			unexpected++
			fmt.Printf("DIFFERS  %s\n         %s\n", step.Name, strings.Join(problems, "\n         "))
		case len(reasons) > 0:
			fmt.Printf("intended %s: %s\n", step.Name, strings.Join(reasons, ", "))
		default:
			fmt.Printf("same     %s\n", step.Name)
		}
	}

	fmt.Printf("\n%d steps, %d with unexpected results\n", len(steps), unexpected)
	if unexpected > 0 {
		os.Exit(1)
	}
}

// sortOut separates intended differences from problems. An intention that no
// longer applies is a problem too.
func sortOut(differences []string, intended map[string]string) (problems, reasons []string) {
	met := map[string]bool{}
	for _, difference := range differences {
		explained := false
		for start := range intended {
			if strings.HasPrefix(difference, start) {
				explained, met[start] = true, true
			}
		}
		if !explained {
			problems = append(problems, difference)
		}
	}
	for _, start := range slices.Sorted(maps.Keys(intended)) {
		if met[start] {
			reasons = append(reasons, intended[start])
		} else {
			problems = append(problems, "should differ at "+start+": "+intended[start])
		}
	}

	return problems, reasons
}

func load(files string) ([]step, error) {
	if files == "" {
		return decode("steps.json", defaultSteps)
	}

	var all []step
	for name := range strings.SplitSeq(files, ",") {
		content, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		steps, err := decode(name, content)
		if err != nil {
			return nil, err
		}
		all = append(all, steps...)
	}

	return all, nil
}

func decode(name string, content []byte) ([]step, error) {
	var steps []step
	if err := json.Unmarshal(content, &steps); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return steps, nil
}
