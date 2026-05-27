package device

import "context"

type IDeviceSettingsRepository interface {
	GetSettingsRaw(ctx context.Context, deviceID string) (rawJSON []byte, exists bool, err error)
	UpsertSettingsRaw(ctx context.Context, deviceID string, rawJSON []byte) error
	DeleteSettings(ctx context.Context, deviceID string) error
}

type IDeviceSettingsUsecase interface {
	GetSettings(ctx context.Context, deviceID string) (*DeviceSettings, error)
	PatchSettings(ctx context.Context, deviceID string, patch PatchDeviceSettingsRequest) (*DeviceSettings, error)
	ResolveSettings(ctx context.Context, deviceID string) (*DeviceSettings, error)
	InvalidateCache(deviceID string)
}
