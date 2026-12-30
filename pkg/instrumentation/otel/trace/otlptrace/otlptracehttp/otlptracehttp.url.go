// Copyright 2024 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package otlptracehttp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	url_ "github.com/searKing/golang/pkg/instrumentation/otel/url"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// URLOpener opens OTLP Trace HTTP URLs like "otlp-http://endpoint:4318/v1/traces".
// Query parameters:
//   - insecure: use HTTP instead of HTTPS when true
//   - compression: gzip or none
//   - no_proxy: disable proxy when true
//   - headers: JSON object of request headers
type URLOpener struct {
	// Options specifies the options to pass to OpenExporter.
	Options []Option
}

// Scheme returns the scheme supported by this trace exporter.
func (o *URLOpener) Scheme() string { return "otlp-http" }

// OpenExporterURL opens a trace.SpanExporter based on u.
func (o *URLOpener) OpenExporterURL(ctx context.Context, u *url.URL) (sdktrace.SpanExporter, error) {
	u = u.Clone()
	q := u.Query()
	u.RawQuery = ""
	u.RawFragment = ""

	{
		scheme, err := parseScheme(q)
		if err != nil {
			return nil, err
		}
		u.Scheme = scheme
	}
	opts := slices.Clone(o.Options)
	{
		var otlpOpts []otlptracehttp.Option
		otlpOpts = append(otlpOpts, otlptracehttp.WithEndpointURL(u.String()))
		{
			opts, err := parseOtlpOpts(q)
			if err != nil {
				return nil, err
			}
			otlpOpts = append(otlpOpts, opts...)
		}
		opts = append(opts, WithOptionOtlpOptions(otlpOpts...))
	}
	return OpenExporter(ctx, opts...)
}

func parseScheme(q url.Values) (scheme string, err error) {
	b, err := url_.ParseBoolFromValues(q, "insecure")
	if err != nil {
		return "", err
	}
	if b {
		scheme = "http"
	} else {
		scheme = "https"
	}
	q.Del("insecure")
	return
}

func parseOtlpOpts(q url.Values, opts ...otlptracehttp.Option) ([]otlptracehttp.Option, error) {
	{
		v := q.Get("compression")
		switch v {
		case "gzip":
			opts = append(opts, otlptracehttp.WithCompression(otlptracehttp.GzipCompression))
		case "none":
			opts = append(opts, otlptracehttp.WithCompression(otlptracehttp.NoCompression))
		case "":
		default:
			return nil, fmt.Errorf("unknown quary parameter compression: %s", v)
		}
		q.Del("compression")
	}
	{
		b, err := url_.ParseBoolFromValues(q, "no_proxy")
		if err != nil {
			return nil, err
		}
		if b {
			// No Proxy
			opts = append(opts, otlptracehttp.WithProxy(func(_ *http.Request) (*url.URL, error) { return nil, nil }))
		}
		q.Del("no_proxy")
	}
	{
		headers := make(map[string]string)
		for _, data := range q["headers"] {
			if err := json.Unmarshal([]byte(data), &headers); err != nil {
				return nil, fmt.Errorf("unknown query parameter headers: %w", err)
			}
		}
		if len(headers) > 0 {
			opts = append(opts, otlptracehttp.WithHeaders(headers))
		}
		q.Del("headers")
	}
	return opts, nil
}
