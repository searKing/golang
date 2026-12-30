// Copyright 2026 The searKing Author. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdoutmetric

import (
	"net/url"
	"testing"
)

func TestOpenReaderURLDoesNotMutateURL(t *testing.T) {
	u, err := url.Parse(`stdout://localhost?pretty_print&no_timestamps`)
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
