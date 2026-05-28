package whatsapp

import (
	"context"
	"strings"
	"time"
)

// DetachedWebhookContext creates a webhook goroutine context with timeout, preserving device scope.
func DetachedWebhookContext(parent context.Context) (context.Context, context.CancelFunc) {
	webhookCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if inst, ok := DeviceFromContext(parent); ok && inst != nil {
		webhookCtx = ContextWithDevice(webhookCtx, inst)
	}
	return webhookCtx, cancel
}

// resolveWebhookSessionID maps the WhatsApp JID in webhook payloads to the registry session alias (e.g. "berg").
func resolveWebhookSessionID(ctx context.Context, deviceKey string) string {
	deviceKey = strings.TrimSpace(deviceKey)
	if deviceKey == "" {
		return ""
	}

	if !strings.Contains(deviceKey, "@") {
		return deviceKey
	}

	if alias := registryAliasForJID(deviceKey); alias != "" {
		return alias
	}

	id := settingsDeviceID(ctx, deviceKey)
	if id != "" && !strings.Contains(id, "@") {
		return id
	}

	return ""
}

func enrichWebhookPayload(ctx context.Context, payload map[string]any) {
	if payload == nil {
		return
	}
	if _, ok := payload["session_id"]; ok {
		return
	}
	if sessionID := resolveWebhookSessionID(ctx, deviceIDFromWebhookPayload(payload)); sessionID != "" {
		payload["session_id"] = sessionID
	}
}
