package utils

import (
	"flag"
	"fmt"
	"os"
)

func WriteFile(filePath string, data []byte) error {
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
