// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package url

import (
	"strings"
	"testing"
)

// Who collected a response does not change its value: the same answer from
// two collectors is the same value, each with its own source.
func TestHTTPResponseSourceIsNotTheValue(t *testing.T) {
	a := HTTPResponseProperty{Status: 200, Headers: map[string][]string{"Server": {"nginx"}}}
	b := a
	b.Source = "HTTP-Probes"
	if a.Value() != b.Value() {
		t.Errorf("values differ: %q, %q", a.Value(), b.Value())
	}
	data, err := b.JSON()
	if err != nil || !strings.Contains(string(data), `"source":"HTTP-Probes"`) {
		t.Errorf("JSON = %s, %v", data, err)
	}
}
