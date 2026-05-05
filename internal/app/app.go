package app

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/search"
	"github.com/millenxs/rinha-de-backend-2026-go/internal/vector"
)

type App struct {
	Vectorizer *vector.Vectorizer
	Index      *search.Index
}

func Load(resourceDir string) (*App, error) {
	norm, err := vector.LoadNormalization(filepath.Join(resourceDir, "normalization.json"))
	if err != nil {
		return nil, err
	}
	if err := vector.ValidateNormalization(norm); err != nil {
		return nil, err
	}
	mccRisk, err := vector.LoadMCCRisk(filepath.Join(resourceDir, "mcc_risk.json"))
	if err != nil {
		return nil, err
	}

	references := filepath.Join(resourceDir, "references.json.gz")
	idx, err := search.LoadGzipJSON(references)
	if err != nil {
		return nil, err
	}
	if idx.Len() == 0 {
		return nil, errors.New("reference index is empty")
	}

	return &App{
		Vectorizer: vector.NewVectorizer(norm, mccRisk),
		Index:      idx,
	}, nil
}

func LoadForDev(resourceDir string) (*App, error) {
	if _, err := os.Stat(filepath.Join(resourceDir, "references.json.gz")); err == nil {
		return Load(resourceDir)
	}

	norm, err := vector.LoadNormalization(filepath.Join(resourceDir, "normalization.json"))
	if err != nil {
		return nil, err
	}
	mccRisk, err := vector.LoadMCCRisk(filepath.Join(resourceDir, "mcc_risk.json"))
	if err != nil {
		return nil, err
	}
	idx, err := search.LoadPlainJSON(filepath.Join(resourceDir, "example-references.json"))
	if err != nil {
		return nil, err
	}
	if idx.Len() == 0 {
		return nil, errors.New("reference index is empty")
	}
	return &App{
		Vectorizer: vector.NewVectorizer(norm, mccRisk),
		Index:      idx,
	}, nil
}
