// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package certificate

import (
	"encoding/json"
	"strings"

	model "github.com/owasp-amass/open-asset-model"
)

const (
	KeyUsageDigitalSignature  string = "Digital Signature"
	KeyUsageContentCommitment string = "Content Commitment"
	KeyUsageKeyEncipherment   string = "Key Encipherment"
	KeyUsageDataEncipherment  string = "Data Encipherment"
	KeyUsageKeyAgreement      string = "Key Agreement"
	KeyUsageCertSign          string = "Certificate Sign"
	KeyUsageCRLSign           string = "CRL Sign"
	KeyUsageEncipherOnly      string = "Encipher Only"
	KeyUsageDecipherOnly      string = "Decipher Only"

	ExtKeyUsageAny                            string = "Any Usage"
	ExtKeyUsageServerAuth                     string = "TLS Server Authentication"
	ExtKeyUsageClientAuth                     string = "TLS Client Authentication"
	ExtKeyUsageCodeSigning                    string = "Code Signing"
	ExtKeyUsageEmailProtection                string = "E-mail Protection"
	ExtKeyUsageIPSECEndSystem                 string = "IPSec End System"
	ExtKeyUsageIPSECTunnel                    string = "IPSec Tunnel"
	ExtKeyUsageIPSECUser                      string = "IPSec User"
	ExtKeyUsageTimeStamping                   string = "Trusted Timestamping"
	ExtKeyUsageOCSPSigning                    string = "OCSP Signing"
	ExtKeyUsageMicrosoftServerGatedCrypto     string = "Microsoft Server Gated Crypto"
	ExtKeyUsageNetscapeServerGatedCrypto      string = "Netscape Server Gated Crypto"
	ExtKeyUsageMicrosoftCommercialCodeSigning string = "Microsoft Commercial Code Signing"
	ExtKeyUsageMicrosoftKernelCodeSigning     string = "Microsoft Kernel Code Signing"
	// ExtKeyUsageBIMI marks a mark certificate (a Verified or Common Mark
	// Certificate) for Brand Indicators for Message Identification, OID
	// 1.3.6.1.5.5.7.3.31.
	ExtKeyUsageBIMI string = "Brand Indicator for Message Identification"
)

// TLSCertificate represents a TLS Certificate asset.
type TLSCertificate struct {
	Version               string   `json:"version"`
	SerialNumber          string   `json:"serial_number"`
	SubjectCommonName     string   `json:"subject_common_name"`
	IssuerCommonName      string   `json:"issuer_common_name"`
	NotBefore             string   `json:"not_before"`
	NotAfter              string   `json:"not_after"`
	KeyUsage              []string `json:"key_usage,omitempty"`
	ExtKeyUsage           []string `json:"ext_key_usage,omitempty"`
	SignatureAlgorithm    string   `json:"signature_algorithm"`
	PublicKeyAlgorithm    string   `json:"public_key_algorithm"`
	IsCA                  bool     `json:"is_ca"`
	CRLDistributionPoints []string `json:"crl_distribution_points,omitempty"`
	SubjectKeyID          string   `json:"subject_key_id,omitempty"`
	AuthorityKeyID        string   `json:"authority_key_id,omitempty"`
	// PublicKeySHA256 is the lower-case hex SHA-256 of the certificate's DER
	// SubjectPublicKeyInfo. Two certificates with the same value carry the
	// same public key, and so the same key pair, whatever their serial or key
	// identifiers: a durable signal that one operator holds both.
	PublicKeySHA256 string `json:"public_key_sha256,omitempty"`
	// PublicKeyBits is the size of the certificate's public key in bits:
	// the RSA modulus length, or the elliptic curve's size (256 for P-256,
	// 255 for Ed25519). Zero when unknown.
	PublicKeyBits int `json:"public_key_bits,omitempty"`
}

// Key implements the Asset interface. A serial number is unique only among
// the certificates of one issuer (RFC 5280, section 4.1.2.2), and self-signed
// certificates often use 0 or 1, so the key is the serial number with the
// issuer's common name, the issuer's key identifier and the certificate's own.
func (t TLSCertificate) Key() string {
	return strings.Join([]string{t.SerialNumber, strings.ToLower(t.IssuerCommonName),
		strings.ToLower(t.AuthorityKeyID), strings.ToLower(t.SubjectKeyID)}, "|")
}

// AssetType implements the Asset interface.
func (t TLSCertificate) AssetType() model.AssetType {
	return model.TLSCertificate
}

// JSON implements the Asset interface.
func (t TLSCertificate) JSON() ([]byte, error) {
	return json.Marshal(t)
}
