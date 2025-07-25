package repository

import (
	"context"
	"fmt"
	"hc-api-user-service/repository/interfaces"
	redis "hc-utilities/redis"
	"time"
)

type otpRepo struct{}

func NewOtpRepository() interfaces.IOtpRepository {
	return &otpRepo{}
}

func (r *otpRepo) StoreOtp(email string, otp string, ttl time.Duration) error {
	key := "otp:" + email
	return redis.Client.Set(context.Background(), key, otp, ttl).Err()
}

func (r *otpRepo) ValidateOtp(email, otp string) (bool, error) {
	val, err := redis.Client.Get(redis.Ctx, "otp:"+email).Result()
	if err != nil {
		return false, fmt.Errorf("OTP expired or invalid")
	}
	return val == otp, nil
}

/*func (r *otpRepo) GetOtp(email string) (string, error) {
	key := "otp:" + email
	return redis.Client.Get(context.Background(), key).Result()
}*/
