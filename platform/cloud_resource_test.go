// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"testing"

	model "github.com/owasp-amass/open-asset-model"
)

func TestCloudResourceKey(t *testing.T) {
	want := "s3:example-public"
	c := CloudResource{ID: want, Name: "example-public"}

	if got := c.Key(); got != want {
		t.Errorf("CloudResource.Key() = %v, want %v", got, want)
	}
}

func TestCloudResourceAssetType(t *testing.T) {
	var _ model.Asset = CloudResource{}       // Verify proper implementation of the Asset interface
	var _ model.Asset = (*CloudResource)(nil) // Verify the pointer properly implements the Asset interface

	c := CloudResource{}
	want := model.CloudResource

	if got := c.AssetType(); got != want {
		t.Errorf("CloudResource.AssetType() = %v, want %v", got, want)
	}
}

func TestCloudResourceJSON(t *testing.T) {
	c := CloudResource{
		ID:       "s3:example-public",
		Name:     "example-public",
		Provider: "Amazon Web Services",
		Service:  CloudServiceS3,
		Exists:   true,
		Public:   true,
	}

	if c.AssetType() != model.CloudResource {
		t.Errorf("Expected asset type %s, but got %s", model.CloudResource, c.AssetType())
	}

	expectedJSON := `{"unique_id":"s3:example-public","name":"example-public","provider":"Amazon Web Services","service":"s3","exists":true,"public":true}`
	j, err := c.JSON()
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if string(j) != expectedJSON {
		t.Errorf("Expected JSON %s, but got %s", expectedJSON, string(j))
	}
}
