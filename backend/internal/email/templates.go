package email

// GetVerificationTemplate returns email verification template
func GetVerificationTemplate(name, verifyURL string) string {
	return `<!DOCTYPE html>
<html>
<head>
    <style>
       .container { max-width: 600px; margin: 0 auto; font-family: Arial, sans-serif; }
        .button { background-color: #2563EB; color: white; padding: 12px 24px; text-decoration: none; border-radius: 4px; display: inline-block; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Verify Your Email</h2>
        <p>Hi ` + name + `,</p>
        <p>Thank you for signing up for RankPulse. Please verify your email address:</p>
        <p><a href="` + verifyURL + `" class="button">Verify Email</a></p>
        <p>Or copy this link: ` + verifyURL + `</p>
    </div>
</body>
</html>`
}

// GetPasswordResetTemplate returns password reset template
func GetPasswordResetTemplate(name, resetURL string) string {
	return `<!DOCTYPE html>
<html>
<head>
    <style>
        .container { max-width: 600px; margin: 0 auto; font-family: Arial, sans-serif; }
        .button { background-color: #2563EB; color: white; padding: 12px 24px; text-decoration: none; border-radius: 4px; display: inline-block; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Reset Your Password</h2>
        <p>Hi ` + name + `,</p>
        <p>Click the button below to reset your password:</p>
        <p><a href="` + resetURL + `" class="button">Reset Password</a></p>
        <p>This link expires in 1 hour.</p>
    </div>
</body>
</html>`
}
