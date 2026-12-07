// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package general

import (
	"encoding/json"
	"testing"
)

// A property's Source travels in its JSON as "source", and is left out when
// no collector was recorded, so properties stored before it read the same.
func TestSimplePropertySource(t *testing.T) {
	data, err := SimpleProperty{PropertyName: "title", PropertyValue: "Acme", Source: "HTTP-Probes"}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"property_name":"title","property_value":"Acme","source":"HTTP-Probes"}` {
		t.Errorf("JSON = %s", data)
	}

	data, err = SimpleProperty{PropertyName: "title", PropertyValue: "Acme"}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"property_name":"title","property_value":"Acme"}` {
		t.Errorf("JSON without a source = %s", data)
	}

	var p SimpleProperty
	if err := json.Unmarshal([]byte(`{"property_name":"title","property_value":"Acme","source":"amass-ai:x"}`),
		&p); err != nil || p.Source != "amass-ai:x" {
		t.Errorf("decoded = %+v, %v", p, err)
	}
}
