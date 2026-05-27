package whatsapp

import (
	"context"
	"testing"

	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
)

type webhookSettingsTestProvider struct {
	calledWith []string
}

func (p *webhookSettingsTestProvider) ResolveSettings(_ context.Context, deviceID string) *domainDevice.DeviceSettings {
	p.calledWith = append(p.calledWith, deviceID)
	if deviceID == "berg" {
		return &domainDevice.DeviceSettings{
			Webhooks: []domainDevice.DeviceWebhookConfig{
				{URL: "https://example.com/hook"},
			},
		}
	}
	return &domainDevice.DeviceSettings{}
}

func TestSettingsDeviceID_PrefersInstanceOverJID(t *testing.T) {
	inst := NewDeviceInstance("berg", nil, nil)
	inst.mu.Lock()
	inst.jid = "5511999999999@s.whatsapp.net"
	inst.mu.Unlock()

	ctx := ContextWithDevice(context.Background(), inst)
	got := settingsDeviceID(ctx, "5511999999999@s.whatsapp.net")
	if got != "berg" {
		t.Fatalf("settingsDeviceID() = %q, want berg", got)
	}
}

func TestDeviceManagerFindByJID(t *testing.T) {
	dm := NewDeviceManager(nil, nil, nil)
	inst := NewDeviceInstance("berg", nil, nil)
	inst.mu.Lock()
	inst.jid = "5511999999999@s.whatsapp.net"
	inst.mu.Unlock()
	dm.AddDevice(inst)

	found := dm.FindByJID("5511999999999@s.whatsapp.net")
	if found == nil || found.ID() != "berg" {
		t.Fatalf("FindByJID() = %#v, want berg instance", found)
	}
}

func TestHasWebhookTargets_UsesInstanceIDNotJID(t *testing.T) {
	inst := NewDeviceInstance("berg", nil, nil)
	inst.mu.Lock()
	inst.jid = "5511999999999@s.whatsapp.net"
	inst.mu.Unlock()
	ctx := ContextWithDevice(context.Background(), inst)

	provider := &webhookSettingsTestProvider{}
	original := globalDeviceSettingsProvider
	SetDeviceSettingsProvider(provider)
	defer SetDeviceSettingsProvider(original)

	if !hasWebhookTargets(ctx) {
		t.Fatal("expected webhook targets for instance-scoped settings")
	}
	if len(provider.calledWith) != 1 || provider.calledWith[0] != "berg" {
		t.Fatalf("ResolveSettings called with %v, want [berg]", provider.calledWith)
	}
}
