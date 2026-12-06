package freightmath

import (
	"errors"
	"math"
)

// FuelSurchargeResult holds deterministic DOE diesel fuel surcharge outputs.
type FuelSurchargeResult struct {
	DieselPricePerGal float64 `json:"diesel_price_per_gal"`
	BasePegPerGal     float64 `json:"base_peg_per_gal"`
	FleetMPG          float64 `json:"fleet_mpg"`
	Miles             float64 `json:"miles"`
	FSCPerMile        float64 `json:"fsc_per_mile"`
	TotalFSC          float64 `json:"total_fsc"`
}

// LTLDensityResult holds PCF density and both 18-tier and NMFC Docket 2025-1 classes.
type LTLDensityResult struct {
	TotalWeightLbs        float64 `json:"total_weight_lbs"`
	TotalCubicFeet        float64 `json:"total_cubic_feet"`
	DensityPCF            float64 `json:"density_pcf"`
	Standard18TierClass   float64 `json:"standard_18_tier_class"`
	NMFCDocket2025Class   float64 `json:"nmfc_docket_2025_1_class"`
	ClassDelta2025        float64 `json:"class_delta_2025"`
	OverhangReclassRisk   bool    `json:"overhang_reclass_risk"`
}

// LaneEconomicsInput defines inputs for a carrier or brokered freight lane.
type LaneEconomicsInput struct {
	LoadedMiles      float64
	DeadheadMiles    float64
	LinehaulRevenue  float64
	FSCRevenue       float64
	CostPerMile      float64
	DetentionHours   float64
	DetentionRate    float64
	CustomerCharge   float64
}

// LaneEconomicsResult summarizes profitability and operating ratio metrics.
type LaneEconomicsResult struct {
	TotalMiles            float64 `json:"total_miles"`
	DeadheadPct           float64 `json:"deadhead_pct"`
	TotalRevenue          float64 `json:"total_revenue"`
	TotalCost             float64 `json:"total_cost"`
	NetContribution       float64 `json:"net_contribution"`
	OperatingRatioPct     float64 `json:"operating_ratio_pct"`
	RevenuePerLoadedMile  float64 `json:"revenue_per_loaded_mile"`
	RevenuePerTotalMile   float64 `json:"revenue_per_total_mile"`
	BrokerMarginUSD       float64 `json:"broker_margin_usd"`
	BrokerMarginPct       float64 `json:"broker_margin_pct"`
}

type densityTier struct {
	minPCF float64
	class  float64
}

var standard18Tiers = []densityTier{
	{50, 50}, {35, 55}, {30, 60}, {22.5, 65}, {15, 70}, {13.5, 77.5},
	{12, 85}, {10.5, 92.5}, {9, 100}, {8, 110}, {7, 125}, {6, 150},
	{5, 175}, {4, 200}, {3, 250}, {2, 300}, {1, 400}, {0, 500},
}

var nmfc2025Tiers = []densityTier{
	{50, 50}, {35, 55}, {30, 60}, {22.5, 65}, {15, 70}, {12, 77.5},
	{10.5, 85}, {9, 92.5}, {8, 100}, {6, 125}, {4, 150}, {2, 250}, {0, 400},
}

func roundTo(val float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(val*p) / p
}

// CalculateFuelSurcharge computes deterministic fuel surcharge per mile and
// total load FSC using max(0, (diesel - basePeg) / mpg).
func CalculateFuelSurcharge(dieselPerGal, basePeg, mpg, miles float64) (FuelSurchargeResult, error) {
	if mpg <= 0 || dieselPerGal < 0 || basePeg < 0 || miles < 0 {
		return FuelSurchargeResult{}, errors.New("mpg must be positive and prices/miles non-negative")
	}
	fscPerMile := math.Max(0, (dieselPerGal-basePeg)/mpg)
	return FuelSurchargeResult{
		DieselPricePerGal: dieselPerGal,
		BasePegPerGal:     basePeg,
		FleetMPG:          mpg,
		Miles:             miles,
		FSCPerMile:        roundTo(fscPerMile, 4),
		TotalFSC:          roundTo(fscPerMile*miles, 2),
	}, nil
}

// ClassifyLTLDensity computes cubic feet, PCF density, standard 18-tier class,
// and July 2025 NMFC Docket 2025-1 13-tier density class.
func ClassifyLTLDensity(weightLbs, lengthIn, widthIn, heightIn float64, handlingUnits int) (LTLDensityResult, error) {
	if weightLbs <= 0 || lengthIn <= 0 || widthIn <= 0 || heightIn <= 0 || handlingUnits < 1 {
		return LTLDensityResult{}, errors.New("dimensions, weight, and handlingUnits must be positive")
	}
	cuFt := ((lengthIn * widthIn * heightIn) / 1728.0) * float64(handlingUnits)
	totalWt := weightLbs * float64(handlingUnits)
	pcf := totalWt / cuFt

	lookup := func(tiers []densityTier) float64 {
		for _, t := range tiers {
			if pcf >= t.minPCF {
				return t.class
			}
		}
		return tiers[len(tiers)-1].class
	}

	stdClass := lookup(standard18Tiers)
	newClass := lookup(nmfc2025Tiers)
	return LTLDensityResult{
		TotalWeightLbs:      roundTo(totalWt, 2),
		TotalCubicFeet:      roundTo(cuFt, 2),
		DensityPCF:          roundTo(pcf, 2),
		Standard18TierClass: stdClass,
		NMFCDocket2025Class: newClass,
		ClassDelta2025:      newClass - stdClass,
		OverhangReclassRisk: lengthIn > 48 || widthIn > 48 || heightIn > 84,
	}, nil
}

// CalculateLaneEconomics computes carrier operating ratio, deadhead dilution,
// revenue per mile, and optional brokerage margin.
func CalculateLaneEconomics(in LaneEconomicsInput) (LaneEconomicsResult, error) {
	if in.LoadedMiles <= 0 || in.DeadheadMiles < 0 || in.CostPerMile < 0 {
		return LaneEconomicsResult{}, errors.New("loaded miles must be positive and deadhead/cost non-negative")
	}
	totalMiles := in.LoadedMiles + in.DeadheadMiles
	detentionRev := math.Max(0, in.DetentionHours) * math.Max(0, in.DetentionRate)
	totalRev := in.LinehaulRevenue + in.FSCRevenue + detentionRev
	totalCost := totalMiles * in.CostPerMile
	net := totalRev - totalCost
	orPct := 0.0
	if totalRev > 0 {
		orPct = (totalCost / totalRev) * 100.0
	}
	res := LaneEconomicsResult{
		TotalMiles:           roundTo(totalMiles, 1),
		DeadheadPct:          roundTo((in.DeadheadMiles/totalMiles)*100.0, 2),
		TotalRevenue:         roundTo(totalRev, 2),
		TotalCost:            roundTo(totalCost, 2),
		NetContribution:      roundTo(net, 2),
		OperatingRatioPct:    roundTo(orPct, 2),
		RevenuePerLoadedMile: roundTo(totalRev/in.LoadedMiles, 3),
		RevenuePerTotalMile:  roundTo(totalRev/totalMiles, 3),
	}
	if in.CustomerCharge > 0 {
		bm := in.CustomerCharge - totalRev
		res.BrokerMarginUSD = roundTo(bm, 2)
		res.BrokerMarginPct = roundTo((bm/in.CustomerCharge)*100.0, 2)
	}
	return res, nil
}
