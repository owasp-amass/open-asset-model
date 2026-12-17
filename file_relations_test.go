// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package open_asset_model

import "testing"

// A File records what it mentions (contains), who made it (author), the
// software that produced it (created_with) and its content hash
// (fingerprint). Where it was retrieved is the URL "file" relation only.
func TestFileRelations(t *testing.T) {
	for _, dst := range []AssetType{Account, ContactRecord, FQDN, File, GeoLocation, Identifier, IPAddress,
		Netblock, Organization, Person, Phone, StreetAddress, URL} {
		if !ValidRelationship(File, "contains", SimpleRelation, dst) {
			t.Errorf("File --contains--> %s is not valid", dst)
		}
	}
	for _, dst := range []AssetType{Organization, Person} {
		if !ValidRelationship(File, "author", SimpleRelation, dst) {
			t.Errorf("File --author--> %s is not valid", dst)
		}
	}
	for _, dst := range []AssetType{Product, ProductRelease} {
		if !ValidRelationship(File, "created_with", SimpleRelation, dst) {
			t.Errorf("File --created_with--> %s is not valid", dst)
		}
	}
	if !ValidRelationship(File, "fingerprint", SimpleRelation, Identifier) {
		t.Error("File --fingerprint--> Identifier is not valid")
	}
	if !ValidRelationship(URL, "file", SimpleRelation, File) {
		t.Error("URL --file--> File is not valid")
	}

	if ValidRelationship(File, "url", SimpleRelation, URL) {
		t.Error("File --url--> URL repeats URL --file--> File and was removed")
	}
	if ValidRelationship(File, "author", SimpleRelation, FQDN) {
		t.Error("a name cannot author a document")
	}
}

// Positions are reached from what is at them: a street address, an IP
// address's geolocation, a file that records one, an organization's
// headquarters. A GeoLocation points nowhere.
func TestGeoLocationRelations(t *testing.T) {
	for _, src := range []AssetType{StreetAddress, IPAddress} {
		if !ValidRelationship(src, "geolocation", SimpleRelation, GeoLocation) {
			t.Errorf("%s --geolocation--> GeoLocation is not valid", src)
		}
	}
	if !ValidRelationship(File, "contains", SimpleRelation, GeoLocation) {
		t.Error("File --contains--> GeoLocation is not valid")
	}
	if !ValidRelationship(Organization, "hq_location", SimpleRelation, GeoLocation) {
		t.Error("Organization --hq_location--> GeoLocation is not valid")
	}
	if ValidRelationship(Organization, "geolocation", SimpleRelation, GeoLocation) {
		t.Error("an organization's position is its headquarters': hq_location, not geolocation")
	}
	if rels := GetAssetOutgoingRelations(GeoLocation); len(rels) != 0 {
		t.Errorf("GeoLocation has outgoing relations %v", rels)
	}
}

// The plain "an address of" edge has one label, street_address, wherever an
// asset points to a StreetAddress; role labels name the address's role.
func TestStreetAddressRelations(t *testing.T) {
	for _, src := range []AssetType{ContactRecord, Organization, Person} {
		if !ValidRelationship(src, "street_address", SimpleRelation, StreetAddress) {
			t.Errorf("%s --street_address--> StreetAddress is not valid", src)
		}
		for _, old := range []string{"location", "address"} {
			if ValidRelationship(src, old, SimpleRelation, StreetAddress) {
				t.Errorf("%s --%s--> StreetAddress is still valid", src, old)
			}
		}
	}
	for _, role := range []string{"hq_address", "legal_address"} {
		if !ValidRelationship(Organization, role, SimpleRelation, StreetAddress) {
			t.Errorf("Organization --%s--> StreetAddress is not valid", role)
		}
	}
}

// A network points at the facilities it is present at (facility) apart from
// the operator record it keeps about itself (contact).
func TestAutonomousSystemFacilities(t *testing.T) {
	for _, label := range []string{"contact", "facility"} {
		if !ValidRelationship(AutonomousSystem, label, SimpleRelation, ContactRecord) {
			t.Errorf("AutonomousSystem --%s--> ContactRecord is not valid", label)
		}
	}
	if ValidRelationship(AutonomousSystem, "facility", SimpleRelation, Organization) {
		t.Error("a facility is its record, not its operator")
	}
}
