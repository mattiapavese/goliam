package goliam

import (
	"fmt"
	"net/smtp"
	"strings"
)

type SmtpClient struct {
	Host string
	Port string

	auth smtp.Auth
}

type Email struct {
	Sender    string
	Receivers []string

	Subject     string
	Body        string
	ContentType string
}

func (c *SmtpClient) PlainAuth(username, password string) {
	c.auth = smtp.PlainAuth("", username, password, c.Host)
}

func (c *SmtpClient) SendEmail(email *Email) error {
	if c.auth == nil {
		return fmt.Errorf("client is not authenticated")
	}

	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			fmt.Sprintf("Content-Type: %s; charset=UTF-8\r\n", email.ContentType)+
			"\r\n"+
			"%s\r\n",
		email.Sender,
		strings.Join(email.Receivers, ", "),
		email.Subject,
		email.Body,
	)

	err := smtp.SendMail(
		c.Host+":"+c.Port,
		c.auth,
		email.Sender,
		email.Receivers,
		[]byte(message),
	)

	if err != nil {
		return fmt.Errorf("failed to send email > %w", err)
	}
	return nil
}

// Alternative version with explicit STARTTLS if the above doesn't work
// func SendEmailSecureExplicit(smtpHost, smtpPort, username, password, from string, to []string, subject, body string) error {
// 	// Create proper email message with headers
// 	message := fmt.Sprintf(
// 		"From: %s\r\n"+
// 			"To: %s\r\n"+
// 			"Subject: %s\r\n"+
// 			"MIME-Version: 1.0\r\n"+
// 			"Content-Type: text/plain; charset=UTF-8\r\n"+
// 			"\r\n"+
// 			"%s\r\n",
// 		from,
// 		strings.Join(to, ", "),
// 		subject,
// 		body,
// 	)

// 	// Connect to SMTP server (plain connection first)
// 	client, err := smtp.Dial(smtpHost + ":" + smtpPort)
// 	if err != nil {
// 		return fmt.Errorf("failed to connect to SMTP server: %w", err)
// 	}
// 	defer client.Close()

// 	// Start TLS
// 	if err = client.StartTLS(nil); err != nil {
// 		return fmt.Errorf("failed to start TLS: %w", err)
// 	}

// 	// Authenticate
// 	auth := smtp.PlainAuth("", username, password, smtpHost)
// 	if err = client.Auth(auth); err != nil {
// 		return fmt.Errorf("authentication failed: %w", err)
// 	}

// 	// Set sender and recipients
// 	if err = client.Mail(from); err != nil {
// 		return fmt.Errorf("failed to set sender: %w", err)
// 	}

// 	for _, addr := range to {
// 		if err = client.Rcpt(addr); err != nil {
// 			return fmt.Errorf("failed to add recipient %s: %w", addr, err)
// 		}
// 	}

// 	// Write message body
// 	wc, err := client.Data()
// 	if err != nil {
// 		return fmt.Errorf("failed to get writer: %w", err)
// 	}

// 	if _, err = wc.Write([]byte(message)); err != nil {
// 		return fmt.Errorf("failed to write message: %w", err)
// 	}

// 	if err = wc.Close(); err != nil {
// 		return fmt.Errorf("failed to close writer: %w", err)
// 	}

// 	return nil
// }
