package search

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"sort"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/vector"
)

const kNearest = 5
const expectedReferenceCount = 3_000_000

type Index struct {
	vectors []int8
	labels  []byte
	buckets []bucketEntry
}

type bucketEntry struct {
	key uint16
	row int32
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

	idx := &Index{
		vectors: make([]int8, 0, expectedReferenceCount*vector.Dimensions),
		labels:  make([]byte, 0, expectedReferenceCount),
	}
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
	idx.buildBuckets()
	return idx, nil
}

func (idx *Index) Len() int {
	return len(idx.labels)
}

func (idx *Index) FraudScore(ctx context.Context, query [vector.Dimensions]float64) (float64, bool) {
	if len(idx.labels) == 0 {
		return 0, true
	}

	q := quantizeVector(query)
	bestDist := [kNearest]int32{}
	bestFraud := [kNearest]byte{}
	for i := range bestDist {
		bestDist[i] = math.MaxInt32
	}

	scanned := 0
	qkey := bucketKey(q)
	idx.scanBucketCandidates(ctx, qkey, q, &bestDist, &bestFraud, &scanned)
	if scanned < 5 && len(idx.labels) < 10_000 {
		idx.scanAll(ctx, q, &bestDist, &bestFraud, &scanned)
	}
	if scanned < 5 {
		return 0, false
	}

	frauds := 0
	limit := kNearest
	if len(idx.labels) < limit {
		limit = len(idx.labels)
	}
	for i := 0; i < limit; i++ {
		frauds += int(bestFraud[i])
	}
	return float64(frauds) / float64(kNearest), true
}

func (idx *Index) scanBucketCandidates(ctx context.Context, qkey uint16, q [vector.Dimensions]int8, bestDist *[kNearest]int32, bestFraud *[kNearest]byte, scanned *int) {
	bins := unpackKey(qkey)
	for d0 := -1; d0 <= 1; d0++ {
		for d1 := -1; d1 <= 1; d1++ {
			for d2 := -1; d2 <= 1; d2++ {
				for d3 := -1; d3 <= 1; d3++ {
					key, ok := neighborKey(bins, [4]int{d0, d1, d2, d3})
					if !ok {
						continue
					}
					idx.scanBucket(ctx, key, q, bestDist, bestFraud, scanned)
				}
			}
		}
	}
}

func (idx *Index) scanBucket(ctx context.Context, key uint16, q [vector.Dimensions]int8, bestDist *[kNearest]int32, bestFraud *[kNearest]byte, scanned *int) {
	start := sort.Search(len(idx.buckets), func(i int) bool {
		return idx.buckets[i].key >= key
	})
	for i := start; i < len(idx.buckets) && idx.buckets[i].key == key; i++ {
		if *scanned&4095 == 0 {
			select {
			case <-ctx.Done():
				return
			default:
			}
		}
		row := int(idx.buckets[i].row)
		label := idx.labels[row]
		if row&4095 == 0 {
			select {
			case <-ctx.Done():
				return
			default:
			}
		}
		start := row * vector.Dimensions
		dist := squaredDistance(q[:], idx.vectors[start:start+vector.Dimensions], bestDist[kNearest-1])
		*scanned++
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
}

func (idx *Index) scanAll(ctx context.Context, q [vector.Dimensions]int8, bestDist *[kNearest]int32, bestFraud *[kNearest]byte, scanned *int) {
	for row, label := range idx.labels {
		if row&4095 == 0 {
			select {
			case <-ctx.Done():
				return
			default:
			}
		}
		start := row * vector.Dimensions
		dist := squaredDistance(q[:], idx.vectors[start:start+vector.Dimensions], bestDist[kNearest-1])
		*scanned++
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
}

func quantizeVector(values [vector.Dimensions]float64) [vector.Dimensions]int8 {
	var out [vector.Dimensions]int8
	for i, value := range values {
		out[i] = quantize(value)
	}
	return out
}

func quantize(value float64) int8 {
	if value <= -1 {
		return math.MinInt8
	}
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return int8(math.Round(value * math.MaxInt8))
}

func squaredDistance(a, b []int8, stopAt int32) int32 {
	var sum int32
	for i := 0; i < vector.Dimensions; i++ {
		d := int32(a[i]) - int32(b[i])
		sum += d * d
		if sum >= stopAt {
			return sum
		}
	}
	return sum
}

func (idx *Index) buildBuckets() {
	idx.buckets = make([]bucketEntry, len(idx.labels))
	for row := range idx.labels {
		start := row * vector.Dimensions
		var v [vector.Dimensions]int8
		copy(v[:], idx.vectors[start:start+vector.Dimensions])
		idx.buckets[row] = bucketEntry{key: bucketKey(v), row: int32(row)}
	}
	sort.Slice(idx.buckets, func(i, j int) bool {
		return idx.buckets[i].key < idx.buckets[j].key
	})
}

func bucketKey(v [vector.Dimensions]int8) uint16 {
	return uint16(bucketBin(v[0])) |
		uint16(bucketBin(v[2]))<<4 |
		uint16(bucketBin(v[7]))<<8 |
		uint16(bucketBin(v[8]))<<12
}

func bucketBin(value int8) int {
	if value < 0 {
		return 0
	}
	return int(value) * 15 / math.MaxInt8
}

func unpackKey(key uint16) [4]int {
	return [4]int{
		int(key & 0xF),
		int((key >> 4) & 0xF),
		int((key >> 8) & 0xF),
		int((key >> 12) & 0xF),
	}
}

func neighborKey(base [4]int, delta [4]int) (uint16, bool) {
	var bins [4]int
	for i := range bins {
		bin := base[i] + delta[i]
		if bin < 0 || bin > 15 {
			return 0, false
		}
		bins[i] = bin
	}
	return uint16(bins[0]) | uint16(bins[1])<<4 | uint16(bins[2])<<8 | uint16(bins[3])<<12, true
}
