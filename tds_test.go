package fintechin

import (
	"errors"
	"math"
	"testing"
)

func TestTDSRateBps(t *testing.T) {
	cases := []struct {
		section TDSSection
		want    int64
	}{
		{TDSSection194CIndividual, 100},
		{TDSSection194COther, 200},
		{TDSSection194JTechnical, 200},
		{TDSSection194JProfessional, 1000},
		{TDSSection194HCommission, 200},
		{TDSSection194IPlant, 200},
		{TDSSection194ILandBuilding, 1000},
		{TDSSection194RBenefit, 1000},
		{TDSSection194QPurchase, 10},
		{TDSSection194OECommerce, 10},
	}

	for _, tc := range cases {
		got, err := TDSRateBps(tc.section)
		if err != nil {
			t.Fatalf("TDSRateBps(%q) unexpected error: %v", tc.section, err)
		}
		if got != tc.want {
			t.Errorf("TDSRateBps(%q) = %d, want %d", tc.section, got, tc.want)
		}
	}

	if _, err := TDSRateBps(TDSSection("INVALID")); !errors.Is(err, ErrUnsupportedTDSSection) {
		t.Errorf("expected ErrUnsupportedTDSSection, got %v", err)
	}
}

func TestCalculateTDS(t *testing.T) {
	validPAN := "ABCDE1234F"

	// 1. Standard 194J Professional Services (10% = 1000 bps) with valid PAN
	res, err := CalculateTDS(NewMoneyFromRupees(50000), TDSSection194JProfessional, validPAN)
	if err != nil {
		t.Fatalf("CalculateTDS error: %v", err)
	}
	if res.Section206AAApplied {
		t.Errorf("expected Section206AAApplied = false for valid PAN")
	}
	if res.BaseRateBps != 1000 || res.EffectiveRateBps != 1000 {
		t.Errorf("rates = %d/%d, want 1000/1000", res.BaseRateBps, res.EffectiveRateBps)
	}
	if res.TDSAmount.Paise() != 500000 || res.NetPayable.Paise() != 4500000 {
		t.Errorf("TDSAmount=%d NetPayable=%d, want 500000/4500000", res.TDSAmount.Paise(), res.NetPayable.Paise())
	}

	// 2. Missing/invalid PAN triggers Section 206AA (20% = 2000 bps)
	noPanRes, err := CalculateTDS(NewMoneyFromRupees(50000), TDSSection194CIndividual, "")
	if err != nil {
		t.Fatalf("CalculateTDS no PAN error: %v", err)
	}
	if !noPanRes.Section206AAApplied {
		t.Errorf("expected Section206AAApplied = true for missing PAN")
	}
	if noPanRes.BaseRateBps != 100 || noPanRes.EffectiveRateBps != Section206AARateBps {
		t.Errorf("rates = %d/%d, want 100/%d", noPanRes.BaseRateBps, noPanRes.EffectiveRateBps, Section206AARateBps)
	}
	if noPanRes.TDSAmount.Paise() != 1000000 || noPanRes.NetPayable.Paise() != 4000000 {
		t.Errorf("TDSAmount=%d NetPayable=%d, want 1000000/4000000", noPanRes.TDSAmount.Paise(), noPanRes.NetPayable.Paise())
	}

	// 3. Section 194Q (0.1% = 10 bps) with half-up paise rounding
	qRes, err := CalculateTDS(NewMoney(500), TDSSection194QPurchase, validPAN) // 500 paise * 10 bps = 5000 / 10000 -> rounds up to 1 paisa
	if err != nil {
		t.Fatalf("194Q error: %v", err)
	}
	if qRes.TDSAmount.Paise() != 1 || qRes.NetPayable.Paise() != 499 {
		t.Errorf("194Q rounding: TDS=%d Net=%d, want 1/499", qRes.TDSAmount.Paise(), qRes.NetPayable.Paise())
	}

	// 4. Section 194R Business Benefit/Perquisite (10% = 1000 bps) with valid PAN and missing PAN (20%)
	rRes, err := CalculateTDS(NewMoneyFromRupees(30000), TDSSection194RBenefit, validPAN)
	if err != nil {
		t.Fatalf("194R error: %v", err)
	}
	if rRes.BaseRateBps != 1000 || rRes.EffectiveRateBps != 1000 || rRes.Section206AAApplied {
		t.Errorf("194R rates=%d/%d 206AA=%t, want 1000/1000 false", rRes.BaseRateBps, rRes.EffectiveRateBps, rRes.Section206AAApplied)
	}
	if rRes.TDSAmount.Paise() != 300000 || rRes.NetPayable.Paise() != 2700000 {
		t.Errorf("194R TDS=%d Net=%d, want 300000/2700000", rRes.TDSAmount.Paise(), rRes.NetPayable.Paise())
	}

	rNoPan, err := CalculateTDS(NewMoneyFromRupees(30000), TDSSection194RBenefit, "")
	if err != nil {
		t.Fatalf("194R no-PAN error: %v", err)
	}
	if !rNoPan.Section206AAApplied || rNoPan.EffectiveRateBps != Section206AARateBps || rNoPan.TDSAmount.Paise() != 600000 {
		t.Errorf("194R no-PAN: 206AA=%t rate=%d tds=%d, want true/%d/600000", rNoPan.Section206AAApplied, rNoPan.EffectiveRateBps, rNoPan.TDSAmount.Paise(), Section206AARateBps)
	}

	// 5. Section 206AA(1) second proviso / ITA 2025 Sec 397(2): 194Q and 194O cap non-PAN rate at 5% (500 bps)
	for _, sec := range []TDSSection{TDSSection194QPurchase, TDSSection194OECommerce} {
		oqNoPan, err := CalculateTDS(NewMoneyFromRupees(100000), sec, "")
		if err != nil {
			t.Fatalf("%s no-PAN error: %v", sec, err)
		}
		if !oqNoPan.Section206AAApplied || oqNoPan.BaseRateBps != 10 || oqNoPan.EffectiveRateBps != Section206AA194OQRateBps {
			t.Errorf("%s no-PAN: 206AA=%t base=%d eff=%d, want true/10/%d", sec, oqNoPan.Section206AAApplied, oqNoPan.BaseRateBps, oqNoPan.EffectiveRateBps, Section206AA194OQRateBps)
		}
		if oqNoPan.TDSAmount.Paise() != 500000 || oqNoPan.NetPayable.Paise() != 9500000 {
			t.Errorf("%s no-PAN: TDS=%d Net=%d, want 500000/9500000", sec, oqNoPan.TDSAmount.Paise(), oqNoPan.NetPayable.Paise())
		}
	}

	// 6. math.MaxInt64 overflow safety (exact quotient-remainder arithmetic, zero silent wrap)
	maxRes, err := CalculateTDS(NewMoney(math.MaxInt64), TDSSection194JProfessional, "")
	if err != nil {
		t.Fatalf("CalculateTDS(MaxInt64) unexpected error: %v", err)
	}
	wantMaxTDS := int64(1844674407370955161) // round_half_up(9223372036854775807 * 2000 / 10000)
	if maxRes.TDSAmount.Paise() != wantMaxTDS || maxRes.NetPayable.Add(maxRes.TDSAmount).Paise() != math.MaxInt64 {
		t.Errorf("MaxInt64 TDS=%d Net=%d, want TDS=%d conserving MaxInt64", maxRes.TDSAmount.Paise(), maxRes.NetPayable.Paise(), wantMaxTDS)
	}

	// 7. Validation errors
	if _, err := CalculateTDS(NewMoney(-100), TDSSection194JProfessional, validPAN); !errors.Is(err, ErrNegativeTDSAmount) {
		t.Errorf("negative gross expected ErrNegativeTDSAmount, got %v", err)
	}
	if _, err := CalculateTDS(NewMoneyFromRupees(1000), TDSSection("UNKNOWN"), validPAN); !errors.Is(err, ErrUnsupportedTDSSection) {
		t.Errorf("unsupported section expected ErrUnsupportedTDSSection, got %v", err)
	}
}

