package main

import (
	"io"
	"strings"
	"testing"
)

func TestSyncWithoutApplyOnlyReads(t *testing.T) {
	c := fakeConsul(t, map[string]string{"app/a": "1", "other": "x"}, false)
	for name, test := range map[string]struct {
		input   string
		differs bool
		line    string
	}{
		"same":   {`{"app/a": "1"}`, true, `update "app/a": "1" -> "1", flags 42 -> 0`},
		"update": {`{"app/a": "2"}`, true, `update "app/a": "1" -> "2"`},
		"create": {`{"app/b": "1"}`, true, `create "app/b": "1"`},
		"none":   {`{}`, false, "0 change(s)"},
	} {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			differs, err := sync(t.Context(), c, strings.NewReader(test.input), &out, false)
			if err != nil {
				t.Fatal(err)
			}
			if differs != test.differs || !strings.Contains(out.String(), test.line) {
				t.Errorf("sync() = %v, output %q", differs, out.String())
			}
		})
	}
}

func TestSyncReportsWriteWithoutEffect(t *testing.T) {
	differs, err := sync(t.Context(), fakeConsul(t, nil, true), strings.NewReader(`{"app": "v"}`), io.Discard, true)
	if err != nil {
		t.Fatal(err)
	}
	if !differs {
		t.Error("sync() reported no differences")
	}
}
