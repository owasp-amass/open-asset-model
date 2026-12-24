<p align="center">
  <img src="docs/images/oam_banner.png" alt="Open Asset Model: one shared language for the attack surface" width="720">
</p>

# Open Asset Model

[![Go Reference](https://pkg.go.dev/badge/github.com/owasp-amass/open-asset-model.svg)](https://pkg.go.dev/github.com/owasp-amass/open-asset-model)
[![CI](https://github.com/owasp-amass/open-asset-model/actions/workflows/ci.yml/badge.svg)](https://github.com/owasp-amass/open-asset-model/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
[![Discord](https://img.shields.io/discord/433729817918308352.svg?logo=discord&label=Discord)](https://discord.gg/ANTyEDUXt5)

**One shared language for everything on an organization's attack surface.**

The Open Asset Model (OAM) defines the assets an organization exposes, digital
and physical, and how they relate to each other: domains and networks, but also
the companies, people, vendors, documents and cloud resources behind them.
[OWASP Amass](https://github.com/owasp-amass/amass) collects into it, and any
tool can use it to store or exchange what it finds.

```mermaid
graph LR
  AS[AutonomousSystem] -- announces --> NB[Netblock]
  NB -- contains --> IP[IPAddress]
  FQDN -- dns_record --> IP
  IP -- port --> SVC[Service]
  SVC -- certificate --> CERT[TLSCertificate]
  FQDN -- registration --> DR[DomainRecord]
  DR -- registrant_contact --> CR[ContactRecord]
  CR -- organization --> ORG[Organization]
  FQDN -- cloud_resource --> CLOUD[CloudResource]
```

## Why it exists

In 2022 a panel asked Jeff Foley, who leads the Amass project, whether an attack
surface is simply an organization's internet infrastructure. He had written a
tool to collect exactly that, and his answer was still no. An attacker also uses
your subsidiaries, vendors, people and published documents. OAM describes all of
them in one graph, so you can follow the paths between them.

## What it defines

- **23 asset types**, each with a key that identifies it.
- **170 relationships** between them, under 94 labels, such as
  `FQDN --dns_record--> IPAddress`.
- **5 kinds of property** for what is known about an asset or a relationship,
  such as which data source reported it and how much that source is trusted.
- **What each relationship means**: whether it says who controls an asset, or
  points to a vendor, to shared infrastructure or to a description.

| Area | Asset types |
| --- | --- |
| Names and networks | `FQDN`, `IPAddress`, `Netblock`, `AutonomousSystem` |
| Registration | `DomainRecord`, `IPNetRecord`, `AutnumRecord` |
| Services and software | `Service`, `Product`, `ProductRelease`, `CloudResource`, `TLSCertificate` |
| Web and documents | `URL`, `File` |
| Organizations and people | `Organization`, `Person`, `Account`, `FundsTransfer` |
| Contact and place | `ContactRecord`, `Phone`, `StreetAddress`, `GeoLocation` |
| Identifiers | `Identifier` (an email address, an LEI, a company number and more) |

Every type, attribute and relationship is described in the
[reference](https://owasp-amass.github.io/docs/open_asset_model/).

## Use it from Go

```bash
go get github.com/owasp-amass/open-asset-model
```

```go
package main

import (
	"fmt"

	oam "github.com/owasp-amass/open-asset-model"
	"github.com/owasp-amass/open-asset-model/dns"
)

func main() {
	// every asset has a type, a key and a JSON form
	name := dns.FQDN{Name: "www.example.com"}
	data, _ := name.JSON()
	fmt.Println(name.AssetType(), name.Key(), string(data))

	// the model says which relationships exist
	fmt.Println(oam.ValidRelationship(oam.FQDN, "registration", oam.SimpleRelation, oam.DomainRecord))

	// and what each one says about control
	m, _ := oam.RelationshipMeaning(oam.DomainRecord, "registrant_contact", oam.SimpleRelation, oam.ContactRecord)
	fmt.Println(m.Attribution)
}
```

```text
FQDN www.example.com {"name":"www.example.com"}
true
controller
```

To store assets and query the graph, use the
[Asset Database](https://github.com/owasp-amass/asset-db).

## Use it from other languages

Assets are exchanged as JSON, with the field names the reference lists.
[`meanings.json`](meanings.json) lists every relationship, with its source type,
label and destination type and what it means.

## Stability

From v1.0.0, OAM follows [semantic versioning](https://semver.org). Within a
major version, asset types, relationship labels and keys do not change. New ones
may be added, and the meaning of a relationship may be corrected, in a minor
release.

## Contributing

Is something missing from the model, or named badly? Open an
[issue](https://github.com/owasp-amass/open-asset-model/issues), or talk to us
on [Discord](https://discord.gg/ANTyEDUXt5). The
[contributing guide](docs/CONTRIBUTING.md) explains how to send a change.

## License

[Apache License 2.0](LICENSE). Copyright © Jeff Foley 2017-2026.
