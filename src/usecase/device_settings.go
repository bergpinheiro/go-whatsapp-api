package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
)

type serviceDeviceSettings struct {
	repo domainDevice.IDeviceSettingsRepository
	auth domainAuth.IAuthUsecase
	cache sync.Map // deviceID -> *domainDevice.DeviceSettings
}

func NewDeviceSettingsService(repo domainDevice.IDeviceSettingsRepository, auth domainAuth.IAuthUsecase) domainDevice.IDeviceSettingsUsecase {
	return &serviceDeviceSettings{repo: repo, auth: auth}
}

func DefaultDeviceSettings(deviceID string) domainDevice.DeviceSettings {
	webhooks := make([]domainDevice.DeviceWebhookConfig, 0, len(config.WhatsappWebhook))
	for _, url := range config.WhatsappWebhook {
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}
		webhooks = append(webhooks, domainDevice.DeviceWebhookConfig{
			URL:                url,
			Secret:             config.WhatsappWebhookSecret,
			Events:             append([]string(nil), config.WhatsappWebhookEvents...),
			InsecureSkipVerify: config.WhatsappWebhookInsecureSkipVerify,
		})
	}

	presenceMode := config.WhatsappPresenceMode
	if presenceMode == "" {
		if config.WhatsappPresencePulseEnabled {
			presenceMode = "pulse"
		} else {
			presenceMode = "activity"
		}
	}

	return domainDevice.DeviceSettings{
		DeviceID: deviceID,

		AutoMarkReadOnReceive: config.WhatsappAutoMarkRead,
		MarkChatReadOnReply:   true,

		ComposingBeforeSend:  true,
		ComposingDurationSec: 3,

		PresenceMode:             presenceMode,
		PresenceOnConnect:        config.WhatsappPresenceOnConnect,
		PresenceActivityEnabled:  config.WhatsappPresenceActivityEnabled,
		PresenceIdleSeconds:      config.WhatsappPresenceIdleSeconds,
		PresencePulseEnabled:     config.WhatsappPresencePulseEnabled,
		PresencePulseIntervalSec: int(config.WhatsappPresencePulseInterval / time.Second),
		PresencePulseDurationSec: int(config.WhatsappPresencePulseDuration / time.Second),

		Webhooks: webhooks,

		AutoReply:         config.WhatsappAutoReplyMessage,
		AutoRejectCall:    config.WhatsappAutoRejectCall,
		AutoDownloadMedia: config.WhatsappAutoDownloadMedia,
		AccountValidation: config.WhatsappAccountValidation,

		Chatwoot: domainDevice.DeviceChatwootConfig{
			Enabled:                 config.ChatwootEnabled,
			URL:                     config.ChatwootURL,
			APIToken:                config.ChatwootAPIToken,
			AccountID:               config.ChatwootAccountID,
			InboxID:                 config.ChatwootInboxID,
			ImportMessages:          config.ChatwootImportMessages,
			DaysLimitImportMessages: config.ChatwootDaysLimitImportMessages,
		},
	}
}

func (s *serviceDeviceSettings) GetSettings(ctx context.Context, deviceID string) (*domainDevice.DeviceSettings, error) {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return nil, err
	}
	settings, err := s.loadSettings(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	return settings, nil
}