func TestTDSThreshold(t *testing.T) {
	fy2024 := FinancialYear{Year: 2024} // FY 2024-25 (Pre-Finance Act 2025)
	fy2025 := FinancialYear{Year: 2025} // FY 2025-26 (Finance Act 2025)
	fy2026 := FinancialYear{Year: 2026} // FY 2026-27 (Income Tax Act 2025 Sec 393(1))

	cases := []struct {
		name         string
		section      TDSSection
		fy           FinancialYear
		wantSingle   int64
		wantMonthly  int64
		wantAnnual   int64
		wantStatCode string
	}{
		// 194C
		{"194C_IND FY24", TDSSection194CIndividual, fy2024, 30000, 0, 100000, "194C"},
		{"194C_IND FY25", TDSSection194CIndividual, fy2025, 30000, 0, 100000, "194C"},
		{"194C_IND FY26", TDSSection194CIndividual, fy2026, 30000, 0, 100000, "393(1)-1023"},
		{"194C_OTH FY24", TDSSection194COther, fy2024, 30000, 0, 100000, "194C"},
		{"194C_OTH FY26", TDSSection194COther, fy2026, 30000, 0, 100000, "393(1)-1024"},
		// 194J
		{"194J_TECH FY24", TDSSection194JTechnical, fy2024, 0, 0, 30000, "194J(a)"},
		{"194J_TECH FY25", TDSSection194JTechnical, fy2025, 0, 0, 50000, "194J(a)"},
		{"194J_TECH FY26", TDSSection194JTechnical, fy2026, 0, 0, 50000, "393(1)-1026"},
		{"194J_PROF FY24", TDSSection194JProfessional, fy2024, 0, 0, 30000, "194J(b)"},
		{"194J_PROF FY25", TDSSection194JProfessional, fy2025, 0, 0, 50000, "194J(b)"},
		{"194J_PROF FY26", TDSSection194JProfessional, fy2026, 0, 0, 50000, "393(1)-1027"},
		// 194H
		{"194H FY24", TDSSection194HCommission, fy2024, 0, 0, 15000, "194H"},
		{"194H FY25", TDSSection194HCommission, fy2025, 0, 0, 20000, "194H"},
		{"194H FY26", TDSSection194HCommission, fy2026, 0, 0, 20000, "393(1)-1006"},
		// 194I (Finance Act 2025 replaced ₹2,40,000/FY with ₹50,000/month or part of a month; no annual catch-up)
		{"194I_PLANT FY24", TDSSection194IPlant, fy2024, 0, 0, 240000, "194I(a)"},
		{"194I_PLANT FY25", TDSSection194IPlant, fy2025, 50000, 50000, 0, "194I(a)"},
		{"194I_PLANT FY26", TDSSection194IPlant, fy2026, 50000, 50000, 0, "393(1)-1008"},
		{"194I_LAND FY24", TDSSection194ILandBuilding, fy2024, 0, 0, 240000, "194I(b)"},
		{"194I_LAND FY25", TDSSection194ILandBuilding, fy2025, 50000, 50000, 0, "194I(b)"},
		{"194I_LAND FY26", TDSSection194ILandBuilding, fy2026, 50000, 50000, 0, "393(1)-1009"},
		// 194R
		{"194R FY24", TDSSection194RBenefit, fy2024, 0, 0, 20000, "194R"},
		{"194R FY25", TDSSection194RBenefit, fy2025, 0, 0, 20000, "194R"},
		{"194R FY26", TDSSection194RBenefit, fy2026, 0, 0, 20000, "393(1)-1033"},
		// 194Q
		{"194Q FY24", TDSSection194QPurchase, fy2024, 0, 0, 5000000, "194Q"},
		{"194Q FY26", TDSSection194QPurchase, fy2026, 0, 0, 5000000, "393(1)-1031"},
		// 194O
		{"194O FY24", TDSSection194OECommerce, fy2024, 0, 0, 500000, "194O"},
		{"194O FY26", TDSSection194OECommerce, fy2026, 0, 0, 500000, "393(1)-1035"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TDSThreshold(tc.section, tc.fy)
			if err != nil {
				t.Fatalf("TDSThreshold(%q, %v) unexpected error: %v", tc.section, tc.fy, err)
			}
			if got.SinglePaymentLimit != NewMoneyFromRupees(tc.wantSingle) {
				t.Errorf("SinglePaymentLimit = %s, want ₹%d", got.SinglePaymentLimit, tc.wantSingle)
			}
			if got.MonthlyAggregateLimit != NewMoneyFromRupees(tc.wantMonthly) {
				t.Errorf("MonthlyAggregateLimit = %s, want ₹%d", got.MonthlyAggregateLimit, tc.wantMonthly)
			}
			if got.AnnualAggregateLimit != NewMoneyFromRupees(tc.wantAnnual) {
				t.Errorf("AnnualAggregateLimit = %s, want ₹%d", got.AnnualAggregateLimit, tc.wantAnnual)
			}
			if got.StatutoryCode != tc.wantStatCode {
				t.Errorf("StatutoryCode = %q, want %q", got.StatutoryCode, tc.wantStatCode)
			}
		})
	}

	if _, err := TDSThreshold(TDSSection("UNKNOWN"), fy2026); !errors.Is(err, ErrUnsupportedTDSSection) {
		t.Errorf("expected ErrUnsupportedTDSSection, got %v", err)
	}
	if _, err := TDSThreshold(TDSSection194RBenefit, FinancialYear{}); !errors.Is(err, ErrInvalidFinancialYear) {
		t.Errorf("zero FY expected ErrInvalidFinancialYear, got %v", err)
	}
	if _, err := TDSThreshold(TDSSection194RBenefit, FinancialYear{Year: -2025}); !errors.Is(err, ErrInvalidFinancialYear) {
		t.Errorf("negative FY expected ErrInvalidFinancialYear, got %v", err)
	}
}

