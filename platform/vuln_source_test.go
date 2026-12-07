// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package platform

import "testing"

// A vulnerability's data source and the property's collector are two fields.
func TestVulnPropertyDataSourceAndSource(t *testing.T) {
	data, err := VulnProperty{ID: "CVE-2019-00001", Description: "x", DataSource: "NVD", Source: "Vulnerable-Software"}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"CVE-2019-00001","desc":"x","data_source":"NVD","category":"","enum":"","ref":"","source":"Vulnerable-Software"}`
	if string(data) != want {
		t.Errorf("JSON = %s", data)
	}
}
