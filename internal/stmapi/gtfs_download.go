
package stmapi

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"io"
)

const gtfsURL = "https://www.stm.info/sites/default/files/gtfs/gtfs_stm.zip"

func GetDataset(filePath string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return "", err
	}

	client := http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(gtfsURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("STM returned HTTP %d", resp.StatusCode)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		return "", err
	}

	return filePath, nil
}
