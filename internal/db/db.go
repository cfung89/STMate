package db

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"

	"github.com/cfung89/stmate/internal/utils"
)

type DB interface {
	save() error
}

func readDB[T any](filePath string) (T, error) {
	var result T

	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	} else if err != nil {
		return result, err
	}

	if len(bytes.TrimSpace(data)) <= 0 {
		return result, nil
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	return result, nil
}

func writeDB(filePath string, data any) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return utils.WriteFile(filePath, bytes)
}
