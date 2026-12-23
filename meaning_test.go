// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0
package open_asset_model

import (
	"regexp"
	"slices"
	"testing"
)

// defined lists every relationship the model allows.
func defined() []meaningKey {
	var out []meaningKey
	for _, src := range AssetList {
		for label, rtypes := range assetTypeRelations(src) {
			for rtype, destinations := range rtypes {
				for _, dst := range destinations {
					out = append(out, meaningKey{src, label, rtype, dst})
				}
			}
		}
	}
	return out
}

// Every relationship has a meaning, and every meaning a relationship.
func TestEveryRelationshipHasAMeaning(t *testing.T) {
	want := map[meaningKey]bool{}
	for _, k := range defined() {
		want[k] = true
		if _, ok := RelationshipMeaning(k.source, k.label, k.rtype, k.destination); !ok {
			t.Errorf("%s --%s (%s)--> %s has no entry in meanings.json", k.source, k.label, k.rtype, k.destination)
		}
	}

	seen := map[meaningKey]bool{}
	for _, m := range RelationshipMeanings() {
		k := m.key()
		if !want[k] {
			t.Errorf("meanings.json describes %s --%s (%s)--> %s, which the model does not define",
				m.Source, m.Label, m.RelationType, m.Destination)
		}
		if seen[k] {
			t.Errorf("%s --%s (%s)--> %s is described twice", m.Source, m.Label, m.RelationType, m.Destination)
		}
		seen[k] = true
	}
}

func TestMeaningsAreComplete(t *testing.T) {
	attributions := []Attribution{Controller, Controls, SameSubject, Shared, Infrastructure, ThirdParty, Descriptive}
	purposes := []Purpose{PurposeRegistration, PurposeCertificate, PurposeCorporate, PurposeContact, PurposeNetwork,
		PurposeDNS, PurposeWeb, PurposeIdentity, PurposeFinancial, PurposeProduct, PurposeHierarchy}
	for _, m := range RelationshipMeanings() {
		name := string(m.Source) + " " + m.Label + " " + string(m.Destination)
		if !slices.Contains(attributions, m.Attribution) {
			t.Errorf("%s: unknown attribution %q", name, m.Attribution)
		}
		if !slices.Contains(purposes, m.Purpose) {
			t.Errorf("%s: unknown purpose %q", name, m.Purpose)
		}
		if m.Vendor && m.Attribution != ThirdParty {
			t.Errorf("%s: only a third party can be a vendor", name)
		}
		if m.Note == "" {
			t.Errorf("%s: a note must explain the choice", name)
		}
	}
}

func TestRelationshipMeaning(t *testing.T) {
	m, ok := RelationshipMeaning(DomainRecord, "registrant_contact", SimpleRelation, ContactRecord)
	if !ok || m.Attribution != Controller || m.Purpose != PurposeRegistration {
		t.Errorf("registrant_contact = %+v, %v", m, ok)
	}
	if m, ok := RelationshipMeaning(DomainRecord, "rdap_url", SimpleRelation, URL); !ok || m.Vendor {
		t.Errorf("a registry's RDAP service is a vendor: %+v, %v", m, ok)
	}
	if _, ok := RelationshipMeaning(DomainRecord, "registrant_contact", SimpleRelation, URL); ok {
		t.Error("a relationship the model does not define has a meaning")
	}

	all := RelationshipMeanings()
	all[0].Label = "changed"
	if RelationshipMeanings()[0].Label == "changed" {
		t.Error("a caller can change the model's meanings")
	}
}

// Labels are lower-case words, and one role has one label: a registration's
// contacts are named alike whatever they register, and no label v1.0.0
// replaced comes back.
func TestLabelsFollowTheModelsRules(t *testing.T) {
	word := regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	replaced := []string{"bucket", "cloud_account", "dmarc_reports_to", "federated_with", "program_page",
		"registrant", "report_endpoint", "username_seed"}
	for _, k := range defined() {
		if !word.MatchString(k.label) {
			t.Errorf("%s has the label %q", k.source, k.label)
		}
		if slices.Contains(replaced, k.label) {
			t.Errorf("%s has the replaced label %q", k.source, k.label)
		}
	}
	for _, record := range []AssetType{AutnumRecord, DomainRecord, IPNetRecord} {
		if !ValidRelationship(record, "registrant_contact", SimpleRelation, ContactRecord) {
			t.Errorf("%s has no registrant_contact", record)
		}
	}
}

func TestGeneralizedRelations(t *testing.T) {
	for _, k := range []meaningKey{
		{FQDN, "account_id", SimpleRelation, Identifier},
		{Identifier, "account_id", SimpleRelation, Identifier},
		{FQDN, "reports_to", SimpleRelation, FQDN},
		{Service, "reports_to", SimpleRelation, URL},
		{FQDN, "cloud_resource", SimpleRelation, CloudResource},
		{CloudResource, "provider", SimpleRelation, Organization},
	} {
		if !ValidRelationship(k.source, k.label, k.rtype, k.destination) {
			t.Errorf("%s should allow %s --%s--> %s", k.label, k.source, k.rtype, k.destination)
		}
	}
	if ValidRelationship(FQDN, "reports_to", SimpleRelation, URL) {
		t.Error("a domain's mail policy names a domain, not a URL")
	}
}
