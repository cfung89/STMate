package cli

const tokenPath = "db/token.json"

type loginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	Expiry  string `json:"expiry"`
}
