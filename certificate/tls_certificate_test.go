// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package certificate

import (
	"strings"
	"testing"

	model "github.com/owasp-amass/open-asset-model"
)

func TestTLSCertificateKey(t *testing.T) {
	cert := TLSCertificate{SerialNumber: "01", IssuerCommonName: "Acme Issuing CA", AuthorityKeyID: "AA:01",
		SubjectKeyID: "BB:02"}

	if got, want := cert.Key(), "01|acme issuing ca|aa:01|bb:02"; got != want {
		t.Errorf("TLSCertificate.Key() = %v, want %v", got, want)
	}

	other := cert
	other.IssuerCommonName = "Other Issuing CA"
	if other.Key() == cert.Key() {
		t.Error("certificates of two issuers with one serial number share a key")
	}
}

func TestTLSCertificateAssetType(t *testing.T) {
	var _ model.Asset = TLSCertificate{}       // Verify proper implementation of the Asset interface
	var _ model.Asset = (*TLSCertificate)(nil) // Verify the pointer properly implements the  Asset interface.

	cert := TLSCertificate{}
	want := model.TLSCertificate

	if got := cert.AssetType(); got != want {
		t.Errorf("TLSCertificate.AssetType() = %v, want %v", got, want)
	}
}

func TestTLSCertificateJSON(t *testing.T) {
	cert := TLSCertificate{
		SubjectCommonName: "www.example.org",
		IssuerCommonName:  "DigiCert TLS RSA SHA256 2020 CA1",
		NotBefore:         "2006-01-02T15:04:05Z07:00",
		NotAfter:          "2006-01-02T15:04:05Z07:00",
	}

	// test AssetType method
	if cert.AssetType() != model.TLSCertificate {
		t.Errorf("Expected asset type %s, but got %s", model.TLSCertificate, cert.AssetType())
	}

	// test JSON method
	expectedJSON := `{"version":"","serial_number":"","subject_common_name":"www.example.org","issuer_common_name":"DigiCert TLS RSA SHA256 2020 CA1","not_before":"2006-01-02T15:04:05Z07:00","not_after":"2006-01-02T15:04:05Z07:00","signature_algorithm":"","public_key_algorithm":"","is_ca":false}`
	json, err := cert.JSON()
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if string(json) != expectedJSON {
		t.Errorf("Expected JSON %s, but got %s", expectedJSON, string(json))
	}
}

func TestTLSCertificatePublicKeyBits(t *testing.T) {
	data, err := TLSCertificate{SerialNumber: "1", PublicKeyBits: 2048}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if want := `"public_key_bits":2048`; !strings.Contains(string(data), want) {
		t.Errorf("JSON %s lacks %s", data, want)
	}
}
