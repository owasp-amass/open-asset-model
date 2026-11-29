// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package account

import (
	"encoding/json"

	model "github.com/owasp-amass/open-asset-model"
)

// Known account types.
const (
	Checking = "checking" // Checking bank account
	// BugBountyProgram is a public bug-bounty or vulnerability disclosure
	// program; its unique ID is "<platform>:<handle>", such as "hackerone:acme".
	BugBountyProgram = "bug_bounty_program"
	// PackageNamespace is a namespace on a software package registry, such
	// as a Maven Central groupId or an npm scope; its unique ID is
	// "<registry>:<namespace>", such as "maven:com.example" or "npm:@example".
	PackageNamespace = "package_namespace"
	// AdsSeller is a seller account on an advertising system, as the ad
	// system's sellers.json lists it; its unique ID is "<ad system
	// domain>:<seller ID>", such as "google.com:pub-1234567890".
	AdsSeller = "ads_seller"
	// CodeHostOrganization is an organization on a code host, such as a
	// GitHub organization or a GitLab group; CodeHostUser is a user there.
	// Their unique IDs are "<host>:<handle>", such as "github:owasp".
	CodeHostOrganization = "code_host_organization"
	CodeHostUser         = "code_host_user"
	// PlatformProfile is a public profile on a platform that is not a code
	// host, such as a social network, a developer community or a package
	// registry's user page; its unique ID is "<platform>:<handle>", such as
	// "keybase:owasp". A code-host user found the same way is a CodeHostUser.
	PlatformProfile = "platform_profile"
)

// Account represents an account managed by an organization.
// Should support relationships for the following:
// - User (e.g. Person or Organization)
// - Funds transfers
// - IBAN and SWIFT codes
type Account struct {
	ID       string  `json:"unique_id"`
	Type     string  `json:"account_type"`
	Username string  `json:"username,omitempty"`
	Number   string  `json:"account_number,omitempty"`
	Balance  float64 `json:"balance,omitempty"`
	Active   bool    `json:"active,omitempty"`
}

// Key implements the Asset interface.
func (a Account) Key() string {
	return a.ID
}

// AssetType implements the Asset interface.
func (a Account) AssetType() model.AssetType {
	return model.Account
}

// JSON implements the Asset interface.
func (a Account) JSON() ([]byte, error) {
	return json.Marshal(a)
}
