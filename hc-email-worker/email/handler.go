/*package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"hc-utilities/mail"
	"hc-utilities/mq"
	"log"
)

type EmailPayload struct {
	ToEmail string `json:"toEmail"`
	OTP     string `json:"otp"`
}

func StartConsumer() {
	mq.Subscribe("email-otp", handleMessage)
}

func handleMessage(ctx context.Context, msg []byte) error {
	var payload EmailPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		log.Printf("❌ Failed to unmarshal message: %v", err)
		return err
	}

	// Send OTP Email
	err := email.SendOtpEmail(payload.ToEmail, payload.OTP)
	if err != nil {
		log.Printf("❌ Failed to send email to %s: %v", payload.ToEmail, err)
		return err
	}

	fmt.Printf("✅ Email sent successfully to %s", payload.ToEmail)
	return nil
}
*/

package email

import (
	"encoding/json"
	"fmt"
	models "hc-commons/otp_model"
	mail "hc-utilities/mail"
	"log"
	"os"
)

func SendOtpEmail(body []byte) {
	var msg models.OtpMessage
	err := json.Unmarshal(body, &msg)
	if err != nil {
		log.Printf("❌ Failed to parse OTP message: %v", err)
		return
	}

	subject := "Your OTP Code"
	content := fmt.Sprintf("Dear user,\n\nYour OTP is: %s\n\nThanks,\nTask Management Team", msg.Otp)

	cfg := &mail.SmtpConfig{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		Username: os.Getenv("SMTP_USERNAME"),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     os.Getenv("SMTP_FROM"),
	}
	log.Printf(cfg.From, cfg.Host, cfg.Password, cfg.Port, cfg.Username, "++++++++++++++++++++++++")

	sender := mail.NewSmtpSender(cfg)

	if err := sender.SendEmail(msg.Email, subject, content); err != nil {
		log.Printf("❌ Failed to send email to %s: %v", msg.Email, err)
	} else {
		log.Printf("✅ OTP email sent to %s", msg.Email)
	}
}
