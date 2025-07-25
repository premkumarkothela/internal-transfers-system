package otp_models

type OtpMessage struct {
	Email string `json:"email"`
	Otp   string `json:"otp"`
}
