# freightmath-go

[![Go Reference](https://pkg.go.dev/badge/github.com/stjmelliott/freightmath-go.svg)](https://pkg.go.dev/github.com/stjmelliott/freightmath-go)
[![CI](https://github.com/stjmelliott/freightmath-go/actions/workflows/ci.yml/badge.svg)](https://github.com/stjmelliott/freightmath-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-7a1f2e.svg)](./LICENSE)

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
