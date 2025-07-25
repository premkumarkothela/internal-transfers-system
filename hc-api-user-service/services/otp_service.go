package services

import (
	"encoding/json"
	"fmt"
	"hc-api-user-service/repository"
	"hc-api-user-service/repository/interfaces"
	otpModels "hc-commons/otp_model"
	mq "hc-utilities/mq"
	utils "hc-utilities/utils"
	"time"
)

type OtpService struct {
	repo interfaces.IOtpRepository
}

func NewOtpService() *OtpService {
	return &OtpService{
		repo: repository.NewOtpRepository(),
	}
}

func (s *OtpService) GenerateAndSendOtp(email string) error {
	//  Generate 6-digit OTP
	otp := utils.GenerateOtp()
	//	repo := repository.NewOtpRepository()
	if err := s.repo.StoreOtp(email, otp, 10*time.Minute); err != nil {
		return err
	}
	//  Send OTP via RabbitMQ (or fallback to log/SMTP for now)
	/*emailPayload := map[string]string{
		"to":      email,
		"subject": "Your OTP Code",
		"body":    fmt.Sprintf("Your OTP is: %s", otp),
	}

	message, _ := json.Marshal(emailPayload)
	/*err = rabbitmqutils.Publish("email_queue", message)
	if err != nil {
		return err
	}*/
	//fmt.Println(message)
	//return mq.PublishOtpMessage(email, otp)
	message := otpModels.OtpMessage{
		Email: email,
		Otp:   otp,
	}
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal OTP message: %w", err)
	}
	publisher := mq.NewEventPublisher()
	fmt.Println(message)
	return publisher.Publish("otp_queue", msgBytes)
	//publisher := mq.NewEventPublisher()
	//return publisher.Publish("otp_queue", []byte(`{"email": "prem@gmail.com", "otp": otp}`))
}
func (s *OtpService) VerifyOtp(email, otp string) (bool, error) {
	return s.repo.ValidateOtp(email, otp)
}
