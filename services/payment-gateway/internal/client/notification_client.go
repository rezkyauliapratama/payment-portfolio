// Package client implements HTTP clients for downstream services.
package client

import (
	"context"
	"time"

	"github.com/go-resty/resty/v2"
)

// NotificationClient sends fire-and-forget notifications (failure non-fatal).
type NotificationClient struct {
	rc *resty.Client
}

func NewNotificationClient(baseURL string, timeout time.Duration) *NotificationClient {
	return &NotificationClient{rc: resty.New().SetBaseURL(baseURL).SetTimeout(timeout)}
}

// SendTransferNotification notifies BI_FAST completion (best effort).
func (c *NotificationClient) SendTransferNotification(ctx context.Context, recipientID, message string) error {
	resp, err := c.rc.R().SetContext(ctx).SetBody(map[string]any{
		"recipientId": recipientID,
		"type":        "EMAIL",
		"channel":     "BI_FAST",
		"app":         "payment-gateway",
		"title":       "Transfer update",
		"message":     message,
	}).Post("/api/v1/notifications/")
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return errNonFatal(resp.StatusCode())
	}
	return nil
}

type nonFatalErr struct{ code int }

func (e *nonFatalErr) Error() string { return "non-fatal notification error" }

func errNonFatal(code int) error { return &nonFatalErr{code: code} }
