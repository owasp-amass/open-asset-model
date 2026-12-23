// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0
package open_asset_model

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"sync"
)

// Attribution is what a relationship says about who controls its source.
type Attribution string

const (
	// Controller: the destination identifies a party that controls the
	// source, such as a domain's registrant or a certificate's subject.
	Controller Attribution = "controller"
	// Controls: the source controls the destination, such as an
	// organization's website or its subsidiary.
	Controls Attribution = "controls"
	// SameSubject: the destination is the same subject in another form, and
	// control passes through, as from an FQDN to its domain record.
	SameSubject Attribution = "same_subject"
	// Shared: unrelated parties may share the destination, and control does
	// not pass through, as with the names on a certificate.
	Shared Attribution = "shared"
	// Infrastructure: a technical dependency, such as DNS resolution or
	// routing, that reaches hosts and networks, not owners.
	Infrastructure Attribution = "infrastructure"
	// ThirdParty: the destination is a separate provider, issuer, registrar
	// or operator.
	ThirdParty Attribution = "third_party"
	// Descriptive: the destination describes the source, as an identifier,
	// an address or a phone number does.
	Descriptive Attribution = "attribute"
)

// Purpose is the kind of question a relationship helps to answer.
type Purpose string

const (
	PurposeRegistration Purpose = "registration"
	PurposeCertificate  Purpose = "certificate"
	PurposeCorporate    Purpose = "corporate"
	PurposeContact      Purpose = "contact"
	PurposeNetwork      Purpose = "network"
	PurposeDNS          Purpose = "dns"
	PurposeWeb          Purpose = "web"
	PurposeIdentity     Purpose = "identity"
	PurposeFinancial    Purpose = "financial"
	PurposeProduct      Purpose = "product"
	PurposeHierarchy    Purpose = "hierarchy"
)

// Meaning is what one relationship of the model says. The labels and types
// of a released model do not change within a major version; a Meaning may be
// corrected in a minor one.
type Meaning struct {
	Source       AssetType    `json:"source"`
	Label        string       `json:"label"`
	RelationType RelationType `json:"relation_type"`
	Destination  AssetType    `json:"destination"`
	Attribution  Attribution  `json:"attribution"`
	Purpose      Purpose      `json:"purpose"`
	// Vendor is set for a third party the source depends on, and not for
	// one that is registry or protocol infrastructure, such as an abuse
	// desk or an RDAP, WHOIS or OCSP endpoint.
	Vendor bool `json:"vendor,omitempty"`
	// Note explains the choice, with its exceptions.
	Note string `json:"note"`
}

//go:embed meanings.json
var meaningsJSON []byte

type meaningKey struct {
	source      AssetType
	label       string
	rtype       RelationType
	destination AssetType
}

func (m Meaning) key() meaningKey {
	return meaningKey{m.Source, m.Label, m.RelationType, m.Destination}
}

var loadMeanings = sync.OnceValues(func() ([]Meaning, map[meaningKey]Meaning) {
	var table struct {
		License   string    `json:"_license"`
		About     string    `json:"_about"`
		Relations []Meaning `json:"relations"`
	}
	dec := json.NewDecoder(bytes.NewReader(meaningsJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&table); err != nil {
		panic("meanings.json: " + err.Error())
	}

	index := make(map[meaningKey]Meaning, len(table.Relations))
	for _, m := range table.Relations {
		index[m.key()] = m
	}
	return table.Relations, index
})

// RelationshipMeaning returns what a relationship says, and whether the model
// defines it.
func RelationshipMeaning(src AssetType, label string, rtype RelationType, destination AssetType) (Meaning, bool) {
	_, index := loadMeanings()
	m, ok := index[meaningKey{src, label, rtype, destination}]
	return m, ok
}

// RelationshipMeanings returns the meaning of every relationship the model
// defines, by source, label, relation type and destination.
func RelationshipMeanings() []Meaning {
	all, _ := loadMeanings()
	return append([]Meaning(nil), all...)
}
