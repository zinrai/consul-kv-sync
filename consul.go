package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	requestTimeout              = 30 * time.Second
	maxOperationsPerTransaction = 128
)

type consul struct {
	client *http.Client
	addr   string
	token  string
}

func newConsul(addr, token string) *consul {
	// Not rejected: the consul CLI accepts CONSUL_HTTP_ADDR without a scheme.
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	return &consul{
		client: &http.Client{Timeout: requestTimeout},
		addr:   strings.TrimRight(addr, "/"),
		token:  token,
	}
}

func (c *consul) readAll(ctx context.Context, keys []string) (map[string]storedValue, error) {
	stored := make(map[string]storedValue, len(keys))
	for batch := range slices.Chunk(keys, maxOperationsPerTransaction) {
		if err := c.read(ctx, batch, stored); err != nil {
			return nil, err
		}
	}
	return stored, nil
}

type operation struct {
	KV kvOperation
}

type kvOperation struct {
	Verb  string
	Key   string
	Value []byte
	Index uint64
}

func (c *consul) read(ctx context.Context, keys []string, stored map[string]storedValue) error {
	operations := make([]operation, len(keys))
	for i, key := range keys {
		// Not GET on kv/: Consul redirects a key that has an empty segment to
		// another key, and would answer with the value of that one.
		operations[i].KV = kvOperation{Verb: "get-or-empty", Key: key}
	}
	response, body, err := c.transact(ctx, operations)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return responseError(response, body)
	}
	return storeExistingKeys(body, len(keys), stored)
}

func storeExistingKeys(body []byte, keysRead int, stored map[string]storedValue) error {
	var answer struct {
		Results []struct {
			KV struct {
				Key         string
				Value       []byte
				Flags       uint64
				ModifyIndex uint64
			}
		}
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return err
	}
	// Not taken as the whole answer: Consul leaves out the keys that the token
	// cannot read, and they would be reported as missing.
	if len(answer.Results) != keysRead {
		return errors.New("the token cannot read every key in the input")
	}
	for _, result := range answer.Results {
		// Not told by the value: a key that exists can have an empty one.
		if pair := result.KV; pair.ModifyIndex != 0 {
			stored[pair.Key] = storedValue{string(pair.Value), pair.Flags, pair.ModifyIndex}
		}
	}
	return nil
}

func (c *consul) apply(ctx context.Context, changes []change) error {
	operations := make([]operation, len(changes))
	for i, change := range changes {
		// Not the verb set: it would overwrite a value written since the keys
		// were read.
		operations[i].KV = kvOperation{"cas", change.key, []byte(change.value), change.baseIndex}
	}
	response, body, err := c.transact(ctx, operations)
	if err != nil {
		return err
	}
	if response.StatusCode == http.StatusConflict {
		return rollbackError(body, changes)
	}
	if response.StatusCode != http.StatusOK {
		return responseError(response, body)
	}
	return nil
}

func (c *consul) transact(ctx context.Context, operations []operation) (*http.Response, []byte, error) {
	payload, err := json.Marshal(operations)
	if err != nil {
		return nil, nil, err
	}
	return c.send(ctx, http.MethodPut, "txn", bytes.NewReader(payload))
}

func rollbackError(body []byte, changes []change) error {
	var response struct {
		Errors []struct {
			OpIndex int
			What    string
		}
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return err
	}
	errs := []error{fmt.Errorf("transaction of %d change(s) rolled back", len(changes))}
	for _, failure := range response.Errors {
		errs = append(errs, errors.New(failure.What))
	}
	return errors.Join(errs...)
}

func (c *consul) send(ctx context.Context, method, apiPath string, payload io.Reader) (*http.Response, []byte, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.addr+"/v1/"+apiPath, payload)
	if err != nil {
		return nil, nil, err
	}
	if c.token != "" {
		request.Header.Set("X-Consul-Token", c.token)
	}

	response, err := c.client.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	return response, body, err
}

func responseError(response *http.Response, body []byte) error {
	return fmt.Errorf("consul returned %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
}
