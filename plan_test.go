package main

import (
	"reflect"
	"testing"
)

func TestPlanListsOnlyDifferingDeclaredKeys(t *testing.T) {
	current := map[string]storedValue{
		"changed":    {"old", 42, 3},
		"emptied":    {"old", 0, 4},
		"flagged":    {"v", 1, 8},
		"same":       {"v", 0, 5},
		"undeclared": {"v", 0, 6},
	}
	desired := map[string]string{"changed": "new", "emptied": "", "flagged": "v", "new-empty": "", "same": "v"}
	wantChanges := []change{
		{update, "changed", "new", "old", 42, 3},
		{update, "emptied", "", "old", 0, 4},
		{update, "flagged", "v", "v", 1, 8},
		{create, "new-empty", "", "", 0, 0},
	}
	if changes := plan(current, desired); !reflect.DeepEqual(changes, wantChanges) {
		t.Errorf("plan() =\n%v\nwant\n%v", changes, wantChanges)
	}
}
