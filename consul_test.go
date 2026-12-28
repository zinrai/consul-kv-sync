package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeConsul answers every transaction as a read of the stored values, and
// reports an operation that is not a read unless writes are expected.
func fakeConsul(t *testing.T, stored map[string]string, writesExpected bool) *consul {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var operations []operation
		if err := json.NewDecoder(r.Body).Decode(&operations); err != nil {
			t.Errorf("request = %s %s: %v", r.Method, r.URL, err)
		}
		results := make([]map[string]any, len(operations))
		for i, operation := range operations {
			if operation.KV.Verb != "get-or-empty" && !writesExpected {
				t.Errorf("operation = %+v", operation.KV)
			}
			results[i] = map[string]any{"KV": storedPair(operation.KV.Key, stored)}
		}
		json.NewEncoder(w).Encode(map[string]any{"Results": results})
	}))
	t.Cleanup(server.Close)
	return newConsul(server.URL, "")
}

func storedPair(key string, stored map[string]string) map[string]any {
	value, exists := stored[key]
	if !exists {
		return map[string]any{"Key": key}
	}
	return map[string]any{"Key": key, "Value": []byte(value), "Flags": 42, "ModifyIndex": 7}
}

func serve(t *testing.T, status int, body string) *consul {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return newConsul(server.URL, "")
}

func TestReadAllReturnsOnlyExistingKeys(t *testing.T) {
	got, err := fakeConsul(t, map[string]string{"app": "1", "empty": ""}, false).readAll(t.Context(), []string{"app", "empty", "missing"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]storedValue{"app": {"1", 42, 7}, "empty": {"", 42, 7}}
	if len(got) != len(want) || got["app"] != want["app"] || got["empty"] != want["empty"] {
		t.Errorf("readAll() = %v, want %v", got, want)
	}
}

func TestReadAllRejectsFilteredResults(t *testing.T) {
	c := serve(t, http.StatusOK, `{"Results": [{"KV": {"Key": "app", "ModifyIndex": 7}}]}`)
	if got, err := c.readAll(t.Context(), []string{"app", "hidden"}); err == nil {
		t.Errorf("readAll() = %v", got)
	}
}

func TestApplyNamesBaseIndex(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = r.Method + " " + r.RequestURI + " " + string(body)
	}))
	t.Cleanup(server.Close)

	changes := []change{{create, "app/new", "1", "", 0, 0}, {update, "app/old", "", "x", 42, 7}}
	if err := newConsul(server.URL, "").apply(t.Context(), changes); err != nil {
		t.Fatal(err)
	}
	want := `PUT /v1/txn [{"KV":{"Verb":"cas","Key":"app/new","Value":"MQ==","Index":0}},` +
		`{"KV":{"Verb":"cas","Key":"app/old","Value":"","Index":7}}]`
	if got != want {
		t.Errorf("request = %s\nwant      %s", got, want)
	}
}

func TestApplyReportsFailedWrite(t *testing.T) {
	for name, c := range map[string]*consul{
		"rolled back": serve(t, http.StatusConflict, `{"Errors": [{"OpIndex": 0, "What": "index is stale"}]}`),
		"forbidden":   serve(t, http.StatusForbidden, "ACL not found"),
	} {
		if err := c.apply(t.Context(), []change{{create, "app", "1", "", 0, 0}}); err == nil {
			t.Errorf("%s: apply() succeeded", name)
		}
	}
}
