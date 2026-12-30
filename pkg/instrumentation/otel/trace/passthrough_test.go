// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package trace_test

import (
	"bytes"
	"log/slog"
	"testing"

	"go.opentelemetry.io/otel"

	trace_ "github.com/searKing/golang/pkg/instrumentation/otel/trace"
)

func TestNewTracerProviderKeepsPassthroughDefault(t *testing.T) {
	before := otel.GetTracerProvider()
	tp, err := trace_.NewTracerProvider(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tp.Shutdown(t.Context()) })
	if otel.GetTracerProvider() != before {
		t.Fatal("NewTracerProvider registered a global TracerProvider")
	}
}

func TestNewTracerProviderDoesNotLog(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	tp, err := trace_.NewTracerProvider(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tp.Shutdown(t.Context()) })
	if buf.Len() != 0 {
		t.Fatalf("logged %q", buf.String())
	}
}
