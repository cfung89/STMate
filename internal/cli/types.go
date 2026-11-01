package cli

import "time"

const tokenPath = "db/token.json"

type loginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	Expiry  string `json:"expiry"`
}

type arrivalsResponse struct {
	Source            string   `json:"source"`
	Station           string   `json:"station"`
	Line              string   `json:"line"`
	SelectionRequired bool     `json:"selection_required"`
	AvailableLines    []string `json:"available_lines"`
	Message           string   `json:"message"`
	Directions        []struct {
		Destination string      `json:"destination"`
		Arrivals    []time.Time `json:"arrivals"`
		Message     string      `json:"message"`
	} `json:"directions"`
}
