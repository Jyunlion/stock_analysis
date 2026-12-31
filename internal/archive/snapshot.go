package archive

import (
	"bufio"
	"crypto/sha256"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func Save(path string, ds *market.Dataset) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	file, err := os.Create(temporary)
	if err != nil {
		return err
	}
	writer := bufio.NewWriterSize(file, 1<<20)
	if err := gob.NewEncoder(writer).Encode(ds); err != nil {
		_ = file.Close()
		return fmt.Errorf("encode dataset: %w", err)
	}
	if err := writer.Flush(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func Fingerprint(ds *market.Dataset) (string, error) {
	digest := sha256.New()
	writer := bufio.NewWriterSize(digest, 1<<20)
	encoder := json.NewEncoder(writer)
	if err := encoder.Encode(ds.Days); err != nil {
		return "", fmt.Errorf("fingerprint days: %w", err)
	}
	for _, code := range sortedKeys(ds.Instruments) {
		if err := encoder.Encode(ds.Instruments[code]); err != nil {
			return "", fmt.Errorf("fingerprint %s: %w", code, err)
		}
	}
	if err := writer.Flush(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

func Load(path string) (*market.Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	var ds market.Dataset
	if err := gob.NewDecoder(bufio.NewReaderSize(file, 1<<20)).Decode(&ds); err != nil {
		return nil, fmt.Errorf("decode dataset: %w", err)
	}
	return &ds, ds.Validate()
}
