package email

import (
	"fmt"
	"net/smtp"
)

// SMTPService sends emails via SMTP
type SMTPService struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

// SendVerification sends verification email via SMTP
func (s *SMTPService) SendVerification(to, name, token string) error {
	subject := "Verify your RankPulse account"
	body := fmt.Sprintf(`Hi %s,

Please verify your email address by clicking the link below:

https://rankpulse.io/verify-email?token=%s

Thanks,
RankPulse Team`, name, token)

	return s.send(to, subject, body)
}

// SendPasswordReset sends password reset email via SMTP
func (s *SMTPService) SendPasswordReset(to, name, token string) error {
	subject := "Reset your RankPulse password"
	body := fmt.Sprintf(`Hi %s,

Click the link below to reset your password:

https://rankpulse.io/reset-password?token=%s

This link expires in 1 hour.

Thanks,
RankPulse Team`, name, token)

	return s.send(to, subject, body)
}

// SendAuditComplete sends audit completion email
func (s *SMTPService) SendAuditComplete(to, name, siteName string, criticalCount int) error {
	subject := fmt.Sprintf("Audit complete for %s", siteName)
	body := fmt.Sprintf(`Hi %s,

Your website audit for %s is complete.

Found %d critical issues that need immediate attention.

View your full report: https://rankpulse.io/app

Thanks,
RankPulse Team`, name, siteName, criticalCount)

	return s.send(to, subject, body)
}

func (s *SMTPService) send(to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", s.From, to, subject, body)

	auth := smtp.PlainAuth("", s.User, s.Password, s.Host)
	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)

	return smtp.SendMail(addr, auth, s.From, []string{to}, []byte(msg))
}
