package main

import (
	"fmt"
	"net/smtp"
	"os"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run 07_send_email.go <to_email> <subject> <message>")
		fmt.Println("\nNote: Configure SMTP settings via environment variables:")
		fmt.Println("  SMTP_SERVER, SMTP_PORT, FROM_EMAIL, EMAIL_PASSWORD")
		os.Exit(1)
	}

	toEmail := os.Args[1]
	subject := os.Args[2]
	message := os.Args[3]

	smtpServer := getEnv("SMTP_SERVER", "smtp.gmail.com")
	smtpPort := getEnv("SMTP_PORT", "587")
	fromEmail := getEnv("FROM_EMAIL", "your-email@gmail.com")
	password := getEnv("EMAIL_PASSWORD", "your-app-password")

	if err := sendEmail(toEmail, subject, message, smtpServer, smtpPort, fromEmail, password); err != nil {
		fmt.Printf("✗ Error sending email: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Email sent successfully to %s\n", toEmail)
}

func sendEmail(to, subject, body, smtpServer, smtpPort, from, password string) error {
	auth := smtp.PlainAuth("", from, password, smtpServer)

	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n")

	addr := smtpServer + ":" + smtpPort
	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
