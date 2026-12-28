package main

import (
	"strings"
	"testing"
)

func TestParseInputRejectsAmbiguousInput(t *testing.T) {
	for name, input := range map[string]string{
		"null":          `null`,
		"null value":    `{"app/k": null}`,
		"number":        `{"app/k": 1.10}`,
		"list":          `{"app/k": ["a"]}`,
		"duplicate key": `{"app/k": "1", "app/k": "2"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := parseInput(strings.NewReader(input)); err == nil {
				t.Errorf("parseInput() = %q", got)
			}
		})
	}
}
