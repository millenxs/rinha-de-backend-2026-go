package main

import (
	"encoding/json"
	"math/rand"
	"os"
	"strconv"
	"time"
)

type Root struct {
	Stats   Stats   `json:"stats"`
	Entries []Entry `json:"entries"`
}

type Stats struct {
	Total        int     `json:"total"`
	FraudCount   int     `json:"fraud_count"`
	FraudRate    float64 `json:"fraud_rate"`
	LegitCount   int     `json:"legit_count"`
	LegitRate    float64 `json:"legit_rate"`
	EdgeCaseRate float64 `json:"edge_case_rate"`
}

type Entry struct {
	ExpectedApproved bool    `json:"expected_approved"`
	Request          Request `json:"request"`
}

type Request struct {
	ID              string           `json:"id"`
	Transaction     Transaction      `json:"transaction"`
	Customer        Customer         `json:"customer"`
	Merchant        Merchant         `json:"merchant"`
	Terminal        Terminal         `json:"terminal"`
	LastTransaction *LastTransaction `json:"last_transaction"`
}

type Transaction struct {
	Amount       float64 `json:"amount"`
	Installments int     `json:"installments"`
	RequestedAt  string  `json:"requested_at"`
}

type Customer struct {
	AvgAmount      float64  `json:"avg_amount"`
	TxCount24h     int      `json:"tx_count_24h"`
	KnownMerchants []string `json:"known_merchants"`
}

type Merchant struct {
	ID        string  `json:"id"`
	MCC       string  `json:"mcc"`
	AvgAmount float64 `json:"avg_amount"`
}

type Terminal struct {
	IsOnline    bool    `json:"is_online"`
	CardPresent bool    `json:"card_present"`
	KmFromHome  float64 `json:"km_from_home"`
}

type LastTransaction struct {
	Timestamp     string  `json:"timestamp"`
	KmFromCurrent float64 `json:"km_from_current"`
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	total := envInt("TEST_TOTAL", 5000)
	fraudCount := 0
	entries := make([]Entry, 0, total)

	now := time.Now().UTC()

	for i := 1; i <= total; i++ {
		isFraud := i%5 == 0
		if isFraud {
			fraudCount++
		}

		amount := randRange(rng, 10, 190)
		installments := rng.Intn(3) + 1
		kmHome := randRange(rng, 0.1, 35)
		knownMerchants := []string{"MERC-003", "MERC-016", "MERC-022"}
		merchantID := merchantCode(rng.Intn(79) + 1)
		mcc := pick(rng, []string{"5411", "5812", "5499", "5541", "5912"})
		merchantAvg := randRange(rng, 15, 170)
		customerAvg := randRange(rng, 20, 220)
		txCount24h := rng.Intn(7) + 1
		isOnline := true
		cardPresent := true

		if isFraud {
			amount = randRange(rng, 600, 2000)
			installments = rng.Intn(7) + 6
			kmHome = randRange(rng, 120, 1000)
			knownMerchants = []string{"MERC-016"}
			merchantID = merchantCode(rng.Intn(299) + 700)
			mcc = pick(rng, []string{"7995", "6051", "4829"})
			merchantAvg = randRange(rng, 200, 700)
			customerAvg = randRange(rng, 30, 150)
			txCount24h = rng.Intn(13) + 8
			cardPresent = false
		}

		requestedAt := now.Add(-time.Duration(rng.Intn(172800)) * time.Second).Format(time.RFC3339)

		var lastTx *LastTransaction
		if rng.Intn(100) < 60 {
			lastTx = &LastTransaction{
				Timestamp:     now.Add(-time.Duration(rng.Intn(6900)+300) * time.Second).Format(time.RFC3339),
				KmFromCurrent: randRange(rng, 0, 400),
			}
		}

		entry := Entry{
			ExpectedApproved: !isFraud,
			Request: Request{
				ID: "tx-" + leftPad(i, 6),
				Transaction: Transaction{
					Amount:       amount,
					Installments: installments,
					RequestedAt:  requestedAt,
				},
				Customer: Customer{
					AvgAmount:      customerAvg,
					TxCount24h:     txCount24h,
					KnownMerchants: knownMerchants,
				},
				Merchant: Merchant{
					ID:        merchantID,
					MCC:       mcc,
					AvgAmount: merchantAvg,
				},
				Terminal: Terminal{
					IsOnline:    isOnline,
					CardPresent: cardPresent,
					KmFromHome:  kmHome,
				},
				LastTransaction: lastTx,
			},
		}

		entries = append(entries, entry)
	}

	legitCount := total - fraudCount
	root := Root{
		Stats: Stats{
			Total:        total,
			FraudCount:   fraudCount,
			FraudRate:    100.0 * float64(fraudCount) / float64(total),
			LegitCount:   legitCount,
			LegitRate:    100.0 * float64(legitCount) / float64(total),
			EdgeCaseRate: 5.0,
		},
		Entries: entries,
	}

	f, err := os.Create("test/test-data.json")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(root); err != nil {
		panic(err)
	}
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func randRange(rng *rand.Rand, min, max float64) float64 {
	return float64(int((min+rng.Float64()*(max-min))*100)) / 100
}

func pick(rng *rand.Rand, values []string) string {
	return values[rng.Intn(len(values))]
}

func merchantCode(n int) string {
	return "MERC-" + leftPad(n, 3)
}

func leftPad(n, width int) string {
	s := itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
