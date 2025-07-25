package mailer

import (
	"fmt"
	"hc-utilities/mail/mailer"
	"net/smtp"
)

type SmtpSender struct {
	Config *SmtpConfig
}

func NewSmtpSender(cfg *SmtpConfig) mailer.EmailSender {
	return &SmtpSender{Config: cfg}
}

func (s *SmtpSender) SendEmail(to, subject, body string) error {
	auth := smtp.PlainAuth("", s.Config.Username, s.Config.Password, s.Config.Host)

	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Content-Type: text/plain; charset=\"utf-8\"\r\n" +
		"\r\n" + body + "\r\n")

	addr := fmt.Sprintf("%s:%s", s.Config.Host, s.Config.Port)

	err := smtp.SendMail(addr, auth, s.Config.From, []string{to}, msg)
	if err != nil {
		return fmt.Errorf(" failed to send email to : %w", err)
	}

	fmt.Println(" Email sent to", to)
	return nil
}
