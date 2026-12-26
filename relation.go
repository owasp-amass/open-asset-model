// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package open_asset_model

import (
	"strings"
)

type Relation interface {
	Label() string
	RelationType() RelationType
	JSON() ([]byte, error)
}

type RelationType string

const (
	BasicDNSRelation RelationType = "BasicDNSRelation"
	PortRelation     RelationType = "PortRelation"
	PrefDNSRelation  RelationType = "PrefDNSRelation"
	SimpleRelation   RelationType = "SimpleRelation"
	SRVDNSRelation   RelationType = "SRVDNSRelation"
)

var RelationList = []RelationType{
	BasicDNSRelation, PortRelation, PrefDNSRelation, SimpleRelation, SRVDNSRelation,
}

var accountRels = map[string]map[RelationType][]AssetType{
	"id":   {SimpleRelation: {Identifier}},
	"user": {SimpleRelation: {Person, Organization}},
	// The assets a bug-bounty program's scope lists.
	"in_scope": {SimpleRelation: {FQDN, Netblock, URL}},
	// A package registry namespace's published packages, and the domain the
	// namespace or code-host organization is tied to: the domain a Maven
	// groupId names, the domain of the email addresses that maintain an npm
	// namespace, or the domain a code-host organization names as its website.
	"package":          {SimpleRelation: {Product}},
	"namespace_domain": {SimpleRelation: {FQDN}},
	// A code-host organization's repositories (their pages), the websites it
	// and its repositories name, and the users it lists as its members.
	"repository": {SimpleRelation: {URL}},
	"website":    {SimpleRelation: {URL}},
	"member":     {SimpleRelation: {Account}},
	// The account's own page on its platform: a profile, or a bug-bounty
	// program's page.
	"profile_page": {SimpleRelation: {URL}},
	// Another holder of the account's handle: an email address, another
	// account, or a registered domain the handle is the name of. A shared
	// handle is a lead, not proof that the same subject holds both.
	"shares_username": {SimpleRelation: {Account, FQDN, Identifier}},
	// Contact information published for the account: the maintainers of a
	// package namespace, a bug-bounty program's website, or the business
	// name and domain an ad system's sellers.json lists for a seller account.
	"contact": {SimpleRelation: {ContactRecord}},
}

var autnumRecordRels = map[string]map[RelationType][]AssetType{
	"whois_server":       {SimpleRelation: {FQDN}},
	"registrant_contact": {SimpleRelation: {ContactRecord}},
	"admin_contact":      {SimpleRelation: {ContactRecord}},
	"abuse_contact":      {SimpleRelation: {ContactRecord}},
	"technical_contact":  {SimpleRelation: {ContactRecord}},
	"rdap_url":           {SimpleRelation: {URL}},
}

var autonomousSystemRels = map[string]map[RelationType][]AssetType{
	"announces":    {SimpleRelation: {Netblock}},
	"registration": {SimpleRelation: {AutnumRecord}},
	// The operator record the network keeps about itself in an
	// interconnection database (PeeringDB): the organization running it, its
	// website and address.
	"contact": {SimpleRelation: {ContactRecord}},
	// A facility (a data centre or colocation site) the network is present
	// at, as an interconnection database lists it: the facility's record,
	// with its address and position and the organization operating it.
	"facility": {SimpleRelation: {ContactRecord}},
}

var cloudResourceRels = map[string]map[RelationType][]AssetType{
	// The cloud provider that operates the resource, as a netblock's and a
	// service's provider.
	"provider": {SimpleRelation: {Organization}},
}

var contactRecordRels = map[string]map[RelationType][]AssetType{
	"fqdn":           {SimpleRelation: {FQDN}},
	"id":             {SimpleRelation: {Identifier}},
	"person":         {SimpleRelation: {Person}},
	"organization":   {SimpleRelation: {Organization}},
	"street_address": {SimpleRelation: {StreetAddress}},
	"phone":          {SimpleRelation: {Phone}},
	"url":            {SimpleRelation: {URL}},
}

