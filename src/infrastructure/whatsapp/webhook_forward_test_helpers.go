package whatsapp

import (
	"context"
	"testing"
)

func mockSubmitWebhookWithConfig(t *testing.T, fn func(context.Context, map[string]any, string, webhookDeliveryConfig) error) func() {
	t.Helper()
	original := submitWebhookFnWithConfig
	submitWebhookFnWithConfig = fn
	return func() {
		submitWebhookFnWithConfig = original
	}
}

func setSubmitWebhookMocks(t *testing.T, fn func(context.Context, map[string]any, string, webhookDeliveryConfig) error) func() {
	t.Helper()
	originalSubmit := submitWebhookFn
	originalSubmitWithConfig := submitWebhookFnWithConfig
	submitWebhookFnWithConfig = fn
	submitWebhookFn = func(ctx context.Context, payload map[string]any, url string) error {
		return submitWebhookFnWithConfig(ctx, payload, url, webhookDeliveryConfig{})
	}
	return func() {
		submitWebhookFn = originalSubmit
		submitWebhookFnWithConfig = originalSubmitWithConfig
	}
}
