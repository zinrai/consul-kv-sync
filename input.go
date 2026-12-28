package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
)

func parseInput(r io.Reader) (map[string]string, error) {
	// Not map[string]string: it would take null for an empty value.
	var decoded map[string]any
	if err := json.UnmarshalRead(r, &decoded); err != nil {
		return nil, err
	}
	if decoded == nil {
		return nil, errors.New("want a JSON object, got null")
	}

	keys := make(map[string]string, len(decoded))
	for key, value := range decoded {
		text, isString := value.(string)
		if !isString {
			return nil, fmt.Errorf("%q: want a string", key)
		}
		keys[key] = text
	}
	return keys, nil
}
