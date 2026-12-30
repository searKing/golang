// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package otlptracegrpc

import (
	"context"
	"net"
	"net/url"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	collecttrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestOpenExporterURLDoesNotMutateURL(t *testing.T) {
	u, err := url.Parse(`otlp-grpc://127.0.0.1:4317?insecure=true&headers={"authorization":"Bearer t"}`)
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
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan metadata.MD, 1)
	srv := grpc.NewServer()
	collecttrace.RegisterTraceServiceServer(srv, &headerTraceServer{got: got})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	u, err := url.Parse(`otlp-grpc://` + lis.Addr().String() + `?insecure=true&headers={"authorization":"Bearer t"}`)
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
	case md := <-got:
		if got := md.Get("authorization"); len(got) == 0 || got[0] != "Bearer t" {
			t.Fatalf("authorization %v", md.Get("authorization"))
		}
	case <-t.Context().Done():
		t.Fatal("collector received no request")
	}
}

func TestOpenExporterURLIgnoresInvalidHeaders(t *testing.T) {
	for _, raw := range []string{
		`otlp-grpc://127.0.0.1:4317?insecure=true&headers=[1]`,
		`otlp-grpc://127.0.0.1:4317?insecure=true&headers=null`,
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

type headerTraceServer struct {
	collecttrace.UnimplementedTraceServiceServer
	got chan metadata.MD
}

func (s *headerTraceServer) Export(ctx context.Context, _ *collecttrace.ExportTraceServiceRequest) (*collecttrace.ExportTraceServiceResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	s.got <- md.Copy()
	return &collecttrace.ExportTraceServiceResponse{}, nil
}
