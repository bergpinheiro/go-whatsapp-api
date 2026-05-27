package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	domainChatStorage "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/chatstorage"
	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
)

type chatRetentionService struct {
	repo           domainChatStorage.IChatStorageRepository
	auth           domainAuth.IAuthUsecase
	deviceSettings domainDevice.IDeviceSettingsUsecase
}

func NewChatRetentionService(
	repo domainChatStorage.IChatStorageRepository,
	auth domainAuth.IAuthUsecase,
	deviceSettings domainDevice.IDeviceSettingsUsecase,
) domainChatStorage.IChatRetentionUsecase {
	return &chatRetentionService{
		repo:           repo,
		auth:           auth,
		deviceSettings: deviceSettings,
	}
}

func (s *chatRetentionService) PurgeChatStorage(ctx context.Context, req domainChatStorage.PurgeChatStorageRequest) (*domainChatStorage.PurgeChatStorageResult, error) {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return nil, pkgError.AuthError("authentication required")
	}
	if !authCtx.IsGlobal() {
		return nil, pkgError.AuthError("global key required")
	}
	if s.repo == nil {
		return nil, fmt.Errorf("chat storage is not configured")
	}

	deviceID := strings.TrimSpace(req.DeviceID)
	days := req.Days
	if days <= 0 {
		days = s.resolveRetentionDays(ctx, deviceID)
	}
	if days <= 0 {
		return nil, fmt.Errorf("days must be positive or configure CHAT_STORAGE_RETENTION_DAYS")
	}

	cutoff := time.Now().UTC().AddDate(0, 0, -days)
	deleted, err := s.repo.PurgeMessagesOlderThan(deviceID, cutoff)
	if err != nil {
		return nil, err
	}

	return &domainChatStorage.PurgeChatStorageResult{
		DeviceID:     deviceID,
		Days:         days,
		Cutoff:       cutoff,
		DeletedCount: deleted,
	}, nil
}

func (s *chatRetentionService) resolveRetentionDays(ctx context.Context, deviceID string) int {
	if deviceID != "" && config.ChatStorageRetentionPerDeviceEnabled && s.deviceSettings != nil {
		settings, err := s.deviceSettings.ResolveSettings(ctx, deviceID)
		if err == nil && settings != nil && settings.HistoryRetentionDays > 0 {
			return settings.HistoryRetentionDays
		}
	}
	return config.ChatStorageRetentionDays
}
