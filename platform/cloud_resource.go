// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"encoding/json"

	model "github.com/owasp-amass/open-asset-model"
)

// Known services of cloud resources. Others are added as they are collected.
const (
	CloudServiceS3        = "s3"         // Amazon S3 bucket
	CloudServiceGCS       = "gcs"        // Google Cloud Storage bucket
	CloudServiceAzureBlob = "azure-blob" // Azure Blob Storage container
)

// CloudResource represents a resource addressed by name at a cloud provider,
// rather than a service listening on a host port: an object-storage bucket,
// and equally a function URL, a container registry, a queue or a key vault.
// Service says which kind it is. The same resource may be reached through
// several host names; its identity is the service and its name there, not any
// one endpoint. A resource that does not exist at the provider (Exists is
// false) while a name still points at it can be claimed by anyone.
//
// It should support relationships such as the following:
// - Provider (the cloud Organization that operates the service)
// - Host (the FQDN addressing it, via the FQDN "cloud_resource" relation)
type CloudResource struct {
	ID       string `json:"unique_id"` // "<service>:<name>", e.g. "s3:example-public"
	Name     string `json:"name"`      // the resource's name at the service
	Provider string `json:"provider"`  // e.g. "Amazon Web Services", "Google Cloud", "Microsoft Azure"
	Service  string `json:"service"`   // the provider's service, such as CloudServiceS3
	Exists   bool   `json:"exists"`    // found at the provider; false means claimable
	Public   bool   `json:"public"`    // anyone may read or list it
}

// Key implements the Asset interface.
func (c CloudResource) Key() string {
	return c.ID
}

// AssetType implements the Asset interface.
func (c CloudResource) AssetType() model.AssetType {
	return model.CloudResource
}

// JSON implements the Asset interface.
func (c CloudResource) JSON() ([]byte, error) {
	return json.Marshal(c)
}
