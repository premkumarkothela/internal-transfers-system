package mocks

import (
	"time"

	"github.com/stretchr/testify/mock"
)

type MockOtpRepo struct {
	mock.Mock
}

func (m *MockOtpRepo) StoreOtp(email, otp string, ttl time.Duration) error {
	args := m.Called(email, otp, ttl)
	return args.Error(0)
}

func (m *MockOtpRepo) ValidateOtp(email, otp string) (bool, error) {
	args := m.Called(email, otp)
	return args.Bool(0), args.Error(1)
}
