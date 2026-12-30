// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package otlpmetrichttp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func TestOpenReaderURLDoesNotMutateURL(t *testing.T) {
	u, err := url.Parse(`otlp-http://127.0.0.1:4318/v1/metrics?insecure=true&headers={"authorization":"Bearer t"}`)
	if err != nil {
		t.Fatal(err)
	}
	raw := u.String()
	reader, err := new(URLOpener).OpenReaderURL(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Shutdown(t.Context()) })
	if u.String() != raw {
		t.Fatalf("mutated URL %q", u.String())
	}
}

func TestOpenReaderURLSendsHeaders(t *testing.T) {
	got := make(chan http.Header, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		got <- r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	host := strings.TrimPrefix(srv.URL, "http://")
	u, err := url.Parse(`otlp-http://` + host + `/v1/metrics?insecure=true&headers={"authorization":"Bearer t"}`)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := new(URLOpener).OpenReaderURL(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = mp.Shutdown(t.Context()) })
	counter, err := mp.Meter("test").Int64Counter("c")
	if err != nil {
		t.Fatal(err)
	}
	counter.Add(t.Context(), 1)
	if err := mp.ForceFlush(t.Context()); err != nil {
		t.Fatal(err)
	}
	select {
	case header := <-got:
		if header.Get("Authorization") != "Bearer t" {
			t.Fatalf("authorization %q", header.Get("Authorization"))
		}
	case <-t.Context().Done():
		t.Fatal("collector received no request")
	}
}

func TestOpenReaderURLIgnoresInvalidHeaders(t *testing.T) {
	for _, raw := range []string{
		`otlp-http://127.0.0.1:4318/v1/metrics?insecure=true&headers=[1]`,
		`otlp-http://127.0.0.1:4318/v1/metrics?insecure=true&headers=null`,
	} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		reader, err := new(URLOpener).OpenReaderURL(t.Context(), u)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		t.Cleanup(func() { _ = reader.Shutdown(t.Context()) })
	}
}
