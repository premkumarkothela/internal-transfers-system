package errorutil

type ApplMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type StandardResponse struct {
	Status        int           `json:"status"`
	ResponseCodes []ApplMessage `json:"responseCodes"`
	Payload       interface{}   `json:"payload,omitempty"`
}
