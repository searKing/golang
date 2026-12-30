// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package otlptracehttp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestOpenExporterURLDoesNotMutateURL(t *testing.T) {
	u, err := url.Parse(`otlp-http://127.0.0.1:4318/v1/traces?insecure=true&headers={"authorization":"Bearer t"}`)
	if err != nil {
		t.Fatal(err)
	}
	raw := u.String()
	exp, err := new(URLOpener).OpenExporterURL(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exp.Shutdown(t.Context()) })
	if u.String() != raw {
		t.Fatalf("mutated URL %q", u.String())
	}
}

func TestOpenExporterURLSendsHeaders(t *testing.T) {
	got := make(chan http.Header, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		got <- r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	host := strings.TrimPrefix(srv.URL, "http://")
	u, err := url.Parse(`otlp-http://` + host + `/v1/traces?insecure=true&headers={"authorization":"Bearer t"}`)
	if err != nil {
		t.Fatal(err)
	}
	exp, err := new(URLOpener).OpenExporterURL(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exp.Shutdown(t.Context()) })

	spans := tracetest.SpanStub{Name: "export"}.Snapshot()
	if err := exp.ExportSpans(t.Context(), []sdktrace.ReadOnlySpan{spans}); err != nil {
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

func TestOpenExporterURLRejectsBadHeaders(t *testing.T) {
	u, err := url.Parse(`otlp-http://127.0.0.1:4318/v1/traces?insecure=true&headers=[1]`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = new(URLOpener).OpenExporterURL(t.Context(), u)
	if err == nil {
		t.Fatal("expected invalid headers")
	}
	if !strings.Contains(err.Error(), "headers") {
		t.Fatalf("error %v", err)
	}
}

func TestOpenExporterURLAcceptsPublishedNullHeaders(t *testing.T) {
	for _, raw := range []string{
		`otlp-http://127.0.0.1:4318/v1/traces?insecure=true&headers=null`,
		`otlp-http://127.0.0.1:4318/v1/traces?insecure=true&headers={"a":"1"}&headers=null`,
	} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		exp, err := new(URLOpener).OpenExporterURL(t.Context(), u)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		t.Cleanup(func() { _ = exp.Shutdown(t.Context()) })
	}
}

func TestOpenExporterURLRejectsBadCompression(t *testing.T) {
	u, err := url.Parse(`otlp-http://127.0.0.1:4318/v1/traces?insecure=true&compression=brotli`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = new(URLOpener).OpenExporterURL(t.Context(), u)
	if err == nil {
		t.Fatal("expected invalid compression")
	}
}

func TestOpenExporterURLDoesNotWriteOptionsBackingArray(t *testing.T) {
	opts := make([]Option, 1, 2)
	opts[0] = EmptyOption{}
	o := &URLOpener{Options: opts}
	u, err := url.Parse(`otlp-http://127.0.0.1:4318/v1/traces?insecure=true`)
	if err != nil {
		t.Fatal(err)
	}
	exp, err := o.OpenExporterURL(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exp.Shutdown(t.Context()) })
	if opts[:2][1] != nil {
		t.Fatal("OpenExporterURL wrote into the Options backing array")
	}
}
