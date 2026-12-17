package handler

type errorResponse struct {
	Error string `json:"error" example:"Invalid request body"`
}

type messageResponse struct {
	Message string `json:"message" example:"User registered successfully"`
}

type tokenResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

type balanceResponse struct {
	Balance map[string]float64 `json:"balance"`
}

type operationResponse struct {
	Message    string             `json:"message" example:"Account topped up successfully"`
	NewBalance map[string]float64 `json:"new_balance"`
}

type ratesResponse struct {
	Rates map[string]float64 `json:"rates"`
}

type exchangeResponse struct {
	Message         string             `json:"message" example:"Exchange successful"`
	ExchangedAmount float64            `json:"exchanged_amount" example:"85"`
	NewBalance      map[string]float64 `json:"new_balance"`
}
