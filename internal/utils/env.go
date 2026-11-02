package utils

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func getEnvVar(varName string) (string, error) {
	port := os.Getenv(varName)
	if port == "" {
		return "", fmt.Errorf("Environment variable '%s' not found", varName)
	}
	return port, nil
}

// Reads a local .env file and sets environment variables.
func LoadEnv(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	lineNum := 1
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			lineNum++
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			log.Printf("Invalid line %d in .env file\n", lineNum)
			lineNum++
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		val = strings.Trim(val, `"'`)

		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}

		lineNum++
	}

	return scanner.Err()
}
