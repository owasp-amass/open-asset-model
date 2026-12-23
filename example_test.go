// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package open_asset_model_test

import (
	"fmt"

	oam "github.com/owasp-amass/open-asset-model"
	"github.com/owasp-amass/open-asset-model/dns"
)

// The example README.md shows.
func Example() {
	name := dns.FQDN{Name: "www.example.com"}
	data, _ := name.JSON()
	fmt.Println(name.AssetType(), name.Key(), string(data))

	fmt.Println(oam.ValidRelationship(oam.FQDN, "registration", oam.SimpleRelation, oam.DomainRecord))

	m, _ := oam.RelationshipMeaning(oam.DomainRecord, "registrant_contact", oam.SimpleRelation, oam.ContactRecord)
	fmt.Println(m.Attribution)
	// Output:
	// FQDN www.example.com {"name":"www.example.com"}
	// true
	// controller
}
