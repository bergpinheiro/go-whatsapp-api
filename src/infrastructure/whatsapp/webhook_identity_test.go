package whatsapp

import (
	"context"
	"testing"
)

func TestResolveWebhookSessionID_PrefersRegistryAlias(t *testing.T) {
	dm := NewDeviceManager(nil, nil, nil)
	inst := NewDeviceInstance("berg", nil, nil)
	inst.mu.Lock()
	inst.jid = "5511953523741@s.whatsapp.net"
	inst.mu.Unlock()
	dm.AddDevice(inst)

	globalStateMu.Lock()
	prevDM := deviceManager
	deviceManager = dm
	globalStateMu.Unlock()
	defer func() {
		globalStateMu.Lock()
		deviceManager = prevDM
		globalStateMu.Unlock()
	}()

	ctx := ContextWithDevice(context.Background(), inst)
	got := resolveWebhookSessionID(ctx, "5511953523741@s.whatsapp.net")
	if got != "berg" {
		t.Fatalf("resolveWebhookSessionID() = %q, want berg", got)
	}
}

func TestEnrichWebhookPayloadAddsSessionID(t *testing.T) {
	inst := NewDeviceInstance("berg", nil, nil)
	inst.mu.Lock()
	inst.jid = "5511953523741@s.whatsapp.net"
	inst.mu.Unlock()
	ctx := ContextWithDevice(context.Background(), inst)

	payload := map[string]any{
		"event":     "message",
		"device_id": "5511953523741@s.whatsapp.net",
		"payload":   map[string]any{"body": "hi"},
	}
	enrichWebhookPayload(ctx, payload)
	if payload["session_id"] != "berg" {
		t.Fatalf("session_id = %v, want berg", payload["session_id"])
	}
	inner, ok := payload["payload"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested payload map")
	}
	if _, exists := inner["session_id"]; exists {
		t.Fatalf("session_id should not be duplicated inside payload")
	}
}

func TestResolveWebhookSessionID_WithoutDeviceContextUsesRegistry(t *testing.T) {
	dm := NewDeviceManager(nil, nil, nil)
	inst := NewDeviceInstance("berg", nil, nil)
	inst.mu.Lock()
	inst.jid = "5511953523741@s.whatsapp.net"
	inst.mu.Unlock()
	dm.AddDevice(inst)

	globalStateMu.Lock()
	prevDM := deviceManager
	deviceManager = dm
	globalStateMu.Unlock()
	defer func() {
		globalStateMu.Lock()
		deviceManager = prevDM
		globalStateMu.Unlock()
	}()

	got := resolveWebhookSessionID(context.Background(), "5511953523741@s.whatsapp.net")
	if got != "berg" {
		t.Fatalf("resolveWebhookSessionID() = %q, want berg", got)
	}
}

func TestEnrichWebhookPayloadDoesNotOverrideExistingSessionID(t *testing.T) {
	payload := map[string]any{
		"session_id": "custom",
		"device_id":  "5511953523741@s.whatsapp.net",
	}
	enrichWebhookPayload(context.Background(), payload)
	if payload["session_id"] != "custom" {
		t.Fatalf("session_id = %v, want custom", payload["session_id"])
	}
}
