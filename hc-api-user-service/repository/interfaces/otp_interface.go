package interfaces

import "time"

type IOtpRepository interface {
	StoreOtp(email string, otp string, ttl time.Duration) error
	ValidateOtp(email string, otp string) (bool, error)
}
