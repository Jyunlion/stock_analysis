package model

import (
	"encoding/gob"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

func Save(path string, models *WalkForward) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".models-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	if err := errors.Join(gob.NewEncoder(file).Encode(models), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func Load(path string) (*WalkForward, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	models := &WalkForward{}
	if err := gob.NewDecoder(file).Decode(models); err != nil {
		return nil, err
	}
	if !slices.Equal(models.Features, FeatureNames) && !slices.Equal(models.Features, MarketAwareConfig().Features) {
		return nil, errors.New("model was trained with different features")
	}
	return models, nil
}
