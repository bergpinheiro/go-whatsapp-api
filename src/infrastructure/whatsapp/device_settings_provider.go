package whatsapp

import (
	"context"

	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
)

type deviceSettingsProviderAdapter struct {
	svc domainDevice.IDeviceSettingsUsecase
}

func NewDeviceSettingsProvider(svc domainDevice.IDeviceSettingsUsecase) DeviceSettingsProvider {
	return deviceSettingsProviderAdapter{svc: svc}
}

func (a deviceSettingsProviderAdapter) ResolveSettings(ctx context.Context, deviceID string) *domainDevice.DeviceSettings {
	if a.svc == nil {
		return nil
	}
	settings, err := a.svc.ResolveSettings(ctx, deviceID)
	if err != nil || settings == nil {
		return nil
	}
	return settings
}
