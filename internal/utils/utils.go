package utils

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func WriteFile(filePath string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	tempFile := filePath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return err
	}
	return os.Rename(tempFile, filePath)
}

func CheckRequiredFlags(cmd *flag.FlagSet, requiredFlags []string) error {
	providedFlags := make(map[string]bool)
	cmd.Visit(func(f *flag.Flag) {
		providedFlags[f.Name] = true
	})
	for _, name := range requiredFlags {
		if !providedFlags[name] {
			return fmt.Errorf("missing required flag: --%s", name)
		}
	}
	return nil
}

func GetAPIKey() (string, error) {
	return getEnvVar("STMATE_API_KEY")
}

func GetCSVCol(header map[string]int, row []string, column string) string {
	index, ok := header[column]
	if !ok || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
