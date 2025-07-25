package services

import (
	"encoding/json"
	"errors"
	"hc-api-user-service/repository/interfaces"
	otpModels "hc-commons/otp_model"
	mq "hc-utilities/mq/interfaces"
	"hc-utilities/utils"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocking the IOtpRepository Interface ---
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

// --- Mocking the IEventPublisher Interface ---
type MockPublisher struct {
	mock.Mock
}

func (m *MockPublisher) Publish(queueName string, msg []byte) error {
	args := m.Called(queueName, msg)
	return args.Error(0)
}

// --- Inject dependencies into service ---
type TestOtpService struct {
	repo      interfaces.IOtpRepository
	publisher mq.IEventPublisher
}

func NewTestOtpService(repo interfaces.IOtpRepository, publisher mq.IEventPublisher) *OtpService {
	return &OtpService{
		repo: repo,
		// Replace default if needed in your implementation
	}
}

// --- Unit Test: GenerateAndSendOtp ---
func TestGenerateAndSendOtp_Success(t *testing.T) {
	mockRepo := new(MockOtpRepo)
	mockPublisher := new(MockPublisher)
	service := &OtpService{repo: mockRepo}

	email := "test@example.com"
	otp := utils.GenerateOtp()
	mockRepo.On("StoreOtp", email, otp, 10*time.Minute).Return(nil)

	// simulate OTP payload marshaling
	expectedPayload := otpModels.OtpMessage{
		Email: email,
		Otp:   mock.Anything,
	}
	msgBytes, _ := json.Marshal(expectedPayload)
	mockPublisher.On("Publish", "otp_queue", msgBytes).Return(nil)

	err := service.GenerateAndSendOtp(email)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// --- Unit Test: GenerateAndSendOtp Failure to Store OTP ---
func TestGenerateAndSendOtp_StoreOtpFails(t *testing.T) {
	mockRepo := new(MockOtpRepo)
	service := &OtpService{repo: mockRepo}

	email := "fail@example.com"
	mockRepo.On("StoreOtp", email, mock.Anything, 10*time.Minute).
		Return(errors.New("failed to store OTP"))

	err := service.GenerateAndSendOtp(email)
	assert.Error(t, err)
	assert.EqualError(t, err, "failed to store OTP")
}

// --- Unit Test: VerifyOtp ---
func TestVerifyOtp(t *testing.T) {
	mockRepo := new(MockOtpRepo)
	service := &OtpService{repo: mockRepo}

	email := "test@example.com"
	otp := "123456"

	mockRepo.On("ValidateOtp", email, otp).Return(true, nil)

	ok, err := service.VerifyOtp(email, otp)
	assert.NoError(t, err)
	assert.True(t, ok)
	mockRepo.AssertExpectations(t)
}