var domainRecordRels = map[string]map[RelationType][]AssetType{
	"name_server":        {SimpleRelation: {FQDN}},
	"whois_server":       {SimpleRelation: {FQDN}},
	"registrar_contact":  {SimpleRelation: {ContactRecord}},
	"registrant_contact": {SimpleRelation: {ContactRecord}},
	"admin_contact":      {SimpleRelation: {ContactRecord}},
	"technical_contact":  {SimpleRelation: {ContactRecord}},
	"billing_contact":    {SimpleRelation: {ContactRecord}},
	"rdap_url":           {SimpleRelation: {URL}},
}

var fileRels = map[string]map[RelationType][]AssetType{
	// A credential or cloud identifier found in what the asset published
	// (an exposed secret, an AWS access key ID or account ID).
	"discloses": {SimpleRelation: {Identifier}},
	// What the document mentions in its content: names, addresses, ranges,
	// links, identifiers (email addresses), phone numbers, people,
	// organizations, places and embedded files, and the accounts its metadata
	// shows (a user directory named in a file path). A ContactRecord is used
	// only for a block of contact details the document holds, such as a
	// signature.
	// Where the file was retrieved is the URL "file" relation (and the
	// File's key), not a relation of the File.
	"contains": {SimpleRelation: {
		Account, ContactRecord, FQDN, File, GeoLocation, Identifier, IPAddress, Netblock, Organization, Person,
		Phone, StreetAddress, URL,
	}},
	// Who made the document, as its metadata names them (author, last
	// modified by): a stronger claim than being mentioned in it.
	"author": {SimpleRelation: {Organization, Person}},
	// The software that produced the document, as its metadata names it.
	"created_with": {SimpleRelation: {Product, ProductRelease}},
	// The file's content hash as a shared Identifier (id_type file_sha256), so
	// the same document found at several URLs, or published by several
	// parties, is one hop apart, mirroring the Service and URL fingerprint
	// relations.
	"fingerprint": {SimpleRelation: {Identifier}},
}

var fqdnRels = map[string]map[RelationType][]AssetType{
	// A credential or cloud identifier found in what the asset published
	// (an exposed secret, an AWS access key ID or account ID).
	"discloses": {SimpleRelation: {Identifier}},
	"port":      {PortRelation: {Service}},
	"dns_record": {
		BasicDNSRelation: {FQDN, IPAddress, Identifier},
		PrefDNSRelation:  {FQDN},
		SRVDNSRelation:   {FQDN},
	},
	"node":         {SimpleRelation: {FQDN}},
	"registration": {SimpleRelation: {DomainRecord}},
	"verified_for": {SimpleRelation: {Organization, Service}},
	// A domain's published mail policy names other domains: its SPF record
	// authorizes a domain's senders (include:/redirect=), and its DMARC record
	// has reports sent to a domain (rua/ruf mailto). The raw policy stays in the
	// TXT record; these edges make the references pivotable. An SPF record's
	// ip4:/ip6: terms authorize address ranges and single addresses.
	"spf_authorizes": {SimpleRelation: {FQDN, Netblock, IPAddress}},
	"reports_to":     {SimpleRelation: {FQDN}},
	// The zone administrator's mailbox from the domain's SOA record (RNAME),
	// as an email Identifier.
	"soa_rname": {SimpleRelation: {Identifier}},
	// An account identifier the domain publishes, as an Identifier whose type
	// says which: its identity tenant (an Entra tenant GUID or an Okta org), a
	// site-verification token, the ACME account its CAA policy binds issuance
	// to, or its customer account at a mail or DMARC reporting service named
	// in a CNAME, SPF or DMARC record. Domains that name one account were set
	// up by its holder.
	"account_id": {SimpleRelation: {Identifier}},
	// The host the domain's users sign in at (a federation server, or an
	// identity provider's tenant host such as an Okta or Auth0 name), and a
	// certificate the host's federation metadata names for signing tokens.
	"identity_provider":   {SimpleRelation: {FQDN}},
	"signing_certificate": {SimpleRelation: {TLSCertificate}},
	// A named resource at a cloud provider this name addresses, such as an
	// object-storage bucket (an S3, GCS or Azure Blob host), so a controlled
	// name and the resource it reaches are one hop apart.
	"cloud_resource": {SimpleRelation: {CloudResource}},
}

