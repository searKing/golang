// Copyright 2024 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package url parses query parameters used by OpenTelemetry URL openers.
package url

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"time"
)

// ParseBoolFromValues reports the boolean value of key in q.
// It does not modify q. A missing key returns false and a nil error.
// An empty value is true. Any other value must be a JSON boolean.
func ParseBoolFromValues(q url.Values, key string) (bool, error) {
	if !q.Has(key) {
		return false, nil
	}
	s := q.Get(key)
	if s == "" {
		return true, nil
	}
	var b bool
	err := json.Unmarshal([]byte(s), &b)
	if err != nil {
		return false, err
	}
	return b, nil
}

// ParseHeadersFromValues parses key from q as JSON objects of strings.
// It does not modify q. A missing key returns a nil map and a nil error.
// Later values overwrite the same header name. An empty object returns a
// nil map. JSON null is an error. A JSON null header value becomes an
// empty string.
func ParseHeadersFromValues(q url.Values, key string) (map[string]string, error) {
	values := q[key]
	if len(values) == 0 {
		return nil, nil
	}
	headers := map[string]string{}
	for _, data := range values {
		var next map[string]string
		if err := json.Unmarshal([]byte(data), &next); err != nil {
			return nil, err
		}
		if next == nil {
			return nil, fmt.Errorf("query parameter %s must be a JSON object of strings", key)
		}
		maps.Copy(headers, next)
	}
	if len(headers) == 0 {
		return nil, nil
	}
	return headers, nil
}

// ParseTimeDurationFromValues parses key from q as a JSON number of
// nanoseconds, matching encoding/json for time.Duration.
// It does not modify q. A missing or empty key returns 0 and a nil error.
func ParseTimeDurationFromValues(q url.Values, key string) (time.Duration, error) {
	if !q.Has(key) {
		return 0, nil
	}
	s := q.Get(key)
	if s == "" {
		return 0, nil
	}
	var b time.Duration
	err := json.Unmarshal([]byte(s), &b)
	if err != nil {
		return 0, err
	}
	return b, nil
}
