// Copyright 2024 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package otlpmetrichttp

import (
	"context"
	"fmt"
	"net/url"
	"slices"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	url_ "github.com/searKing/golang/pkg/instrumentation/otel/url"
)

// URLOpener opens OTLP Metric HTTP URLs like "otlp-http://endpoint:4318/v1/metrics?compression=gzip&temporality_selector=delta".
// Query parameters:
//   - insecure: use HTTP instead of HTTPS when true
//   - compression: gzip or none
//   - temporality_selector: delta, cumulative, or default
//   - headers: JSON object of request headers
//   - periodic_reader_interval: JSON duration in nanoseconds
type URLOpener struct {
	// Options specifies the options to pass to OpenExporter.
	Options []Option
}

// Scheme returns the scheme supported by this metric.
func (o *URLOpener) Scheme() string { return "otlp-http" }

// OpenReaderURL opens a metric.Reader based on u.
func (o *URLOpener) OpenReaderURL(ctx context.Context, u *url.URL) (sdkmetric.Reader, error) {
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
		var otlpOpts []otlpmetrichttp.Option
		otlpOpts = append(otlpOpts, otlpmetrichttp.WithEndpointURL(u.String()))
		{
			var err error
			otlpOpts, err = parseOtlpOpts(q, otlpOpts...)
			if err != nil {
				return nil, err
			}
		}
		opts = append(opts, WithOptionOtlpOptions(otlpOpts...))
	}
	{
		var readerOpts []sdkmetric.PeriodicReaderOption
		readerOpts, err := parseReaderOpts(q, readerOpts...)
		if err != nil {
			return nil, err
		}
		opts = append(opts, WithOptionPeriodicReaderOptions(readerOpts...))
	}
	return OpenReader(ctx, opts...)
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

func parseOtlpOpts(q url.Values, opts ...otlpmetrichttp.Option) ([]otlpmetrichttp.Option, error) {
	{
		v := q.Get("compression")
		switch v {
		case "gzip":
			opts = append(opts, otlpmetrichttp.WithCompression(otlpmetrichttp.GzipCompression))
		case "none":
			opts = append(opts, otlpmetrichttp.WithCompression(otlpmetrichttp.NoCompression))
		case "":
		default:
			return nil, fmt.Errorf("unknown query parameter compression: %s", v)
		}
		q.Del("compression")
	}

	{
		v := q.Get("temporality_selector")
		switch v {
		case "delta":
			opts = append(opts, otlpmetrichttp.WithTemporalitySelector(func(kind sdkmetric.InstrumentKind) metricdata.Temporality { return metricdata.DeltaTemporality }))
		case "cumulative":
			opts = append(opts, otlpmetrichttp.WithTemporalitySelector(func(kind sdkmetric.InstrumentKind) metricdata.Temporality { return metricdata.CumulativeTemporality }))
		case "default":
			opts = append(opts, otlpmetrichttp.WithTemporalitySelector(sdkmetric.DefaultTemporalitySelector))
		case "":
		default:
			return nil, fmt.Errorf("unknown query parameter temporality_selector: %s", v)
		}
		q.Del("temporality_selector")
	}
	{
		headers, err := url_.ParseHeadersFromValues(q, "headers")
		if err == nil && len(headers) > 0 {
			opts = append(opts, otlpmetrichttp.WithHeaders(headers))
		}
		q.Del("headers")
	}
	return opts, nil
}

func parseReaderOpts(q url.Values, opts ...sdkmetric.PeriodicReaderOption) ([]sdkmetric.PeriodicReaderOption, error) {
	{
		d, err := url_.ParseTimeDurationFromValues(q, "periodic_reader_interval")
		if err != nil {
			return nil, err
		}
		if d != 0 {
			opts = append(opts, sdkmetric.WithInterval(d))
		}
		q.Del("periodic_reader_interval")
	}
	return opts, nil
}
