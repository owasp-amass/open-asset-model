// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package url

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"

	model "github.com/owasp-amass/open-asset-model"
)

// HTTPResponseProperty is what a web server answered a request for the URL
// it is attached to: the status code and the response headers, as observed.
// Headers whose values change with every answer (dates, request IDs, cookie
// values) are best left out or reduced before storing, so the property
// records how the server behaves rather than one exchange. Its value is the
// status and a digest of the headers, so a change in the server's behavior
// is a new value beside the earlier ones, and the same answer seen again is
// the same value.
type HTTPResponseProperty struct {
	Status  int                 `json:"status"`
	Headers map[string][]string `json:"headers,omitempty"`
	// Source names who collected the response.
	Source string `json:"source,omitempty"`
}

// Name implements the Property interface.
func (p HTTPResponseProperty) Name() string {
	return "http_response"
}

// Value implements the Property interface: the status code and, when there
// are headers, the first 16 hex digits of the SHA-256 of their JSON
// ("200 3f2a9c1b0d4e5f60").
func (p HTTPResponseProperty) Value() string {
	status := strconv.Itoa(p.Status)
	if len(p.Headers) == 0 {
		return status
	}
	data, err := json.Marshal(p.Headers)
	if err != nil {
		return status
	}
	sum := sha256.Sum256(data)
	return status + " " + hex.EncodeToString(sum[:8])
}

// PropertyType implements the Property interface.
func (p HTTPResponseProperty) PropertyType() model.PropertyType {
	return model.HTTPResponseProperty
}

// JSON implements the Property interface. Header names are written in
// sorted order, so the same response always has the same JSON.
func (p HTTPResponseProperty) JSON() ([]byte, error) {
	return json.Marshal(p)
}
