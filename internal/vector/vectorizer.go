package vector

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/domain"
)

const Dimensions = 14

type Normalization struct {
	MaxAmount            float64 `json:"max_amount"`
	MaxInstallments      float64 `json:"max_installments"`
	AmountVsAvgRatio     float64 `json:"amount_vs_avg_ratio"`
	MaxMinutes           float64 `json:"max_minutes"`
	MaxKM                float64 `json:"max_km"`
	MaxTxCount24h        float64 `json:"max_tx_count_24h"`
	MaxMerchantAvgAmount float64 `json:"max_merchant_avg_amount"`
}

type Vectorizer struct {
	norm    Normalization
	mccRisk map[string]float64
}

func NewVectorizer(norm Normalization, mccRisk map[string]float64) *Vectorizer {
	return &Vectorizer{norm: norm, mccRisk: mccRisk}
}

func LoadNormalization(path string) (Normalization, error) {
	var n Normalization
	b, err := os.ReadFile(path)
	if err != nil {
		return n, err
	}
	if err := json.Unmarshal(b, &n); err != nil {
		return n, err
	}
	return n, nil
}

func LoadMCCRisk(path string) (map[string]float64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var risk map[string]float64
	if err := json.Unmarshal(b, &risk); err != nil {
		return nil, err
	}
	return risk, nil
}

func (v *Vectorizer) Vectorize(req domain.FraudRequest) ([Dimensions]float64, error) {
	var out [Dimensions]float64

	requestedAt, err := time.Parse(time.RFC3339, req.Transaction.RequestedAt)
	if err != nil {
		return out, err
	}
	requestedAt = requestedAt.UTC()

	out[0] = clamp(req.Transaction.Amount / v.norm.MaxAmount)
	out[1] = clamp(float64(req.Transaction.Installments) / v.norm.MaxInstallments)
	out[2] = clamp(safeDiv(req.Transaction.Amount, req.Customer.AvgAmount) / v.norm.AmountVsAvgRatio)
	out[3] = float64(requestedAt.Hour()) / 23
	out[4] = float64(dayOfWeekMondayZero(requestedAt)) / 6

	if req.LastTransaction == nil {
		out[5] = -1
		out[6] = -1
	} else {
		lastAt, err := time.Parse(time.RFC3339, req.LastTransaction.Timestamp)
		if err != nil {
			return out, err
		}
		minutes := requestedAt.Sub(lastAt.UTC()).Minutes()
		out[5] = clamp(minutes / v.norm.MaxMinutes)
		out[6] = clamp(req.LastTransaction.KmFromCurrent / v.norm.MaxKM)
	}

	out[7] = clamp(req.Terminal.KmFromHome / v.norm.MaxKM)
	out[8] = clamp(float64(req.Customer.TxCount24h) / v.norm.MaxTxCount24h)
	if req.Terminal.IsOnline {
		out[9] = 1
	}
	if req.Terminal.CardPresent {
		out[10] = 1
	}
	if !contains(req.Customer.KnownMerchants, req.Merchant.ID) {
		out[11] = 1
	}
	out[12] = v.mccRiskValue(req.Merchant.MCC)
	out[13] = clamp(req.Merchant.AvgAmount / v.norm.MaxMerchantAvgAmount)

	return out, nil
}

func (v *Vectorizer) mccRiskValue(mcc string) float64 {
	if risk, ok := v.mccRisk[mcc]; ok {
		return risk
	}
	return 0.5
}

func dayOfWeekMondayZero(t time.Time) int {
	switch t.Weekday() {
	case time.Monday:
		return 0
	case time.Tuesday:
		return 1
	case time.Wednesday:
		return 2
	case time.Thursday:
		return 3
	case time.Friday:
		return 4
	case time.Saturday:
		return 5
	default:
		return 6
	}
}

func clamp(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func safeDiv(n, d float64) float64 {
	if d == 0 {
		return 1
	}
	return n / d
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func ValidateNormalization(n Normalization) error {
	if n.MaxAmount <= 0 || n.MaxInstallments <= 0 || n.AmountVsAvgRatio <= 0 ||
		n.MaxMinutes <= 0 || n.MaxKM <= 0 || n.MaxTxCount24h <= 0 ||
		n.MaxMerchantAvgAmount <= 0 {
		return errors.New("normalization constants must be positive")
	}
	return nil
}
