package cli

import "github.com/cfung89/stmate/internal/stm"

const tokenPath = "db/token.json"

type loginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	Expiry  string `json:"expiry"`
}

type accessibilityResponse struct {
	stm.StationAccessibility
	Message string `json:"message"`
}