func (s *serviceDeviceSettings) PatchSettings(ctx context.Context, deviceID string, patch domainDevice.PatchDeviceSettingsRequest) (*domainDevice.DeviceSettings, error) {
	if err := s.auth.CanAccessDevice(ctx, deviceID); err != nil {
		return nil, err
	}

	current, err := s.loadSettings(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	applyPatch(current, patch)
	if err := validateDeviceSettings(current); err != nil {
		return nil, err
	}

	raw, err := json.Marshal(current)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpsertSettingsRaw(ctx, deviceID, raw); err != nil {
		return nil, err
	}

	s.cache.Store(deviceID, cloneSettings(current))
	return current, nil
}

func (s *serviceDeviceSettings) ResolveSettings(ctx context.Context, deviceID string) (*domainDevice.DeviceSettings, error) {
	if cached, ok := s.cache.Load(deviceID); ok {
		if settings, ok := cached.(*domainDevice.DeviceSettings); ok {
			return cloneSettings(settings), nil
		}
	}

	settings, err := s.loadSettings(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	s.cache.Store(deviceID, cloneSettings(settings))
	return settings, nil
}

func (s *serviceDeviceSettings) InvalidateCache(deviceID string) {
	s.cache.Delete(deviceID)
}

func (s *serviceDeviceSettings) loadSettings(ctx context.Context, deviceID string) (*domainDevice.DeviceSettings, error) {
	settings := DefaultDeviceSettings(deviceID)

	raw, exists, err := s.repo.GetSettingsRaw(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return &settings, nil
	}

	var stored domainDevice.DeviceSettings
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, fmt.Errorf("decode device settings: %w", err)
	}

	mergeStoredSettings(&settings, stored)
	settings.DeviceID = deviceID
	return &settings, nil
}

func mergeStoredSettings(base *domainDevice.DeviceSettings, stored domainDevice.DeviceSettings) {
	base.AutoMarkReadOnReceive = stored.AutoMarkReadOnReceive
	base.MarkChatReadOnReply = stored.MarkChatReadOnReply
	base.ComposingBeforeSend = stored.ComposingBeforeSend
	base.ComposingDurationSec = stored.ComposingDurationSec
	base.PresenceMode = stored.PresenceMode
	base.PresenceOnConnect = stored.PresenceOnConnect
	base.PresenceActivityEnabled = stored.PresenceActivityEnabled
	base.PresenceIdleSeconds = stored.PresenceIdleSeconds
	base.PresencePulseEnabled = stored.PresencePulseEnabled
	base.PresencePulseIntervalSec = stored.PresencePulseIntervalSec
	base.PresencePulseDurationSec = stored.PresencePulseDurationSec
	if stored.Webhooks != nil {
		base.Webhooks = stored.Webhooks
	}
	base.AutoReply = stored.AutoReply
	base.AutoRejectCall = stored.AutoRejectCall
	base.AutoDownloadMedia = stored.AutoDownloadMedia
	base.AccountValidation = stored.AccountValidation
	base.HistoryRetentionDays = stored.HistoryRetentionDays
	base.Chatwoot = stored.Chatwoot
}

func applyPatch(settings *domainDevice.DeviceSettings, patch domainDevice.PatchDeviceSettingsRequest) {
	if patch.AutoMarkReadOnReceive != nil {
		settings.AutoMarkReadOnReceive = *patch.AutoMarkReadOnReceive
	}
	if patch.MarkChatReadOnReply != nil {
		settings.MarkChatReadOnReply = *patch.MarkChatReadOnReply
	}
	if patch.ComposingBeforeSend != nil {
		settings.ComposingBeforeSend = *patch.ComposingBeforeSend
	}
	if patch.ComposingDurationSec != nil {
		settings.ComposingDurationSec = *patch.ComposingDurationSec
	}
	if patch.PresenceMode != nil {
		settings.PresenceMode = *patch.PresenceMode
	}
	if patch.PresenceOnConnect != nil {
		settings.PresenceOnConnect = *patch.PresenceOnConnect
	}
	if patch.PresenceActivityEnabled != nil {
		settings.PresenceActivityEnabled = *patch.PresenceActivityEnabled
	}
	if patch.PresenceIdleSeconds != nil {
		settings.PresenceIdleSeconds = *patch.PresenceIdleSeconds
	}
	if patch.PresencePulseEnabled != nil {
		settings.PresencePulseEnabled = *patch.PresencePulseEnabled
	}
	if patch.PresencePulseIntervalSec != nil {
		settings.PresencePulseIntervalSec = *patch.PresencePulseIntervalSec
	}
	if patch.PresencePulseDurationSec != nil {
		settings.PresencePulseDurationSec = *patch.PresencePulseDurationSec
	}
	if patch.Webhooks != nil {
		settings.Webhooks = *patch.Webhooks
	}
	if patch.AutoReply != nil {
		settings.AutoReply = *patch.AutoReply
	}
	if patch.AutoRejectCall != nil {
		settings.AutoRejectCall = *patch.AutoRejectCall
	}
	if patch.AutoDownloadMedia != nil {
		settings.AutoDownloadMedia = *patch.AutoDownloadMedia
	}
	if patch.AccountValidation != nil {
		settings.AccountValidation = *patch.AccountValidation
	}
	if patch.HistoryRetentionDays != nil {
		settings.HistoryRetentionDays = *patch.HistoryRetentionDays
	}
	if patch.Chatwoot != nil {
		settings.Chatwoot = *patch.Chatwoot
	}
}

func validateDeviceSettings(settings *domainDevice.DeviceSettings) error {
	switch settings.PresenceMode {
	case "none", "connect", "activity", "pulse", "":
	default:
		return fmt.Errorf("invalid presence_mode: %s", settings.PresenceMode)
	}
	switch settings.PresenceOnConnect {
	case "available", "unavailable", "none", "":
	default:
		return fmt.Errorf("invalid presence_on_connect: %s", settings.PresenceOnConnect)
	}
	if settings.ComposingDurationSec < 0 {
		return fmt.Errorf("composing_duration_sec must be >= 0")
	}
	if settings.PresenceIdleSeconds < 0 {
		return fmt.Errorf("presence_idle_seconds must be >= 0")
	}
	if settings.HistoryRetentionDays < 0 {
		return fmt.Errorf("history_retention_days must be >= 0")
	}
	for _, wh := range settings.Webhooks {
		if strings.TrimSpace(wh.URL) == "" {
			return fmt.Errorf("webhook url is required")
		}
	}
	return nil
}

func cloneSettings(in *domainDevice.DeviceSettings) *domainDevice.DeviceSettings {
	if in == nil {
		return nil
	}
	out := *in
	if in.Webhooks != nil {
		out.Webhooks = append([]domainDevice.DeviceWebhookConfig(nil), in.Webhooks...)
		for i := range out.Webhooks {
			if in.Webhooks[i].Events != nil {
				out.Webhooks[i].Events = append([]string(nil), in.Webhooks[i].Events...)
			}
		}
	}
	return &out
}

// ResolveDeviceSettings is a package-level helper for infrastructure code without auth context.
func ResolveDeviceSettings(ctx context.Context, svc domainDevice.IDeviceSettingsUsecase, deviceID string) *domainDevice.DeviceSettings {
	if svc == nil || deviceID == "" {
		defaults := DefaultDeviceSettings(deviceID)
		return &defaults
	}
	settings, err := svc.ResolveSettings(ctx, deviceID)
	if err != nil || settings == nil {
		defaults := DefaultDeviceSettings(deviceID)
		return &defaults
	}
	return settings
}
