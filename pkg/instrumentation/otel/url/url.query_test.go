// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package url

import (
	"maps"
	"net/url"
	"testing"
)

func TestParseHeadersFromValues(t *testing.T) {
	tests := []struct {
		name    string
		values  url.Values
		want    map[string]string
		wantErr bool
	}{
		{name: "missing", values: url.Values{}, want: nil},
		{name: "object", values: url.Values{"headers": {`{"authorization":"Bearer t","x":"1"}`}}, want: map[string]string{"authorization": "Bearer t", "x": "1"}},
		{name: "later overwrites", values: url.Values{"headers": {`{"a":"1"}`, `{"a":"2","b":"3"}`}}, want: map[string]string{"a": "2", "b": "3"}},
		{name: "empty object", values: url.Values{"headers": {`{}`}}, want: nil},
		{name: "null value becomes empty string", values: url.Values{"headers": {`{"a":null}`}}, want: map[string]string{"a": ""}},
		{name: "array", values: url.Values{"headers": {`[1]`}}, wantErr: true},
		{name: "null", values: url.Values{"headers": {`null`}}, wantErr: true},
		{name: "null after object", values: url.Values{"headers": {`{"a":"1"}`, `null`}}, wantErr: true},
		{name: "other key", values: url.Values{"metadata": {`{"a":"1"}`}}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := tt.values.Encode()
			got, err := ParseHeadersFromValues(tt.values, "headers")
			if tt.values.Encode() != before {
				t.Fatalf("mutated values %q", tt.values.Encode())
			}
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got %v, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(got, tt.want) {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestParseBoolFromValues(t *testing.T) {
	q := url.Values{"insecure": {""}}
	got, err := ParseBoolFromValues(q, "insecure")
	if err != nil || !got {
		t.Fatalf("empty %v %v", got, err)
	}
	q.Set("insecure", "true")
	got, err = ParseBoolFromValues(q, "insecure")
	if err != nil || !got {
		t.Fatalf("true %v %v", got, err)
	}
	if _, err := ParseBoolFromValues(url.Values{"insecure": {"nope"}}, "insecure"); err == nil {
		t.Fatal("expected invalid bool")
	}
}

func TestParseTimeDurationFromValues(t *testing.T) {
	got, err := ParseTimeDurationFromValues(url.Values{"periodic_reader_interval": {"1000000000"}}, "periodic_reader_interval")
	if err != nil || got.String() != "1s" {
		t.Fatalf("duration %v %v", got, err)
	}
	if _, err := ParseTimeDurationFromValues(url.Values{"periodic_reader_interval": {"nope"}}, "periodic_reader_interval"); err == nil {
		t.Fatal("expected invalid duration")
	}
}