var fundsTransferRels = map[string]map[RelationType][]AssetType{
	"id":          {SimpleRelation: {Identifier}},
	"sender":      {SimpleRelation: {Account}},
	"recipient":   {SimpleRelation: {Account}},
	"third_party": {SimpleRelation: {Organization}},
}

var identifierRels = map[string]map[RelationType][]AssetType{
	// The account the identifier belongs to, such as the cloud account of an
	// access key ID. The destination's id_type says which kind of account.
	"account_id":          {SimpleRelation: {Identifier}},
	"registration_agency": {SimpleRelation: {ContactRecord}},
	"issuing_authority":   {SimpleRelation: {ContactRecord}},
	"issuing_agent":       {SimpleRelation: {ContactRecord}},
}

var ipRels = map[string]map[RelationType][]AssetType{
	"port":       {PortRelation: {Service}},
	"ptr_record": {SimpleRelation: {FQDN}},
	// Where a geolocation source places the address. Such positions are often
	// approximate (a city or a provider's registered office), which the
	// GeoLocation's uncertainty records.
	"geolocation": {SimpleRelation: {GeoLocation}},
}

var ipnetRecordRels = map[string]map[RelationType][]AssetType{
	"whois_server":       {SimpleRelation: {FQDN}},
	"registrant_contact": {SimpleRelation: {ContactRecord}},
	"admin_contact":      {SimpleRelation: {ContactRecord}},
	"abuse_contact":      {SimpleRelation: {ContactRecord}},
	"technical_contact":  {SimpleRelation: {ContactRecord}},
	"rdap_url":           {SimpleRelation: {URL}},
}

var streetAddressRels = map[string]map[RelationType][]AssetType{
	"id": {SimpleRelation: {Identifier}},
	// The point the street address is at, from a geocoder or a source that
	// gives both.
	"geolocation": {SimpleRelation: {GeoLocation}},
}

// A GeoLocation is a position others point to; it has no outgoing relations.
var geoLocationRels = map[string]map[RelationType][]AssetType{}

var netblockRels = map[string]map[RelationType][]AssetType{
	"contains":     {SimpleRelation: {IPAddress}},
	"provider":     {SimpleRelation: {Organization}},
	"registration": {SimpleRelation: {IPNetRecord}},
	// The maintainer of the netblock's routing registry (IRR) route object,
	// the origin autonomous system that route object names, and each
	// autonomous system a valid RPKI ROA authorizes to announce it.
	"irr_maintainer": {SimpleRelation: {Identifier}},
	"irr_origin":     {SimpleRelation: {AutonomousSystem}},
	"rpki_origin":    {SimpleRelation: {AutonomousSystem}},
}

var orgRels = map[string]map[RelationType][]AssetType{
	"id":            {SimpleRelation: {Identifier}},
	"legal_address": {SimpleRelation: {StreetAddress}},
	"hq_address":    {SimpleRelation: {StreetAddress}},
	// Where the organization's headquarters are, when a source gives the
	// position without a street address (a knowledge base's coordinates).
	"hq_location":    {SimpleRelation: {GeoLocation}},
	"street_address": {SimpleRelation: {StreetAddress}},
	"subsidiary":     {SimpleRelation: {Organization}},
	"org_unit":       {SimpleRelation: {Organization}},
	// A separate organization with a lasting tie to this one and no control
	// either way, such as a university's foundation.
	"affiliate":            {SimpleRelation: {Organization}},
	"account":              {SimpleRelation: {Account}},
	"member":               {SimpleRelation: {Person}},
	"website":              {SimpleRelation: {URL}},
	"social_media_profile": {SimpleRelation: {URL}},
	"funding_source":       {SimpleRelation: {Person, Organization}},
}

var personRels = map[string]map[RelationType][]AssetType{
	"id":             {SimpleRelation: {Identifier}},
	"street_address": {SimpleRelation: {StreetAddress}},
	"phone":          {SimpleRelation: {Phone}},
	"account":        {SimpleRelation: {Account}},
}

var phoneRels = map[string]map[RelationType][]AssetType{
	"account": {SimpleRelation: {Account}},
	"contact": {SimpleRelation: {ContactRecord}},
}

