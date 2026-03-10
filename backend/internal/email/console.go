package email

import (
	"log"
)

// ConsoleService logs emails to console (for development)
type ConsoleService struct{}

// SendVerification logs verification email
func (s *ConsoleService) SendVerification(to, name, token string) error {
	log.Printf("[EMAIL] Verification email to %s (%s)\n", to, name)
	log.Printf("[EMAIL] Verification link: /verify-email?token=%s\n", token)
	return nil
}

// SendPasswordReset logs password reset email
func (s *ConsoleService) SendPasswordReset(to, name, token string) error {
	log.Printf("[EMAIL] Password reset email to %s (%s)\n", to, name)
	log.Printf("[EMAIL] Reset link: /reset-password?token=%s\n", token)
	return nil
}

// SendAuditComplete logs audit completion email
func (s *ConsoleService) SendAuditComplete(to, name, siteName string, criticalCount int) error {
	log.Printf("[EMAIL] Audit complete email to %s (%s)\n", to, name)
	log.Printf("[EMAIL] Site: %s, Critical issues: %d\n", siteName, criticalCount)
	return nil
}
