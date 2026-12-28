package main

import (
	"fmt"
	"maps"
	"slices"
)

type action string

const (
	create action = "create"
	update action = "update"
)

type storedValue struct {
	value       string
	flags       uint64
	modifyIndex uint64
}

type change struct {
	action    action
	key       string
	value     string
	oldValue  string
	oldFlags  uint64
	baseIndex uint64
}

func (c change) String() string {
	if c.action == create {
		return fmt.Sprintf("%s %q: %q", c.action, c.key, c.value)
	}
	text := fmt.Sprintf("%s %q: %q -> %q", c.action, c.key, c.oldValue, c.value)
	if c.oldFlags != 0 {
		text += fmt.Sprintf(", flags %d -> 0", c.oldFlags)
	}
	return text
}

func plan(current map[string]storedValue, desired map[string]string) []change {
	var changes []change
	for _, key := range slices.Sorted(maps.Keys(desired)) {
		stored, exists := current[key]
		if exists && stored.value == desired[key] && stored.flags == 0 {
			continue
		}
		changes = append(changes, change{writeAction(exists), key, desired[key], stored.value, stored.flags, stored.modifyIndex})
	}
	return changes
}

func writeAction(exists bool) action {
	if exists {
		return update
	}
	return create
}