var productRels = map[string]map[RelationType][]AssetType{
	"id":           {SimpleRelation: {Identifier}},
	"manufacturer": {SimpleRelation: {Organization}},
	"website":      {SimpleRelation: {URL}},
	"release":      {SimpleRelation: {ProductRelease}},
}

var productReleaseRels = map[string]map[RelationType][]AssetType{
	"id":      {SimpleRelation: {Identifier}},
	"website": {SimpleRelation: {URL}},
}

var serviceRels = map[string]map[RelationType][]AssetType{
	// A credential or cloud identifier found in what the asset published
	// (an exposed secret, an AWS access key ID or account ID).
	"discloses":   {SimpleRelation: {Identifier}},
	"provider":    {SimpleRelation: {Organization}},
	"certificate": {SimpleRelation: {TLSCertificate}},
	// A fingerprint of what the service served (favicon hash, JARM, page title,
	// content hash, analytics identifier, SSH host key) as a shared Identifier,
	// so services and hosts carrying the same value are one hop apart and can be
	// pivoted on in the graph. The Identifier's id_type names the fingerprint.
	"fingerprint":      {SimpleRelation: {Identifier}},
	"terms_of_service": {SimpleRelation: {File, URL}},
	"product_used":     {SimpleRelation: {Product, ProductRelease}},
	// The Tor onion service address the service advertises for itself in its
	// Onion-Location response header: the same site, reachable over Tor.
	"onion_location": {SimpleRelation: {URL}},
	// Hosts the service's response headers name. content_source: a host its
	// Content-Security-Policy lets it load scripts, frames, connections or
	// other content from. allowed_origin: an origin its CORS
	// Access-Control-Allow-Origin or CSP frame-ancestors lets call or embed
	// it. reports_to: where it sends CSP, NEL and other browser reports.
	"content_source": {SimpleRelation: {FQDN}},
	"allowed_origin": {SimpleRelation: {FQDN}},
	"reports_to":     {SimpleRelation: {URL}},
	// Where the service sends a client instead of answering: the target of
	// its 3xx redirect (the Location response header).
	"redirects_to": {SimpleRelation: {URL}},
	// Names the service gives for itself in its own protocol, such as the
	// target information of an NTLM challenge. hostname: the DNS name of
	// the host it runs on. domain: the DNS domain the host belongs to,
	// or the forest that domain is in.
	"hostname": {SimpleRelation: {FQDN}},
	"domain":   {SimpleRelation: {FQDN}},
}

var tlscertRels = map[string]map[RelationType][]AssetType{
	"common_name":             {SimpleRelation: {FQDN}},
	"subject_contact":         {SimpleRelation: {ContactRecord}},
	"issuer_contact":          {SimpleRelation: {ContactRecord}},
	"san_dns_name":            {SimpleRelation: {FQDN}},
	"san_email_address":       {SimpleRelation: {Identifier}},
	"san_ip_address":          {SimpleRelation: {IPAddress}},
	"san_url":                 {SimpleRelation: {URL}},
	"issuing_certificate":     {SimpleRelation: {TLSCertificate}},
	"issuing_certificate_url": {SimpleRelation: {URL}},
	"ocsp_server":             {SimpleRelation: {URL}},
	"certificate_authority":   {SimpleRelation: {Organization}},
}

