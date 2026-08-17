// internal/client/smtp_client.go
package client

import (
	"context"
	"fmt"
	"net/smtp"
	"time"

	"github.com/rezkyauliapratama/payment-portfolio/libs/logger"
	"github.com/rezkyauliapratama/payment-portfolio/services/notification-service/internal/config"
	"github.com/rezkyauliapratama/payment-portfolio/services/notification-service/internal/dto"
)

type EmailClient interface {
	SendEmail(ctx context.Context, req *dto.SendEmailRequest) error
}

type mailcatcherClient struct {
	config *config.Config
}

func NewEmailClient(cfg *config.Config) EmailClient {
	return &mailcatcherClient{config: cfg}
}

func (c *mailcatcherClient) SendEmail(ctx context.Context, req *dto.SendEmailRequest) error {
	log := logger.Get().WithContext(ctx)

	smtpAddr := fmt.Sprintf("%s:%d", c.config.SmtpHost, c.config.SmtpPort)

	from := req.From
	if from == "" {
		from = c.config.DefaultFromEmail
	}

	// Info dengan field tambahan — gunakan InfoContext
	log.InfoContext("sending email via plain SMTP", map[string]interface{}{
		"smtp_addr": smtpAddr,
		"from":      from,
		"to":        req.To,
		"subject":   req.Subject,
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- sendPlainSMTP(smtpAddr, from, req)
	}()

	timeout := 10 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}

	select {
	case err := <-errCh:
		if err != nil {
			// Error dengan error object — gunakan Error(msg, err)
			log.Error("failed to send email", err)
			return fmt.Errorf("failed to send email: %w", err)
		}
		// Info sederhana — gunakan Info(msg)
		log.Info(fmt.Sprintf("email sent successfully to %s", req.To))
		return nil
	case <-time.After(timeout):
		timeoutErr := fmt.Errorf("email send timeout after %s", timeout)
		log.Error("email send timeout", timeoutErr)
		return timeoutErr
	case <-ctx.Done():
		cancelErr := fmt.Errorf("email send cancelled: %w", ctx.Err())
		log.Error("email send cancelled", cancelErr)
		return cancelErr
	}
}

// sendPlainSMTP — plain TCP dial tanpa TLS, kompatibel dengan Mailpit port 1025
func sendPlainSMTP(addr, from string, req *dto.SendEmailRequest) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("smtp dial failed: %w", err)
	}
	defer client.Close()

	if err := client.Hello("notification-service"); err != nil {
		return fmt.Errorf("smtp hello failed: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp MAIL FROM failed: %w", err)
	}

	if err := client.Rcpt(req.To); err != nil {
		return fmt.Errorf("smtp RCPT TO failed: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA failed: %w", err)
	}

	message := buildMessage(from, req)
	if _, err := writer.Write([]byte(message)); err != nil {
		return fmt.Errorf("smtp write body failed: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("smtp close writer failed: %w", err)
	}

	return client.Quit()
}

func buildMessage(from string, req *dto.SendEmailRequest) string {
	body := req.HtmlBody
	contentType := "text/html"
	if body == "" {
		body = req.PlainBody
		contentType = "text/plain"
	}

	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: %s; charset=\"utf-8\"\r\n\r\n%s",
		from,
		req.To,
		req.Subject,
		contentType,
		body,
	)
}
