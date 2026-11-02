package stm

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/cfung89/stmate/internal/utils"
)

type AccessibilityMap map[string]StationAccessibility

type StationAccessibility struct {
	StationName      string `json:"station_name"`
	HasElevator      bool   `json:"has_elevator"`
	HasEscalatorUp   bool   `json:"has_escalator_up"`
	HasEscalatorDown bool   `json:"has_escalator_down"`
	DataUnavailable  bool   `json:"data_unavailable"`

}

// Reads CSV data and populates the Accessibility map.
func GetAccessibilityMap(filePath string) (AccessibilityMap, error) {
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		accessibilityMap, err := parseAccessibilityCSV("data/stm_station_accessibility.csv")
		if err != nil {
			return nil, err
		}
		data, err = json.MarshalIndent(accessibilityMap, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("Failed to marshal AccessibilityMap: %w", err)
		}
		return accessibilityMap, utils.WriteFile(filePath, data)
	}
	if err != nil {
		return nil, err
	}

	var accessibilityMap AccessibilityMap
	if err := json.Unmarshal(data, &accessibilityMap); err != nil {
		return nil, err
	}

	return accessibilityMap, nil
}

func parseAccessibilityCSV(filePath string) (AccessibilityMap, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read header row
	headerRow, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("Failed to read CSV header: %w", err)
	}

	// Map column names to their index positions
	header := make(map[string]int)
	for i, name := range headerRow {
		header[strings.TrimSpace(name)] = i
	}

	accessibilityMap := make(AccessibilityMap)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("Failed to read CSV row: %w", err)
		}

		stationName := utils.GetCSVCol(header, row, "station_name")
		if stationName == "" {
			continue
		}

		hasElevator, _ := strconv.ParseBool(utils.GetCSVCol(header, row, "has_elevator"))
		hasEscalatorUp, _ := strconv.ParseBool(utils.GetCSVCol(header, row, "has_escalator_up"))
		hasEscalatorDown, _ := strconv.ParseBool(utils.GetCSVCol(header, row, "has_escalator_down"))

		accessibilityMap[stationName] = StationAccessibility{
			StationName:      stationName,
			HasElevator:      hasElevator,
			HasEscalatorUp:   hasEscalatorUp,
			HasEscalatorDown: hasEscalatorDown,
		}
	}

	return accessibilityMap, nil
}
