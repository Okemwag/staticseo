package email

// Service defines email sending interface
type Service interface {
	SendVerification(to, name, token string) error
	SendPasswordReset(to, name, token string) error
	SendAuditComplete(to, name, siteName string, criticalCount int) error
}

// NewService creates an email service based on provider
func NewService(provider string) Service {
	switch provider {
	case "smtp":
		return &SMTPService{}
	default:
		return &ConsoleService{}
	}
}