func TestCalculateTDSWithThreshold(t *testing.T) {
	validPAN := "ABCDE1234F"
	indPAN := "ABCPE1234F"
	hufPAN := "ABCHE1234F"
	compPAN := "ABCCE1234F"
	fy2023 := FinancialYear{Year: 2023}
	fy2024 := FinancialYear{Year: 2024}
	fy2025 := FinancialYear{Year: 2025}
	fy2026 := FinancialYear{Year: 2026}

	cases := []struct {
		name           string
		gross          Money
		prior          Money
		section        TDSSection
		pan            string
		fy             FinancialYear
		wantExceeded   bool
		wantTaxable    Money
		wantBaseRate   int64
		wantEffRate    int64
		want206AA      bool
		wantTDS        Money
		wantNet        Money
		wantAnnual     Money
		wantSingle     Money
		wantCumulative Money
		wantStatCode   string
	}{
		{
			name:           "194J FY2025-26 exact at ₹50,000 threshold (no PAN, still exempt)",
			gross:          NewMoneyFromRupees(50000),
			prior:          NewMoney(0),
			section:        TDSSection194JProfessional,
			pan:            "",
			fy:             fy2025,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   1000,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(50000),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(50000),
			wantStatCode:   "194J(b)",
		},
		{
			name:           "194J FY2024-25 ₹40,000 exceeds ₹30,000 limit",
			gross:          NewMoneyFromRupees(40000),
			prior:          NewMoney(0),
			section:        TDSSection194JProfessional,
			pan:            validPAN,
			fy:             fy2024,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(40000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(4000),
			wantNet:        NewMoneyFromRupees(36000),
			wantAnnual:     NewMoneyFromRupees(30000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(40000),
			wantStatCode:   "194J(b)",
		},
		{
			name:           "194J FY2026-27 ₹40,000 below ₹50,000 limit (Code 393(1)-1027)",
			gross:          NewMoneyFromRupees(40000),
			prior:          NewMoney(0),
			section:        TDSSection194JProfessional,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   1000,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(40000),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(40000),
			wantStatCode:   "393(1)-1027",
		},
		{
			name:           "194J FY2026-27 aggregate crossing catch-up (₹35k prior + ₹25k gross)",
			gross:          NewMoneyFromRupees(25000),
			prior:          NewMoneyFromRupees(35000),
			section:        TDSSection194JProfessional,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(60000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(6000),
			wantNet:        NewMoneyFromRupees(19000),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(60000),
			wantStatCode:   "393(1)-1027",
		},
		{
			name:           "194J FY2026-27 already crossed (₹60k prior + ₹20k gross -> tax gross only)",
			gross:          NewMoneyFromRupees(20000),
			prior:          NewMoneyFromRupees(60000),
			section:        TDSSection194JProfessional,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(20000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(2000),
			wantNet:        NewMoneyFromRupees(18000),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(80000),
			wantStatCode:   "393(1)-1027",
		},
		{
			name:           "194J FY2025-26 crossing with missing PAN triggers Section 206AA 20% and catch-up shortfall",
			gross:          NewMoneyFromRupees(1000),
			prior:          NewMoneyFromRupees(50000),
			section:        TDSSection194JProfessional,
			pan:            "INVALID",
			fy:             fy2025,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(51000),
			wantBaseRate:   1000,
			wantEffRate:    Section206AARateBps,
			want206AA:      true,
			wantTDS:        NewMoneyFromRupees(10200),
			wantNet:        NewMoneyFromRupees(-9200),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(51000),
			wantStatCode:   "194J(b)",
		},
		{
			name:           "194R FY2026-27 exact ₹20,000 exempt",
			gross:          NewMoneyFromRupees(20000),
			prior:          NewMoney(0),
			section:        TDSSection194RBenefit,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   1000,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(20000),
			wantAnnual:     NewMoneyFromRupees(20000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(20000),
			wantStatCode:   "393(1)-1033",
		},
		{
			name:           "194R FY2026-27 crossing ₹20,000 catches up cumulative ₹25,000 @ 10%",
			gross:          NewMoneyFromRupees(10000),
			prior:          NewMoneyFromRupees(15000),
			section:        TDSSection194RBenefit,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(25000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(2500),
			wantNet:        NewMoneyFromRupees(7500),
			wantAnnual:     NewMoneyFromRupees(20000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(25000),
			wantStatCode:   "393(1)-1033",
		},
		{
			name:           "194R FY2026-27 already crossed taxes gross only with Section 206AA",
			gross:          NewMoneyFromRupees(10000),
			prior:          NewMoneyFromRupees(25000),
			section:        TDSSection194RBenefit,
			pan:            "",
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(10000),
			wantBaseRate:   1000,
			wantEffRate:    Section206AARateBps,
			want206AA:      true,
			wantTDS:        NewMoneyFromRupees(2000),
			wantNet:        NewMoneyFromRupees(8000),
			wantAnnual:     NewMoneyFromRupees(20000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(35000),
			wantStatCode:   "393(1)-1033",
		},
		{
			name:           "194C_IND below both ₹30,000 single and ₹1,00,000 aggregate",
			gross:          NewMoneyFromRupees(30000),
			prior:          NewMoneyFromRupees(70000),
			section:        TDSSection194CIndividual,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   100,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(30000),
			wantAnnual:     NewMoneyFromRupees(100000),
			wantSingle:     NewMoneyFromRupees(30000),
			wantCumulative: NewMoneyFromRupees(100000),
			wantStatCode:   "393(1)-1023",
		},
		{
			name:           "194C_IND single payment > ₹30,000 with aggregate <= ₹1,00,000 taxes gross only",
			gross:          NewMoneyFromRupees(40000),
			prior:          NewMoneyFromRupees(20000),
			section:        TDSSection194CIndividual,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(40000),
			wantBaseRate:   100,
			wantEffRate:    100,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(400),
			wantNet:        NewMoneyFromRupees(39600),
			wantAnnual:     NewMoneyFromRupees(100000),
			wantSingle:     NewMoneyFromRupees(30000),
			wantCumulative: NewMoneyFromRupees(60000),
			wantStatCode:   "393(1)-1023",
		},
		{
			name:           "194C_OTH aggregate crossing catch-up (₹80k prior + ₹25k gross)",
			gross:          NewMoneyFromRupees(25000),
			prior:          NewMoneyFromRupees(80000),
			section:        TDSSection194COther,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(105000),
			wantBaseRate:   200,
			wantEffRate:    200,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(2100),
			wantNet:        NewMoneyFromRupees(22900),
			wantAnnual:     NewMoneyFromRupees(100000),
			wantSingle:     NewMoneyFromRupees(30000),
			wantCumulative: NewMoneyFromRupees(105000),
			wantStatCode:   "393(1)-1024",
		},
		{
			name:           "194H FY2024-25 ₹18,000 exceeds ₹15,000 limit",
			gross:          NewMoneyFromRupees(18000),
			prior:          NewMoney(0),
			section:        TDSSection194HCommission,
			pan:            validPAN,
			fy:             fy2024,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(18000),
			wantBaseRate:   200,
			wantEffRate:    200,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(360),
			wantNet:        NewMoneyFromRupees(17640),
			wantAnnual:     NewMoneyFromRupees(15000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(18000),
			wantStatCode:   "194H",
		},
		{
			name:           "194H FY2025-26 ₹18,000 below ₹20,000 limit",
			gross:          NewMoneyFromRupees(18000),
			prior:          NewMoney(0),
			section:        TDSSection194HCommission,
			pan:            validPAN,
			fy:             fy2025,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   200,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(18000),
			wantAnnual:     NewMoneyFromRupees(20000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(18000),
			wantStatCode:   "194H",
		},
		{
			name:           "194I_LAND FY2024-25 ₹60,000 below ₹2,40,000 annual limit",
			gross:          NewMoneyFromRupees(60000),
			prior:          NewMoney(0),
			section:        TDSSection194ILandBuilding,
			pan:            validPAN,
			fy:             fy2024,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   1000,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(60000),
			wantAnnual:     NewMoneyFromRupees(240000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(60000),
			wantStatCode:   "194I(b)",
		},
		{
			name:           "194I_LAND FY2024-25 crossing ₹2,40,000 catches up cumulative ₹2,60,000",
			gross:          NewMoneyFromRupees(60000),
			prior:          NewMoneyFromRupees(200000),
			section:        TDSSection194ILandBuilding,
			pan:            validPAN,
			fy:             fy2024,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(260000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(26000),
			wantNet:        NewMoneyFromRupees(34000),
			wantAnnual:     NewMoneyFromRupees(240000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(260000),
			wantStatCode:   "194I(b)",
		},
		{
			name:           "194I_LAND FY2025-26 ₹60,000 exceeds ₹50,000/month limit",
			gross:          NewMoneyFromRupees(60000),
			prior:          NewMoneyFromRupees(50000),
			section:        TDSSection194ILandBuilding,
			pan:            validPAN,
			fy:             fy2025,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(60000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(6000),
			wantNet:        NewMoneyFromRupees(54000),
			wantAnnual:     NewMoney(0),
			wantSingle:     NewMoneyFromRupees(50000),
			wantCumulative: NewMoneyFromRupees(110000),
			wantStatCode:   "194I(b)",
		},
		{
			name:           "194I_LAND FY2026-27 Month 11 (₹55k/mo, ₹5.5L prior) taxes current month only (no ₹6L annual catch-up)",
			gross:          NewMoneyFromRupees(55000),
			prior:          NewMoneyFromRupees(550000),
			section:        TDSSection194ILandBuilding,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(55000),
			wantBaseRate:   1000,
			wantEffRate:    1000,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(5500),
			wantNet:        NewMoneyFromRupees(49500),
			wantAnnual:     NewMoney(0),
			wantSingle:     NewMoneyFromRupees(50000),
			wantCumulative: NewMoneyFromRupees(605000),
			wantStatCode:   "393(1)-1009",
		},
		{
			name:           "194I_PLANT FY2026-27 ₹50,000/month stays exempt regardless of cumulative FY total",
			gross:          NewMoneyFromRupees(50000),
			prior:          NewMoneyFromRupees(600000),
			section:        TDSSection194IPlant,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   200,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(50000),
			wantAnnual:     NewMoney(0),
			wantSingle:     NewMoneyFromRupees(50000),
			wantCumulative: NewMoneyFromRupees(650000),
			wantStatCode:   "393(1)-1008",
		},
		{
			name:           "194Q exact ₹50,00,000 exempt",
			gross:          NewMoneyFromRupees(2000000),
			prior:          NewMoneyFromRupees(3000000),
			section:        TDSSection194QPurchase,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   10,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(2000000),
			wantAnnual:     NewMoneyFromRupees(5000000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(5000000),
			wantStatCode:   "393(1)-1031",
		},
		{
			name:           "194Q crossing ₹50,00,000 taxes excess only (₹5,00,000 @ 0.1% = ₹500)",
			gross:          NewMoneyFromRupees(1500000),
			prior:          NewMoneyFromRupees(4000000),
			section:        TDSSection194QPurchase,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(500000),
			wantBaseRate:   10,
			wantEffRate:    10,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(500),
			wantNet:        NewMoneyFromRupees(1499500),
			wantAnnual:     NewMoneyFromRupees(5000000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(5500000),
			wantStatCode:   "393(1)-1031",
		},
		{
			name:           "194Q crossing ₹50,00,000 with missing PAN escalates to 5% (Sec 206AA(1) 2nd proviso / ITA 2025 Sec 397(2))",
			gross:          NewMoneyFromRupees(1500000),
			prior:          NewMoneyFromRupees(4000000),
			section:        TDSSection194QPurchase,
			pan:            "",
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(500000),
			wantBaseRate:   10,
			wantEffRate:    Section206AA194OQRateBps,
			want206AA:      true,
			wantTDS:        NewMoneyFromRupees(25000),
			wantNet:        NewMoneyFromRupees(1475000),
			wantAnnual:     NewMoneyFromRupees(5000000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(5500000),
			wantStatCode:   "393(1)-1031",
		},
		{
			name:           "194Q already above ₹50,00,000 caps taxable excess at current gross",
			gross:          NewMoneyFromRupees(1000000),
			prior:          NewMoneyFromRupees(6000000),
			section:        TDSSection194QPurchase,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(1000000),
			wantBaseRate:   10,
			wantEffRate:    10,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(1000),
			wantNet:        NewMoneyFromRupees(999000),
			wantAnnual:     NewMoneyFromRupees(5000000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(7000000),
			wantStatCode:   "393(1)-1031",
		},
		{
			name:           "194Q zero gross after already crossing yields no threshold trigger or TDS",
			gross:          NewMoney(0),
			prior:          NewMoneyFromRupees(6000000),
			section:        TDSSection194QPurchase,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   10,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoney(0),
			wantAnnual:     NewMoneyFromRupees(5000000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(6000000),
			wantStatCode:   "393(1)-1031",
		},
		{
			name:           "194J zero gross with prior above limit and missing PAN does not falsely trigger 206AA",
			gross:          NewMoney(0),
			prior:          NewMoneyFromRupees(60000),
			section:        TDSSection194JProfessional,
			pan:            "",
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   1000,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoney(0),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(60000),
			wantStatCode:   "393(1)-1027",
		},
		{
			name:           "194H FY2023-24 historical pre-FA2024 rate is 5% (500 bps)",
			gross:          NewMoneyFromRupees(20000),
			prior:          NewMoney(0),
			section:        TDSSection194HCommission,
			pan:            validPAN,
			fy:             fy2023,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(20000),
			wantBaseRate:   500,
			wantEffRate:    500,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(1000),
			wantNet:        NewMoneyFromRupees(19000),
			wantAnnual:     NewMoneyFromRupees(15000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(20000),
			wantStatCode:   "194H",
		},
		{
			name:           "194O FY2023-24 historical pre-FA2024 rate is 1% (100 bps)",
			gross:          NewMoneyFromRupees(200000),
			prior:          NewMoneyFromRupees(400000),
			section:        TDSSection194OECommerce,
			pan:            indPAN,
			fy:             fy2023,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(600000),
			wantBaseRate:   100,
			wantEffRate:    100,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(6000),
			wantNet:        NewMoneyFromRupees(194000),
			wantAnnual:     NewMoneyFromRupees(500000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(600000),
			wantStatCode:   "194O",
		},
		{
			name:           "194O Individual PAN below ₹5,00,000 exempt",
			gross:          NewMoneyFromRupees(200000),
			prior:          NewMoneyFromRupees(200000),
			section:        TDSSection194OECommerce,
			pan:            indPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   10,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(200000),
			wantAnnual:     NewMoneyFromRupees(500000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(400000),
			wantStatCode:   "393(1)-1035",
		},
		{
			name:           "194O HUF PAN exact ₹5,00,000 exempt",
			gross:          NewMoneyFromRupees(500000),
			prior:          NewMoney(0),
			section:        TDSSection194OECommerce,
			pan:            hufPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   10,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoneyFromRupees(500000),
			wantAnnual:     NewMoneyFromRupees(500000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(500000),
			wantStatCode:   "393(1)-1035",
		},
		{
			name:           "194O Individual PAN crossing ₹5,00,000 catches up cumulative ₹6,00,000 @ 0.1%",
			gross:          NewMoneyFromRupees(200000),
			prior:          NewMoneyFromRupees(400000),
			section:        TDSSection194OECommerce,
			pan:            indPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(600000),
			wantBaseRate:   10,
			wantEffRate:    10,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(600),
			wantNet:        NewMoneyFromRupees(199400),
			wantAnnual:     NewMoneyFromRupees(500000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(600000),
			wantStatCode:   "393(1)-1035",
		},
		{
			name:           "194O Company PAN has ₹0 threshold (taxed from Rupee 1 @ 0.1%, gross only)",
			gross:          NewMoneyFromRupees(100000),
			prior:          NewMoneyFromRupees(200000),
			section:        TDSSection194OECommerce,
			pan:            compPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(100000),
			wantBaseRate:   10,
			wantEffRate:    10,
			want206AA:      false,
			wantTDS:        NewMoneyFromRupees(100),
			wantNet:        NewMoneyFromRupees(99900),
			wantAnnual:     NewMoney(0),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(300000),
			wantStatCode:   "393(1)-1035",
		},
		{
			name:           "194O Company PAN with zero gross yields no deduction",
			gross:          NewMoney(0),
			prior:          NewMoneyFromRupees(200000),
			section:        TDSSection194OECommerce,
			pan:            compPAN,
			fy:             fy2026,
			wantExceeded:   false,
			wantTaxable:    NewMoney(0),
			wantBaseRate:   10,
			wantEffRate:    0,
			want206AA:      false,
			wantTDS:        NewMoney(0),
			wantNet:        NewMoney(0),
			wantAnnual:     NewMoney(0),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(200000),
			wantStatCode:   "393(1)-1035",
		},
		{
			name:           "194O missing PAN loses ₹5L exemption and escalates to 5% from Rupee 1",
			gross:          NewMoneyFromRupees(200000),
			prior:          NewMoney(0),
			section:        TDSSection194OECommerce,
			pan:            "",
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoneyFromRupees(200000),
			wantBaseRate:   10,
			wantEffRate:    Section206AA194OQRateBps,
			want206AA:      true,
			wantTDS:        NewMoneyFromRupees(10000),
			wantNet:        NewMoneyFromRupees(190000),
			wantAnnual:     NewMoney(0),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoneyFromRupees(200000),
			wantStatCode:   "393(1)-1035",
		},
		{
			name:           "194Q paise half-up rounding on 500 paise excess",
			gross:          NewMoney(500),
			prior:          NewMoneyFromRupees(5000000),
			section:        TDSSection194QPurchase,
			pan:            validPAN,
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoney(500),
			wantBaseRate:   10,
			wantEffRate:    10,
			want206AA:      false,
			wantTDS:        NewMoney(1),
			wantNet:        NewMoney(499),
			wantAnnual:     NewMoneyFromRupees(5000000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoney(500000000 + 500),
			wantStatCode:   "393(1)-1031",
		},
		{
			name:           "194J math.MaxInt64 gross with missing PAN computes exact 20% without int64 overflow",
			gross:          NewMoney(math.MaxInt64),
			prior:          NewMoney(0),
			section:        TDSSection194JProfessional,
			pan:            "",
			fy:             fy2026,
			wantExceeded:   true,
			wantTaxable:    NewMoney(math.MaxInt64),
			wantBaseRate:   1000,
			wantEffRate:    Section206AARateBps,
			want206AA:      true,
			wantTDS:        NewMoney(1844674407370955161),
			wantNet:        NewMoney(math.MaxInt64 - 1844674407370955161),
			wantAnnual:     NewMoneyFromRupees(50000),
			wantSingle:     NewMoney(0),
			wantCumulative: NewMoney(math.MaxInt64),
			wantStatCode:   "393(1)-1027",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalculateTDSWithThreshold(tc.gross, tc.prior, tc.section, tc.pan, tc.fy)
			if err != nil {
				t.Fatalf("CalculateTDSWithThreshold unexpected error: %v", err)
			}
			if got.ThresholdExceeded != tc.wantExceeded {
				t.Errorf("ThresholdExceeded = %t, want %t", got.ThresholdExceeded, tc.wantExceeded)
			}
			if got.TaxableBase != tc.wantTaxable {
				t.Errorf("TaxableBase = %s, want %s", got.TaxableBase, tc.wantTaxable)
			}
			if got.BaseRateBps != tc.wantBaseRate || got.EffectiveRateBps != tc.wantEffRate {
				t.Errorf("rates = %d/%d, want %d/%d", got.BaseRateBps, got.EffectiveRateBps, tc.wantBaseRate, tc.wantEffRate)
			}
			if got.Section206AAApplied != tc.want206AA {
				t.Errorf("Section206AAApplied = %t, want %t", got.Section206AAApplied, tc.want206AA)
			}
			if got.TDSAmount != tc.wantTDS || got.NetPayable != tc.wantNet {
				t.Errorf("TDS=%s Net=%s, want %s/%s", got.TDSAmount, got.NetPayable, tc.wantTDS, tc.wantNet)
			}
			if got.NetPayable.Add(got.TDSAmount) != tc.gross {
				t.Errorf("accounting conservation violated: Net(%s) + TDS(%s) != Gross(%s)", got.NetPayable, got.TDSAmount, tc.gross)
			}
			if got.AnnualLimit != tc.wantAnnual || got.SingleLimit != tc.wantSingle {
				t.Errorf("limits single=%s annual=%s, want %s/%s", got.SingleLimit, got.AnnualLimit, tc.wantSingle, tc.wantAnnual)
			}
			wantMonthly := NewMoney(0)
			if (tc.section == TDSSection194IPlant || tc.section == TDSSection194ILandBuilding) && tc.fy.Year >= 2025 {
				wantMonthly = NewMoneyFromRupees(50000)
			}
			if got.MonthlyLimit != wantMonthly {
				t.Errorf("MonthlyLimit = %s, want %s", got.MonthlyLimit, wantMonthly)
			}
			if got.CumulativeAmount != tc.wantCumulative {
				t.Errorf("CumulativeAmount = %s, want %s", got.CumulativeAmount, tc.wantCumulative)
			}
			if got.StatutoryCode != tc.wantStatCode {
				t.Errorf("StatutoryCode = %q, want %q", got.StatutoryCode, tc.wantStatCode)
			}
			if got.GrossAmount != tc.gross || got.PriorFYTotal != tc.prior || got.Section != tc.section || got.FinancialYear != tc.fy {
				t.Errorf("echoed metadata mismatch: %+v", got)
			}
		})
	}

	// Validation error paths
	if _, err := CalculateTDSWithThreshold(NewMoney(-1), NewMoney(0), TDSSection194JProfessional, validPAN, fy2026); !errors.Is(err, ErrNegativeTDSAmount) {
		t.Errorf("negative gross expected ErrNegativeTDSAmount, got %v", err)
	}
	if _, err := CalculateTDSWithThreshold(NewMoney(100), NewMoney(-1), TDSSection194JProfessional, validPAN, fy2026); !errors.Is(err, ErrNegativeTDSAmount) {
		t.Errorf("negative prior expected ErrNegativeTDSAmount, got %v", err)
	}
	if _, err := CalculateTDSWithThreshold(NewMoneyFromRupees(100000), NewMoney(0), TDSSection194JProfessional, validPAN, FinancialYear{}); !errors.Is(err, ErrInvalidFinancialYear) {
		t.Errorf("zero FY expected ErrInvalidFinancialYear, got %v", err)
	}
	if _, err := CalculateTDSWithThreshold(NewMoneyFromRupees(100000), NewMoney(0), TDSSection("UNKNOWN"), validPAN, fy2026); !errors.Is(err, ErrUnsupportedTDSSection) {
		t.Errorf("unsupported section expected ErrUnsupportedTDSSection, got %v", err)
	}
	if _, err := CalculateTDSWithThreshold(NewMoney(1), NewMoney(math.MaxInt64), TDSSection194RBenefit, validPAN, fy2026); !errors.Is(err, ErrTDSAmountOverflow) {
		t.Errorf("cumulative overflow expected ErrTDSAmountOverflow, got %v", err)
	}
	if _, err := CalculateTDSWithThreshold(NewMoney(math.MaxInt64/2+1), NewMoney(math.MaxInt64/2+1), TDSSection194JProfessional, validPAN, fy2026); !errors.Is(err, ErrTDSAmountOverflow) {
		t.Errorf("half+1 cumulative overflow expected ErrTDSAmountOverflow, got %v", err)
	}
}

func TestCalculateBaseTDS(t *testing.T) {
	cases := []struct {
		name    string
		base    Money
		rateBps int64
		want    int64
	}{
		{"zero base @ 10%", NewMoney(0), 1000, 0},
		{"₹50,000 @ 0%", NewMoneyFromRupees(50000), 0, 0},
		{"₹50,000 @ 1% (194C Ind/HUF)", NewMoneyFromRupees(50000), 100, 50000},
		{"₹50,000 @ 2% (194C Other / 194J Tech)", NewMoneyFromRupees(50000), 200, 100000},
		{"₹50,000 @ 10% (194J Prof / 194R)", NewMoneyFromRupees(50000), 1000, 500000},
		{"₹50,000 @ 2.5% (Section 197 LDC)", NewMoneyFromRupees(50000), 250, 125000},
		{"half-up rounds up (500 paise @ 0.1%)", NewMoney(500), 10, 1},
		{"half-up rounds down (499 paise @ 0.1%)", NewMoney(499), 10, 0},
		{"100% rate boundary (10000 bps)", NewMoneyFromRupees(1000), 10000, 100000},
		{"large near MaxInt64/100 @ 10%", NewMoney(math.MaxInt64 / 100), 1000, bigRoundHalfUpDiv(math.MaxInt64/100, 1000, 10000)},
		{"MaxInt64 @ 20% overflow-safe", NewMoney(math.MaxInt64), Section206AARateBps, 1844674407370955161},
		{"MaxInt64 @ 100% exact", NewMoney(math.MaxInt64), 10000, math.MaxInt64},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalculateBaseTDS(tc.base, tc.rateBps)
			if err != nil {
				t.Fatalf("CalculateBaseTDS(%d, %d) unexpected error: %v", tc.base.Paise(), tc.rateBps, err)
			}
			if got.Paise() != tc.want {
				t.Errorf("CalculateBaseTDS(%d, %d) = %d, want %d", tc.base.Paise(), tc.rateBps, got.Paise(), tc.want)
			}
		})
	}

	// Verify composition with TDSRateBps matches CalculateTDS with a valid PAN across every statutory section.
	validPAN := "ABCDE1234F"
	sample := NewMoneyFromRupees(123456)
	sections := []TDSSection{
		TDSSection194CIndividual,
		TDSSection194COther,
		TDSSection194JTechnical,
		TDSSection194JProfessional,
		TDSSection194HCommission,
		TDSSection194IPlant,
		TDSSection194ILandBuilding,
		TDSSection194RBenefit,
		TDSSection194QPurchase,
		TDSSection194OECommerce,
	}
	for _, sec := range sections {
		rate, err := TDSRateBps(sec)
		if err != nil {
			t.Fatalf("TDSRateBps(%q) error: %v", sec, err)
		}
		baseTDS, err := CalculateBaseTDS(sample, rate)
		if err != nil {
			t.Fatalf("CalculateBaseTDS(%q) error: %v", sec, err)
		}
		fullTDS, err := CalculateTDS(sample, sec, validPAN)
		if err != nil {
			t.Fatalf("CalculateTDS(%q) error: %v", sec, err)
		}
		if baseTDS != fullTDS.TDSAmount {
			t.Errorf("section %q mismatch: CalculateBaseTDS=%s != CalculateTDS=%s", sec, baseTDS, fullTDS.TDSAmount)
		}
	}

	// Validation errors
	if _, err := CalculateBaseTDS(NewMoney(-1), 1000); !errors.Is(err, ErrNegativeTDSAmount) {
		t.Errorf("negative base expected ErrNegativeTDSAmount, got %v", err)
	}
	if _, err := CalculateBaseTDS(NewMoney(100), -1); !errors.Is(err, ErrInvalidTDSRate) {
		t.Errorf("negative rate expected ErrInvalidTDSRate, got %v", err)
	}
	if _, err := CalculateBaseTDS(NewMoney(100), 10001); !errors.Is(err, ErrInvalidTDSRate) {
		t.Errorf("rate > 10000 expected ErrInvalidTDSRate, got %v", err)
	}
}

func BenchmarkCalculateBaseTDS(b *testing.B) {
	base := NewMoneyFromRupees(100000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateBaseTDS(base, 1000); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateTDS(b *testing.B) {
	gross := NewMoneyFromRupees(100000)
	pan := "ABCDE1234F"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateTDS(gross, TDSSection194JProfessional, pan); err != nil {
			b.Fatal(err)
		}
	}
}

func TestCalculateTDSWithAggregates(t *testing.T) {
	validPAN := "ABCCE1234F"
	indPAN := "ABCPE1234F"
	fy2024 := FinancialYear{Year: 2024}
	fy2025 := FinancialYear{Year: 2025}
	fy2026 := FinancialYear{Year: 2026}

	cases := []struct {
		name             string
		in               TDSThresholdInput
		wantExceeded     bool
		wantTaxable      Money
		wantBaseRate     int64
		wantEffRate      int64
		want206AA        bool
		wantTDS          Money
		wantNet          Money
		wantSingle       Money
		wantMonthly      Money
		wantAnnual       Money
		wantCumulative   Money
		wantMonthlyCumul Money
		wantStatCode     string
	}{
		{
			name: "194I_LAND FY2025-26 split rent payment 1 (₹30,000, prior month ₹0) exempt",
			in: TDSThresholdInput{
				Gross:         NewMoneyFromRupees(30000),
				Section:       TDSSection194ILandBuilding,
				DeducteePAN:   validPAN,
				FinancialYear: fy2025,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoneyFromRupees(30000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(30000),
			wantMonthlyCumul: NewMoneyFromRupees(30000),
			wantStatCode:     "194I(b)",
		},
		{
			name: "194I_LAND FY2025-26 split rent payment 2 (₹30,000 + ₹30,000) crosses ₹50k and catches up ₹60,000 @ 10%",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(30000),
				PriorFYTotal:    NewMoneyFromRupees(30000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2025,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(60000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(6000),
			wantNet:          NewMoneyFromRupees(24000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(60000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "194I(b)",
		},
		{
			name: "194I_LAND FY2026-27 split rent payment 2 (₹30,000 + ₹30,000, PriorFYTotal omitted) catches up ₹60,000 (Code 393(1)-1009)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(30000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(60000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(6000),
			wantNet:          NewMoneyFromRupees(24000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(30000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_PLANT FY2026-27 split rent payment 2 (₹30,000 + ₹30,000) catches up ₹60,000 @ 2% (Code 393(1)-1008)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(30000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194IPlant,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(60000),
			wantBaseRate:     200,
			wantEffRate:      200,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(1200),
			wantNet:          NewMoneyFromRupees(28800),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(30000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "393(1)-1008",
		},
		{
			name: "194I_LAND FY2026-27 exact ₹50,000 split boundary (₹25,000 + ₹25,000, missing PAN) stays exempt",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(25000),
				PriorMonthTotal: NewMoneyFromRupees(25000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     "",
				FinancialYear:   fy2026,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoneyFromRupees(25000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(25000),
			wantMonthlyCumul: NewMoneyFromRupees(50000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 3rd payment in same month (₹60,000 already crossed + ₹15,000 gross -> tax gross only)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(15000),
				PriorFYTotal:    NewMoneyFromRupees(360000),
				PriorMonthTotal: NewMoneyFromRupees(60000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(15000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(1500),
			wantNet:          NewMoneyFromRupees(13500),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(375000),
			wantMonthlyCumul: NewMoneyFromRupees(75000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 2nd payment > ₹50k after exempt 1st payment (₹30k prior month + ₹60k gross -> catches up ₹90k)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(60000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(90000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(9000),
			wantNet:          NewMoneyFromRupees(51000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(60000),
			wantMonthlyCumul: NewMoneyFromRupees(90000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 crossing from exact ₹50,000 with ₹1,000 payment produces catch-up shortfall (valid PAN)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(1000),
				PriorMonthTotal: NewMoneyFromRupees(50000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(51000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(5100),
			wantNet:          NewMoneyFromRupees(-4100),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(1000),
			wantMonthlyCumul: NewMoneyFromRupees(51000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 crossing from ₹50,000 with ₹1,000 and missing PAN escalates to 20% (Sec 206AA/397(2))",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(1000),
				PriorMonthTotal: NewMoneyFromRupees(50000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     "INVALID",
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(51000),
			wantBaseRate:     1000,
			wantEffRate:      Section206AARateBps,
			want206AA:        true,
			wantTDS:          NewMoneyFromRupees(10200),
			wantNet:          NewMoneyFromRupees(-9200),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(1000),
			wantMonthlyCumul: NewMoneyFromRupees(51000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 crossing by 1 paisa from ₹50,000 preserves exact accounting conservation",
			in: TDSThresholdInput{
				Gross:           NewMoney(1),
				PriorMonthTotal: NewMoneyFromRupees(50000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(5000001),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoney(500000),
			wantNet:          NewMoney(-499999),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(1),
			wantMonthlyCumul: NewMoney(5000001),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 large prior FY total with split crossing applies monthly catch-up only (no annual catch-up)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(30000),
				PriorFYTotal:    NewMoneyFromRupees(430000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(60000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(6000),
			wantNet:          NewMoneyFromRupees(24000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(460000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 zero gross with prior month already above ₹50,000 does not trigger TDS or 206AA",
			in: TDSThresholdInput{
				Gross:           NewMoney(0),
				PriorFYTotal:    NewMoneyFromRupees(600000),
				PriorMonthTotal: NewMoneyFromRupees(60000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     "",
				FinancialYear:   fy2026,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoney(0),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(600000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND pre-FY2025-26 (FY2024-25) uses annual ₹2,40,000 limit; ₹30k + ₹30k in one month stays exempt",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(30000),
				PriorFYTotal:    NewMoneyFromRupees(30000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2024,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoneyFromRupees(30000),
			wantSingle:       NewMoney(0),
			wantMonthly:      NewMoney(0),
			wantAnnual:       NewMoneyFromRupees(240000),
			wantCumulative:   NewMoneyFromRupees(60000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "194I(b)",
		},
		{
			name: "194C_IND unaffected by PriorMonthTotal (single ₹30k / annual ₹1L governs)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(25000),
				PriorFYTotal:    NewMoneyFromRupees(60000),
				PriorMonthTotal: NewMoneyFromRupees(60000),
				Section:         TDSSection194CIndividual,
				DeducteePAN:     indPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     100,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoneyFromRupees(25000),
			wantSingle:       NewMoneyFromRupees(30000),
			wantMonthly:      NewMoney(0),
			wantAnnual:       NewMoneyFromRupees(100000),
			wantCumulative:   NewMoneyFromRupees(85000),
			wantMonthlyCumul: NewMoneyFromRupees(85000),
			wantStatCode:     "393(1)-1023",
		},
		{
			name: "194J_PROF unaffected by PriorMonthTotal (annual ₹50k governs)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(20000),
				PriorFYTotal:    NewMoneyFromRupees(20000),
				PriorMonthTotal: NewMoneyFromRupees(20000),
				Section:         TDSSection194JProfessional,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoneyFromRupees(20000),
			wantSingle:       NewMoney(0),
			wantMonthly:      NewMoney(0),
			wantAnnual:       NewMoneyFromRupees(50000),
			wantCumulative:   NewMoneyFromRupees(40000),
			wantMonthlyCumul: NewMoneyFromRupees(40000),
			wantStatCode:     "393(1)-1027",
		},
		{
			name: "194Q unaffected by PriorMonthTotal (excess above ₹50L annual governs)",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(1500000),
				PriorFYTotal:    NewMoneyFromRupees(4000000),
				PriorMonthTotal: NewMoneyFromRupees(1000000),
				Section:         TDSSection194QPurchase,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(500000),
			wantBaseRate:     10,
			wantEffRate:      10,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(500),
			wantNet:          NewMoneyFromRupees(1499500),
			wantSingle:       NewMoney(0),
			wantMonthly:      NewMoney(0),
			wantAnnual:       NewMoneyFromRupees(5000000),
			wantCumulative:   NewMoneyFromRupees(5500000),
			wantMonthlyCumul: NewMoneyFromRupees(2500000),
			wantStatCode:     "393(1)-1031",
		},
		{
			name: "194I_LAND FY2025-26 single payment 1 paisa below ₹50,000 (₹49,999.99) stays exempt",
			in: TDSThresholdInput{
				Gross:         NewMoney(4999999),
				Section:       TDSSection194ILandBuilding,
				DeducteePAN:   validPAN,
				FinancialYear: fy2025,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoney(4999999),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(4999999),
			wantMonthlyCumul: NewMoney(4999999),
			wantStatCode:     "194I(b)",
		},
		{
			name: "194I_LAND FY2025-26 single payment 1 paisa above ₹50,000 (₹50,000.01) triggers 10% TDS",
			in: TDSThresholdInput{
				Gross:         NewMoney(5000001),
				Section:       TDSSection194ILandBuilding,
				DeducteePAN:   validPAN,
				FinancialYear: fy2025,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(5000001),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoney(500000),
			wantNet:          NewMoney(4500001),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(5000001),
			wantMonthlyCumul: NewMoney(5000001),
			wantStatCode:     "194I(b)",
		},
		{
			name: "194I_LAND FY2026-27 split reaching exact ₹50,000.00 (4999999 + 1 paise) stays exempt",
			in: TDSThresholdInput{
				Gross:           NewMoney(1),
				PriorMonthTotal: NewMoney(4999999),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     false,
			wantTaxable:      NewMoney(0),
			wantBaseRate:     1000,
			wantEffRate:      0,
			want206AA:        false,
			wantTDS:          NewMoney(0),
			wantNet:          NewMoney(1),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(1),
			wantMonthlyCumul: NewMoney(5000000),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 split crossing by 1 paisa (4999999 + 2 paise) triggers full-month catch-up",
			in: TDSThresholdInput{
				Gross:           NewMoney(2),
				PriorMonthTotal: NewMoney(4999999),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(5000001),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoney(500000),
			wantNet:          NewMoney(-499998),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(2),
			wantMonthlyCumul: NewMoney(5000001),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 already exceeded by 1 paisa (5000001 + 100000 paise) deducts on gross only",
			in: TDSThresholdInput{
				Gross:           NewMoney(100000),
				PriorFYTotal:    NewMoney(5000001),
				PriorMonthTotal: NewMoney(5000001),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(100000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoney(10000),
			wantNet:          NewMoney(90000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(5100001),
			wantMonthlyCumul: NewMoney(5100001),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_PLANT FY2026-27 split crossing with missing PAN escalates 2% to 20% (Sec 206AA/397(2))",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(30000),
				PriorFYTotal:    NewMoneyFromRupees(30000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194IPlant,
				DeducteePAN:     "",
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(60000),
			wantBaseRate:     200,
			wantEffRate:      Section206AARateBps,
			want206AA:        true,
			wantTDS:          NewMoneyFromRupees(12000),
			wantNet:          NewMoneyFromRupees(18000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(60000),
			wantMonthlyCumul: NewMoneyFromRupees(60000),
			wantStatCode:     "393(1)-1008",
		},
		{
			name: "194I_PLANT FY2026-27 3rd payment in same month deducts 2% on gross only",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(15000),
				PriorFYTotal:    NewMoneyFromRupees(60000),
				PriorMonthTotal: NewMoneyFromRupees(60000),
				Section:         TDSSection194IPlant,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(15000),
			wantBaseRate:     200,
			wantEffRate:      200,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(300),
			wantNet:          NewMoneyFromRupees(14700),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(75000),
			wantMonthlyCumul: NewMoneyFromRupees(75000),
			wantStatCode:     "393(1)-1008",
		},
		{
			name: "194I_LAND FY2024-25 crossing ₹2,40,000 annual limit with non-zero PriorMonthTotal applies annual catch-up",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(50000),
				PriorFYTotal:    NewMoneyFromRupees(200000),
				PriorMonthTotal: NewMoneyFromRupees(30000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2024,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(250000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(25000),
			wantNet:          NewMoneyFromRupees(25000),
			wantSingle:       NewMoney(0),
			wantMonthly:      NewMoney(0),
			wantAnnual:       NewMoneyFromRupees(240000),
			wantCumulative:   NewMoneyFromRupees(250000),
			wantMonthlyCumul: NewMoneyFromRupees(80000),
			wantStatCode:     "194I(b)",
		},
		{
			name: "194O Company PAN via CalculateTDSWithAggregates deducts 0.1% from Rupee 1 regardless of PriorMonthTotal",
			in: TDSThresholdInput{
				Gross:           NewMoneyFromRupees(100000),
				PriorFYTotal:    NewMoneyFromRupees(100000),
				PriorMonthTotal: NewMoneyFromRupees(100000),
				Section:         TDSSection194OECommerce,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoneyFromRupees(100000),
			wantBaseRate:     10,
			wantEffRate:      10,
			want206AA:        false,
			wantTDS:          NewMoneyFromRupees(100),
			wantNet:          NewMoneyFromRupees(99900),
			wantSingle:       NewMoney(0),
			wantMonthly:      NewMoney(0),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoneyFromRupees(200000),
			wantMonthlyCumul: NewMoneyFromRupees(200000),
			wantStatCode:     "393(1)-1035",
		},
		{
			name: "194I_LAND FY2026-27 exact math.MaxInt64 split crossing computes overflow-free catch-up",
			in: TDSThresholdInput{
				Gross:           NewMoney(math.MaxInt64 - 3000000),
				PriorFYTotal:    NewMoney(3000000),
				PriorMonthTotal: NewMoney(3000000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(math.MaxInt64),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoney(922337203685477581),
			wantNet:          NewMoney((math.MaxInt64 - 3000000) - 922337203685477581),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(math.MaxInt64),
			wantMonthlyCumul: NewMoney(math.MaxInt64),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 exact math.MaxInt64 already-exceeded monthly sum taxes gross only without overflow",
			in: TDSThresholdInput{
				Gross:           NewMoney(100000),
				PriorFYTotal:    NewMoney(math.MaxInt64 - 100000),
				PriorMonthTotal: NewMoney(math.MaxInt64 - 100000),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     validPAN,
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(100000),
			wantBaseRate:     1000,
			wantEffRate:      1000,
			want206AA:        false,
			wantTDS:          NewMoney(10000),
			wantNet:          NewMoney(90000),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(math.MaxInt64),
			wantMonthlyCumul: NewMoney(math.MaxInt64),
			wantStatCode:     "393(1)-1009",
		},
		{
			name: "194I_LAND FY2026-27 math.MaxInt64 gross with missing PAN computes exact 20% without overflow",
			in: TDSThresholdInput{
				Gross:           NewMoney(math.MaxInt64),
				PriorMonthTotal: NewMoney(0),
				Section:         TDSSection194ILandBuilding,
				DeducteePAN:     "",
				FinancialYear:   fy2026,
			},
			wantExceeded:     true,
			wantTaxable:      NewMoney(math.MaxInt64),
			wantBaseRate:     1000,
			wantEffRate:      Section206AARateBps,
			want206AA:        true,
			wantTDS:          NewMoney(1844674407370955161),
			wantNet:          NewMoney(math.MaxInt64 - 1844674407370955161),
			wantSingle:       NewMoneyFromRupees(50000),
			wantMonthly:      NewMoneyFromRupees(50000),
			wantAnnual:       NewMoney(0),
			wantCumulative:   NewMoney(math.MaxInt64),
			wantMonthlyCumul: NewMoney(math.MaxInt64),
			wantStatCode:     "393(1)-1009",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalculateTDSWithAggregates(tc.in)
			if err != nil {
				t.Fatalf("CalculateTDSWithAggregates unexpected error: %v", err)
			}
			if got.ThresholdExceeded != tc.wantExceeded {
				t.Errorf("ThresholdExceeded = %t, want %t", got.ThresholdExceeded, tc.wantExceeded)
			}
			if got.TaxableBase != tc.wantTaxable {
				t.Errorf("TaxableBase = %s, want %s", got.TaxableBase, tc.wantTaxable)
			}
			if got.BaseRateBps != tc.wantBaseRate || got.EffectiveRateBps != tc.wantEffRate {
				t.Errorf("rates = %d/%d, want %d/%d", got.BaseRateBps, got.EffectiveRateBps, tc.wantBaseRate, tc.wantEffRate)
			}
			if got.Section206AAApplied != tc.want206AA {
				t.Errorf("Section206AAApplied = %t, want %t", got.Section206AAApplied, tc.want206AA)
			}
			if got.TDSAmount != tc.wantTDS || got.NetPayable != tc.wantNet {
				t.Errorf("TDS=%s Net=%s, want %s/%s", got.TDSAmount, got.NetPayable, tc.wantTDS, tc.wantNet)
			}
			if got.NetPayable.Add(got.TDSAmount) != tc.in.Gross {
				t.Errorf("accounting conservation violated: Net(%s) + TDS(%s) != Gross(%s)", got.NetPayable, got.TDSAmount, tc.in.Gross)
			}
			if got.SingleLimit != tc.wantSingle || got.MonthlyLimit != tc.wantMonthly || got.AnnualLimit != tc.wantAnnual {
				t.Errorf("limits single=%s monthly=%s annual=%s, want %s/%s/%s", got.SingleLimit, got.MonthlyLimit, got.AnnualLimit, tc.wantSingle, tc.wantMonthly, tc.wantAnnual)
			}
			if got.CumulativeAmount != tc.wantCumulative || got.MonthlyCumulativeAmount != tc.wantMonthlyCumul {
				t.Errorf("cumulatives fy=%s month=%s, want %s/%s", got.CumulativeAmount, got.MonthlyCumulativeAmount, tc.wantCumulative, tc.wantMonthlyCumul)
			}
			if got.StatutoryCode != tc.wantStatCode {
				t.Errorf("StatutoryCode = %q, want %q", got.StatutoryCode, tc.wantStatCode)
			}
			if got.GrossAmount != tc.in.Gross || got.PriorFYTotal != tc.in.PriorFYTotal || got.PriorMonthTotal != tc.in.PriorMonthTotal || got.Section != tc.in.Section || got.FinancialYear != tc.in.FinancialYear {
				t.Errorf("echoed metadata mismatch: %+v", got)
			}
		})
	}

	// Backward compatibility: CalculateTDSWithThreshold must match CalculateTDSWithAggregates with PriorMonthTotal == 0.
	compatSections := []TDSSection{
		TDSSection194CIndividual,
		TDSSection194JProfessional,
		TDSSection194HCommission,
		TDSSection194IPlant,
		TDSSection194ILandBuilding,
		TDSSection194RBenefit,
		TDSSection194QPurchase,
		TDSSection194OECommerce,
	}
	for _, sec := range compatSections {
		gotLegacy, errLegacy := CalculateTDSWithThreshold(NewMoneyFromRupees(60000), NewMoneyFromRupees(50000), sec, indPAN, fy2026)
		gotAgg, errAgg := CalculateTDSWithAggregates(TDSThresholdInput{
			Gross:         NewMoneyFromRupees(60000),
			PriorFYTotal:  NewMoneyFromRupees(50000),
			Section:       sec,
			DeducteePAN:   indPAN,
			FinancialYear: fy2026,
		})
		if errLegacy != nil || errAgg != nil || gotLegacy != gotAgg {
			t.Errorf("backward-compat mismatch for %s: legacy=(%+v,%v) agg=(%+v,%v)", sec, gotLegacy, errLegacy, gotAgg, errAgg)
		}
	}

	// Validation error paths (negative inputs, invalid FY, unsupported section, FY & monthly overflow)
	errCases := []struct {
		name string
		in   TDSThresholdInput
		want error
	}{
		{
			name: "negative gross",
			in:   TDSThresholdInput{Gross: NewMoney(-1), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrNegativeTDSAmount,
		},
		{
			name: "negative prior FY total",
			in:   TDSThresholdInput{Gross: NewMoney(100), PriorFYTotal: NewMoney(-1), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrNegativeTDSAmount,
		},
		{
			name: "negative prior month total on 194I",
			in:   TDSThresholdInput{Gross: NewMoney(100), PriorMonthTotal: NewMoney(-1), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrNegativeTDSAmount,
		},
		{
			name: "negative prior month total on non-monthly section 194J",
			in:   TDSThresholdInput{Gross: NewMoney(100), PriorMonthTotal: NewMoney(-1), Section: TDSSection194JProfessional, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrNegativeTDSAmount,
		},
		{
			name: "zero FY",
			in:   TDSThresholdInput{Gross: NewMoneyFromRupees(60000), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN},
			want: ErrInvalidFinancialYear,
		},
		{
			name: "unsupported section",
			in:   TDSThresholdInput{Gross: NewMoneyFromRupees(60000), Section: TDSSection("UNKNOWN"), DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrUnsupportedTDSSection,
		},
		{
			name: "FY cumulative overflow",
			in:   TDSThresholdInput{Gross: NewMoney(1), PriorFYTotal: NewMoney(math.MaxInt64), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrTDSAmountOverflow,
		},
		{
			name: "monthly cumulative overflow (MaxInt64 + 1)",
			in:   TDSThresholdInput{Gross: NewMoney(1), PriorMonthTotal: NewMoney(math.MaxInt64), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrTDSAmountOverflow,
		},
		{
			name: "monthly cumulative overflow (half+1 + half+1)",
			in:   TDSThresholdInput{Gross: NewMoney(math.MaxInt64/2 + 1), PriorMonthTotal: NewMoney(math.MaxInt64/2 + 1), Section: TDSSection194ILandBuilding, DeducteePAN: validPAN, FinancialYear: fy2026},
			want: ErrTDSAmountOverflow,
		},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := CalculateTDSWithAggregates(tc.in); !errors.Is(err, tc.want) {
				t.Errorf("CalculateTDSWithAggregates(%s) err = %v, want %v", tc.name, err, tc.want)
			}
		})
	}
}

func TestCalculateTDSWithAggregatesZeroAllocs(t *testing.T) {
	fy26 := FinancialYear{Year: 2026}
	exemptIn := TDSThresholdInput{
		Gross:           NewMoneyFromRupees(25000),
		PriorMonthTotal: NewMoneyFromRupees(25000),
		Section:         TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	}
	crossIn := TDSThresholdInput{
		Gross:           NewMoneyFromRupees(30000),
		PriorFYTotal:    NewMoneyFromRupees(30000),
		PriorMonthTotal: NewMoneyFromRupees(30000),
		Section:         TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	}
	subsequentIn := TDSThresholdInput{
		Gross:           NewMoneyFromRupees(15000),
		PriorFYTotal:    NewMoneyFromRupees(60000),
		PriorMonthTotal: NewMoneyFromRupees(60000),
		Section:         TDSSection194IPlant,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	}
	errIn := TDSThresholdInput{
		Gross:           NewMoneyFromRupees(100),
		PriorMonthTotal: NewMoney(-1),
		Section:         TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	}

	checks := []struct {
		name string
		fn   func()
	}{
		{"CalculateBaseTDS", func() { _, _ = CalculateBaseTDS(NewMoneyFromRupees(50000), 1000) }},
		{"CalculateTDS", func() { _, _ = CalculateTDS(NewMoneyFromRupees(50000), TDSSection194ILandBuilding, "ABCCE1234F") }},
		{"TDSThreshold", func() { _, _ = TDSThreshold(TDSSection194ILandBuilding, fy26) }},
		{"CalculateTDSWithThreshold", func() {
			_, _ = CalculateTDSWithThreshold(NewMoneyFromRupees(25000), NewMoneyFromRupees(35000), TDSSection194JProfessional, "ABCCE1234F", fy26)
		}},
		{"CalculateTDSWithAggregates_Exempt", func() { _, _ = CalculateTDSWithAggregates(exemptIn) }},
		{"CalculateTDSWithAggregates_Crossing", func() { _, _ = CalculateTDSWithAggregates(crossIn) }},
		{"CalculateTDSWithAggregates_Subsequent", func() { _, _ = CalculateTDSWithAggregates(subsequentIn) }},
		{"CalculateTDSWithAggregates_Error", func() { _, _ = CalculateTDSWithAggregates(errIn) }},
	}

	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(1000, c.fn)
			if allocs != 0 {
				t.Errorf("%s allocated %.2f allocs/op, want 0", c.name, allocs)
			}
		})
	}
}

func BenchmarkCalculateTDSWithThreshold(b *testing.B) {
	gross := NewMoneyFromRupees(25000)
	prior := NewMoneyFromRupees(35000)
	pan := "ABCCE1234F"
	fy := FinancialYear{Year: 2026}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateTDSWithThreshold(gross, prior, TDSSection194JProfessional, pan, fy); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateTDSWithAggregates(b *testing.B) {
	in := TDSThresholdInput{
		Gross:           NewMoneyFromRupees(30000),
		PriorMonthTotal: NewMoneyFromRupees(30000),
		Section:         TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   FinancialYear{Year: 2026},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateTDSWithAggregates(in); err != nil {
			b.Fatal(err)
		}
	}
}