var urlRels = map[string]map[RelationType][]AssetType{
	// A credential or cloud identifier found in what the asset published
	// (an exposed secret, an AWS access key ID or account ID).
	"discloses":  {SimpleRelation: {Identifier}},
	"domain":     {SimpleRelation: {FQDN}},
	"ip_address": {SimpleRelation: {IPAddress}},
	"port":       {PortRelation: {Service}},
	"file":       {SimpleRelation: {File}},
	// A fingerprint (e.g. an analytics identifier) of the page at this URL, as a
	// shared Identifier, mirroring the service fingerprint relation.
	"fingerprint": {SimpleRelation: {Identifier}},
	// Contact information the page or file at this URL publishes, such as
	// the contacts a security.txt file lists or the owner domain and contact
	// an ads.txt file names.
	"contact": {SimpleRelation: {ContactRecord}},
	// What a site's crawler files name. sitemap: a sitemap the robots.txt at
	// this URL names, or one the sitemap index at this URL lists. page: a page
	// the sitemap at this URL lists. disallowed: a path the robots.txt at this
	// URL asks crawlers not to visit, as a URL on the same origin.
	"sitemap":    {SimpleRelation: {URL}},
	"page":       {SimpleRelation: {URL}},
	"disallowed": {SimpleRelation: {URL}},
	// A domain the cross-domain policy file at this URL (crossdomain.xml,
	// clientaccesspolicy.xml) lets load the site's content, mirroring the
	// service allowed_origin relation.
	"allowed_origin": {SimpleRelation: {FQDN}},
	// A host the well-known file at this URL delegates a service to, such as
	// the Matrix homeserver a domain's /.well-known/matrix files name.
	"delegate": {SimpleRelation: {FQDN}},
	// A site the Digital Asset Links file at this URL lets share the host's
	// saved sign-in credentials (delegate_permission/common.get_login_creds).
	"shares_credentials": {SimpleRelation: {FQDN}},
	// Where the page at this URL sends a client instead of answering: the
	// target of its 3xx redirect (the Location response header), mirroring
	// the service redirects_to relation.
	"redirects_to": {SimpleRelation: {URL}},
	// A third party the page at this URL names as processing data on the
	// publisher's behalf: a vendor its subprocessor list names, or a service
	// its status page shows as a third-party component.
	"subprocessor": {SimpleRelation: {Organization}},
}

// GetAssetOutgoingRelations returns the relation types allowed to be used
// when the subject is the asset type provided in the parameter.
// Providing an invalid subject causes a return value of nil.
func GetAssetOutgoingRelations(subject AssetType) []string {
	relations := assetTypeRelations(subject)
	if relations == nil {
		return nil
	}

	var rtypes []string
	for k := range relations {
		rtypes = append(rtypes, k)
	}
	return rtypes
}

// GetTransformAssetTypes returns the asset types allowed to be assigned
// when the subject is the asset type provided in the parameter, along
// with the provided label and RelationType.
// Providing an invalid subject causes a return value of nil.
func GetTransformAssetTypes(subject AssetType, label string, rtype RelationType) []AssetType {
	relations := assetTypeRelations(subject)
	if relations == nil {
		return nil
	}

	var results []AssetType
	label = strings.ToLower(label)
	m := make(map[AssetType]struct{})
	for r, atypes := range relations[label] {
		if r != rtype {
			continue
		}
		for _, t := range atypes {
			if _, found := m[t]; !found {
				m[t] = struct{}{}
				results = append(results, t)
			}
		}
	}
	return results
}

func assetTypeRelations(atype AssetType) map[string]map[RelationType][]AssetType {
	var relations map[string]map[RelationType][]AssetType

	switch atype {
	case Account:
		relations = accountRels
	case AutnumRecord:
		relations = autnumRecordRels
	case AutonomousSystem:
		relations = autonomousSystemRels
	case CloudResource:
		relations = cloudResourceRels
	case ContactRecord:
		relations = contactRecordRels
	case DomainRecord:
		relations = domainRecordRels
	case File:
		relations = fileRels
	case FQDN:
		relations = fqdnRels
	case FundsTransfer:
		relations = fundsTransferRels
	case GeoLocation:
		relations = geoLocationRels
	case Identifier:
		relations = identifierRels
	case IPAddress:
		relations = ipRels
	case IPNetRecord:
		relations = ipnetRecordRels
	case Netblock:
		relations = netblockRels
	case Organization:
		relations = orgRels
	case Person:
		relations = personRels
	case Phone:
		relations = phoneRels
	case Product:
		relations = productRels
	case ProductRelease:
		relations = productReleaseRels
	case Service:
		relations = serviceRels
	case StreetAddress:
		relations = streetAddressRels
	case TLSCertificate:
		relations = tlscertRels
	case URL:
		relations = urlRels
	default:
		return nil
	}

	return relations
}

// ValidRelationship returns true if the relation is valid in the taxonomy
// when outgoing from the source asset type to the destination asset type.
func ValidRelationship(src AssetType, label string, rtype RelationType, destination AssetType) bool {
	atypes := GetTransformAssetTypes(src, label, rtype)
	if atypes == nil {
		return false
	}

	for _, atype := range atypes {
		if atype == destination {
			return true
		}
	}
	return false
}
