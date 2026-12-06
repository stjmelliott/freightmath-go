package freightmath_test

import (
	"fmt"
	"testing"

	"github.com/stjmelliott/freightmath-go"
)

func TestCalculateFuelSurcharge(t *testing.T) {
	res, err := freightmath.CalculateFuelSurcharge(5.474, 1.20, 6.5, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TotalFSC != 657.54 {
		t.Fatalf("expected 657.54 total FSC, got %.2f", res.TotalFSC)
	}
}

func TestClassifyLTLDensity(t *testing.T) {
	res, err := freightmath.ClassifyLTLDensity(500, 48, 40, 48, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.DensityPCF != 9.38 || res.Standard18TierClass != 100 || res.NMFCDocket2025Class != 92.5 {
		t.Fatalf("unexpected LTL density output: %+v", res)
	}
}

func TestCalculateLaneEconomics(t *testing.T) {
	res, err := freightmath.CalculateLaneEconomics(freightmath.LaneEconomicsInput{
		LoadedMiles:     1000,
		DeadheadMiles:   100,
		LinehaulRevenue: 2500,
		FSCRevenue:      500,
		CostPerMile:     2.20,
		CustomerCharge:  3500,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TotalMiles != 1100 || res.BrokerMarginUSD != 500 {
		t.Fatalf("unexpected lane economics output: %+v", res)
	}
}

func ExampleCalculateFuelSurcharge() {
	res, _ := freightmath.CalculateFuelSurcharge(5.474, 1.20, 6.5, 1000)
	fmt.Printf("fsc_per_mile=%.4f total=%.2f\n", res.FSCPerMile, res.TotalFSC)
	// Output:
	// fsc_per_mile=0.6575 total=657.54
}
