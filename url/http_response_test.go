// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package url

import (
	"testing"

	model "github.com/owasp-amass/open-asset-model"
	"github.com/stretchr/testify/require"
)

func TestHTTPResponseProperty(t *testing.T) {
	p := HTTPResponseProperty{Status: 301, Headers: map[string][]string{
		"Strict-Transport-Security": {"max-age=31536000"},
		"Location":                  {"https://www.example.com/"},
	}}

	require.Equal(t, "http_response", p.Name())
	require.Regexp(t, `^301 [0-9a-f]{16}$`, p.Value())
	require.Equal(t, "404", HTTPResponseProperty{Status: 404}.Value())

	// the same headers give the same value; other headers another
	same := HTTPResponseProperty{Status: 301, Headers: map[string][]string{
		"Location":                  {"https://www.example.com/"},
		"Strict-Transport-Security": {"max-age=31536000"},
	}}
	require.Equal(t, p.Value(), same.Value())
	other := HTTPResponseProperty{Status: 301, Headers: map[string][]string{"Location": {"https://www.example.com/"}}}
	require.NotEqual(t, p.Value(), other.Value())
	require.Equal(t, model.HTTPResponseProperty, p.PropertyType())

	var _ model.Property = p
	var _ model.Property = &p

	j, err := p.JSON()
	require.NoError(t, err)
	require.JSONEq(t, `{"status":301,"headers":{"Location":["https://www.example.com/"],`+
		`"Strict-Transport-Security":["max-age=31536000"]}}`, string(j))
	// header names come out sorted, so equal responses give equal JSON
	require.Equal(t, `{"status":301,"headers":{"Location":["https://www.example.com/"],`+
		`"Strict-Transport-Security":["max-age=31536000"]}}`, string(j))

	j, err = HTTPResponseProperty{Status: 404}.JSON()
	require.NoError(t, err)
	require.Equal(t, `{"status":404}`, string(j))
}
