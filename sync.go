package main

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
)

func sync(ctx context.Context, c *consul, in io.Reader, out io.Writer, apply bool) (differs bool, err error) {
	desired, err := parseInput(in)
	if err != nil {
		return false, fmt.Errorf("standard input: %w", err)
	}
	changes, err := compare(ctx, c, out, desired)
	if err != nil || !apply || len(changes) == 0 {
		return len(changes) > 0, err
	}
	if err := applyChanges(ctx, c, changes); err != nil {
		return false, err
	}
	// Not concluded from the answers to the writes: an accepted write does not
	// show that what is stored matches the input.
	changes, err = compare(ctx, c, out, desired)
	return len(changes) > 0, err
}

func compare(ctx context.Context, c *consul, out io.Writer, desired map[string]string) ([]change, error) {
	// Not every key in Consul: others write there too, and their keys are not
	// the input's to judge.
	current, err := c.readAll(ctx, slices.Sorted(maps.Keys(desired)))
	if err != nil {
		return nil, err
	}
	changes := plan(current, desired)
	fmt.Fprintf(out, "%s: %d change(s)\n", c.addr, len(changes))
	for _, change := range changes {
		fmt.Fprintln(out, change)
	}
	return changes, nil
}

func applyChanges(ctx context.Context, c *consul, changes []change) error {
	for batch := range slices.Chunk(changes, maxOperationsPerTransaction) {
		if err := c.apply(ctx, batch); err != nil {
			return err
		}
	}
	return nil
}
