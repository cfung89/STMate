package server

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type StationAccessibility struct {
	StationName      string
	HasElevator      bool
	HasEscalatorUp   bool
	HasEscalatorDown bool
}

func GetAccessibilityInfo(filePath string, targetStation string) (StationAccessibility, error) {
	var accessibility StationAccessibility

	file, err := os.Open(filePath)
	if err != nil {
		return accessibility, fmt.Errorf("An error has occurred; accessibility information is unavailable for this station.")
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// read and skip the header row (station_name,has_elevator,has_escalator_up,has_escalator_down)
	_, err = reader.Read()
	if err != nil {
		return accessibility, fmt.Errorf("An error has occurred; accessibility information is unavailable for this station.")
	}

	normalizedTarget := strings.ToLower(strings.TrimSpace(targetStation))

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return accessibility, fmt.Errorf("An error has occurred; accessibility information is unavailable for this station.")
		}

		normalizedRecordName := strings.ToLower(strings.TrimSpace(record[0]))

		if normalizedRecordName == normalizedTarget {
			hasElevator, errEle := strconv.ParseBool(strings.TrimSpace(record[1]))
			hasEscalatorUp, errUp := strconv.ParseBool(strings.TrimSpace(record[2]))
			hasEscalatorDown, errDown := strconv.ParseBool(strings.TrimSpace(record[3]))

			if errEle != nil || errUp != nil || errDown != nil {
				return accessibility, fmt.Errorf("An error has occurred; accessibility information is unavailable for this station.")
			}

			accessibility.StationName = record[0]
			accessibility.HasElevator = hasElevator
			accessibility.HasEscalatorUp = hasEscalatorUp
			accessibility.HasEscalatorDown = hasEscalatorDown
			return accessibility, nil
		}
	}

	return accessibility, fmt.Errorf("Station not found.")
}
