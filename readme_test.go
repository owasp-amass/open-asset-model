// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package open_asset_model

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// README.md names every asset type and gives the model's size as it is.
func TestReadmeDescribesTheModel(t *testing.T) {
	data, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := strings.Join(strings.Fields(string(data)), " ")

	for _, a := range AssetList {
		if !strings.Contains(readme, "`"+string(a)+"`") {
			t.Errorf("README.md does not name %s", a)
		}
	}

	meanings, labels := RelationshipMeanings(), map[string]bool{}
	for _, m := range meanings {
		labels[m.Label] = true
	}
	for _, want := range []string{
		fmt.Sprintf("**%d asset types**", len(AssetList)),
		fmt.Sprintf("**%d relationships** between them, under %d labels", len(meanings), len(labels)),
		fmt.Sprintf("**%d kinds of property**", len(PropertyList)),
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md does not say %q", want)
		}
	}
}
