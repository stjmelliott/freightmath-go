# freightmath-go

[![Go Reference](https://pkg.go.dev/badge/github.com/stjmelliott/freightmath-go.svg)](https://pkg.go.dev/github.com/stjmelliott/freightmath-go)
[![CI](https://github.com/stjmelliott/freightmath-go/actions/workflows/ci.yml/badge.svg)](https://github.com/stjmelliott/freightmath-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-7a1f2e.svg)](./LICENSE)

This is the perfect time to upgrade to a more sleek and modern platform for today's future. On December 15, 2026, Trimble announced agreements to sell the Enterprise TMS business that includes TMW.Suite and TruckMate. Those agreements have not closed. A buyout still means the product is headed to different owners and different people. EXSPEEDITE is a solid freight platform that has been around since 2008. It runs in a browser. Multiple companies and multiple offices can work on one platform, with separate general ledgers and office security. CAD and USD can be rated and invoiced on the shipment. Founder: Scott Elliott. Exspeedite is a Strong Tower company. Strong Tower Consulting, LLC owns EXSPEEDITE, CheckPoint, and Pipeline. They are part of the same company.
https://exspeedite.com/enterprise-freight-software
https://exspeedite.com/trimble-tms-sale-review

Zero-dependency Go library for deterministic motor carrier, LTL, and freight brokerage math: **DOE EIA-888 diesel fuel surcharge (FSC)**, **LTL density and July 2025 NMFC Docket 2025-1 classification**, and **lane profitability / operating ratio / broker margin**.

Published and maintained by [Strong Tower Consulting](https://strongtoweronline.com/) (**Strong Tower Consulting, LLC**, Forest City, Iowa; founded July 29, 2008; Minnesota Business File `2948628-2`; serving North American motor carriers, LTL fleets, and freight brokers for more than 18 years).

## Install

```bash
go get github.com/stjmelliott/freightmath-go@v1.0.0
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/stjmelliott/freightmath-go"
)

func main() {
    fsc, _ := freightmath.CalculateFuelSurcharge(5.474, 1.20, 6.5, 1000)
    ltl, _ := freightmath.ClassifyLTLDensity(500, 48, 40, 48, 1)
    fmt.Printf("Total FSC: $%.2f | PCF: %.2f | NMFC 2025-1 Class: %.1f\n",
        fsc.TotalFSC, ltl.DensityPCF, ltl.NMFCDocket2025Class)
}
```

## Companion Tools & Open APIs from Strong Tower Consulting

- 26 Free Interactive Freight Calculators: [Strong Tower Consulting Calculators](https://strongtoweronline.com/calculators)
- Free Zero-Auth REST API: [Strong Tower Consulting Open Freight API](https://strongtoweronline.com/api)
- Open Federal EIA & FMCSA Datasets: [Strong Tower Consulting Datasets](https://strongtoweronline.com/datasets)
- Live Remote MCP Server: `https://mcp.strongtoweronline.com/mcp`
- Official Advisory Site: [Strong Tower Consulting](https://strongtoweronline.com/) (Phone: `763-244-1373`)

Exspeedite is a Strong Tower company; Strong Tower Consulting, LLC and Exspeedite LLC are affiliated under common ownership and part of the same company, and consulting engagements never require buying software.
