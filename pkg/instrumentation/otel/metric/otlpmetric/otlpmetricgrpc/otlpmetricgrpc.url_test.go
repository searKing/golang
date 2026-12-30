// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package otlpmetricgrpc

import (
	"net"
	"net/url"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestOpenReaderURLDoesNotMutateURL(t *testing.T) {
	u, err := url.Parse(`otlp-grpc://127.0.0.1:4317?insecure=true&headers={"authorization":"Bearer t"}`)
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
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan metadata.MD, 1)
	srv := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
		md, _ := metadata.FromIncomingContext(stream.Context())
		select {
		case got <- md.Copy():
		default:
		}
		return status.Error(codes.Unimplemented, "test collector")
	}))
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	u, err := url.Parse(`otlp-grpc://` + lis.Addr().String() + `?insecure=true&headers={"authorization":"Bearer t"}`)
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
	_ = mp.ForceFlush(t.Context())
	select {
	case md := <-got:
		if got := md.Get("authorization"); len(got) == 0 || got[0] != "Bearer t" {
			t.Fatalf("authorization %v", md.Get("authorization"))
		}
	case <-t.Context().Done():
		t.Fatal("collector received no request")
	}
}

func TestOpenReaderURLIgnoresInvalidHeaders(t *testing.T) {
	for _, raw := range []string{
		`otlp-grpc://127.0.0.1:4317?insecure=true&headers=[1]`,
		`otlp-grpc://127.0.0.1:4317?insecure=true&headers=null`,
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
