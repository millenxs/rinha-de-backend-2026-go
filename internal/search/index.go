package search

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/vector"
)

const kNearest = 5

type Index struct {
	vectors []int16
	labels  []byte
}

type referenceRecord struct {
	Vector []float64 `json:"vector"`
	Label  string    `json:"label"`
}

func LoadGzipJSON(path string) (*Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	return loadJSON(gz)
}

func LoadPlainJSON(path string) (*Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return loadJSON(f)
}

func loadJSON(r io.Reader) (*Index, error) {
	dec := json.NewDecoder(r)
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return nil, errors.New("references must be a JSON array")
	}

	idx := &Index{}
	for dec.More() {
		var rec referenceRecord
		if err := dec.Decode(&rec); err != nil {
			return nil, err
		}
		if len(rec.Vector) != vector.Dimensions {
			return nil, errors.New("reference vector must have 14 dimensions")
		}
		for _, value := range rec.Vector {
			idx.vectors = append(idx.vectors, quantize(value))
		}
		switch rec.Label {
		case "fraud":
			idx.labels = append(idx.labels, 1)
		case "legit":
			idx.labels = append(idx.labels, 0)
		default:
			return nil, errors.New("reference label must be fraud or legit")
		}
	}
	return idx, nil
}

func (idx *Index) Len() int {
	return len(idx.labels)
}

func (idx *Index) FraudScore(query [vector.Dimensions]float64) float64 {
	if len(idx.labels) == 0 {
		return 0
	}

	q := quantizeVector(query)
	bestDist := [kNearest]int64{}
	bestFraud := [kNearest]byte{}
	for i := range bestDist {
		bestDist[i] = math.MaxInt64
	}

	for row, label := range idx.labels {
		start := row * vector.Dimensions
		dist := squaredDistance(q[:], idx.vectors[start:start+vector.Dimensions], bestDist[kNearest-1])
		if dist >= bestDist[kNearest-1] {
			continue
		}
		pos := kNearest - 1
		for pos > 0 && dist < bestDist[pos-1] {
			bestDist[pos] = bestDist[pos-1]
			bestFraud[pos] = bestFraud[pos-1]
			pos--
		}
		bestDist[pos] = dist
		bestFraud[pos] = label
	}

	frauds := 0
	limit := kNearest
	if len(idx.labels) < limit {
		limit = len(idx.labels)
	}
	for i := 0; i < limit; i++ {
		frauds += int(bestFraud[i])
	}
	return float64(frauds) / float64(kNearest)
}

func quantizeVector(values [vector.Dimensions]float64) [vector.Dimensions]int16 {
	var out [vector.Dimensions]int16
	for i, value := range values {
		out[i] = quantize(value)
	}
	return out
}

func quantize(value float64) int16 {
	if value <= -1 {
		return math.MinInt16
	}
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return int16(math.Round(value * math.MaxInt16))
}

func squaredDistance(a, b []int16, stopAt int64) int64 {
	var sum int64
	for i := 0; i < vector.Dimensions; i++ {
		d := int64(a[i]) - int64(b[i])
		sum += d * d
		if sum >= stopAt {
			return sum
		}
	}
	return sum
}
