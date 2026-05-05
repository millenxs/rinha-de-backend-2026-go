package vector

import (
	"math"
	"testing"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/domain"
)

func TestVectorizeOfficialLegitExample(t *testing.T) {
	v := NewVectorizer(testNorm(), map[string]float64{"5411": 0.15})
	got, err := v.Vectorize(domain.FraudRequest{
		ID: "tx-1329056812",
		Transaction: domain.Transaction{
			Amount: 41.12, Installments: 2, RequestedAt: "2026-03-11T18:45:53Z",
		},
		Customer: domain.Customer{
			AvgAmount: 82.24, TxCount24h: 3, KnownMerchants: []string{"MERC-003", "MERC-016"},
		},
		Merchant: domain.Merchant{
			ID: "MERC-016", MCC: "5411", AvgAmount: 60.25,
		},
		Terminal: domain.Terminal{
			IsOnline: false, CardPresent: true, KmFromHome: 29.23,
		},
		LastTransaction: nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	want := [Dimensions]float64{0.004112, 0.166666, 0.05, 0.782608, 0.333333, -1, -1, 0.02923, 0.15, 0, 1, 0, 0.15, 0.006025}
	assertVectorClose(t, got, want, 0.0001)
}

func TestVectorizeUnknownMCCAndMerchant(t *testing.T) {
	v := NewVectorizer(testNorm(), map[string]float64{})
	got, err := v.Vectorize(domain.FraudRequest{
		Transaction: domain.Transaction{Amount: 100, Installments: 1, RequestedAt: "2026-03-16T00:00:00Z"},
		Customer:    domain.Customer{AvgAmount: 100, TxCount24h: 1, KnownMerchants: []string{"MERC-001"}},
		Merchant:    domain.Merchant{ID: "MERC-404", MCC: "0000", AvgAmount: 100},
		Terminal:    domain.Terminal{KmFromHome: 1},
		LastTransaction: &domain.LastTransaction{
			Timestamp: "2026-03-15T23:30:00Z", KmFromCurrent: 42,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if got[4] != 0 {
		t.Fatalf("monday should be 0, got %v", got[4])
	}
	if got[5] != 30.0/1440.0 {
		t.Fatalf("minutes since last tx = %v", got[5])
	}
	if got[11] != 1 {
		t.Fatalf("unknown merchant = %v", got[11])
	}
	if got[12] != 0.5 {
		t.Fatalf("default MCC risk = %v", got[12])
	}
}

func testNorm() Normalization {
	return Normalization{
		MaxAmount:            10000,
		MaxInstallments:      12,
		AmountVsAvgRatio:     10,
		MaxMinutes:           1440,
		MaxKM:                1000,
		MaxTxCount24h:        20,
		MaxMerchantAvgAmount: 10000,
	}
}

func assertVectorClose(t *testing.T, got, want [Dimensions]float64, tolerance float64) {
	t.Helper()
	for i := range got {
		if math.Abs(got[i]-want[i]) > tolerance {
			t.Fatalf("dimension %d: got %v, want %v", i, got[i], want[i])
		}
	}
}
