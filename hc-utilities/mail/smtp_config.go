package mailer

import "os"

type SmtpConfig struct {
	From     string
	Host     string
	Port     string
	Username string
	Password string
}

func LoadSmtpConfig() *SmtpConfig {
	return &SmtpConfig{
		From:     os.Getenv("SMTP_FROM"),
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		Username: os.Getenv("SMTP_USERNAME"),
		Password: os.Getenv("SMTP_PASSWORD"),
	}
}
