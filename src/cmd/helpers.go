package cmd

import (
	"context"
	"sync"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/chatstorage"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/whatsapp"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/ui/rest/helpers"
	"github.com/sirupsen/logrus"
	"go.mau.fi/whatsmeow"
)

var presencePulseSchedulerOnce sync.Once
var chatRetentionSchedulerOnce sync.Once

// getValidWhatsAppClient returns an initialized WhatsApp client if available.
func getValidWhatsAppClient() *whatsmeow.Client {
	client := whatsappCli
	if client == nil {
		client = whatsapp.GetClient()
	}
	return client
}

// startAutoReconnectCheckerIfClientAvailable guards the reconnect checker behind a valid client reference.
func startAutoReconnectCheckerIfClientAvailable() {
	client := getValidWhatsAppClient()
	if client == nil {
		logrus.Warn("whatsapp client is nil; auto-reconnect checker not started")
		return
	}
	go helpers.SetAutoReconnectChecking(client)
}

// startPresencePulseSchedulerIfEnabled starts the process-wide presence pulse scheduler once.
func startPresencePulseSchedulerIfEnabled() {
	if !config.WhatsappPresencePulseEnabled {
		logrus.Info("presence pulse scheduler disabled")
		return
	}

	dm := whatsapp.GetDeviceManager()
	if dm == nil {
		logrus.Warn("device manager is nil; presence pulse scheduler not started")
		return
	}

	presencePulseSchedulerOnce.Do(func() {
		whatsapp.StartPresencePulseScheduler(
			context.Background(),
			dm,
			config.WhatsappPresencePulseInterval,
			config.WhatsappPresencePulseDuration,
		)
		logrus.Infof("presence pulse scheduler started; interval=%s duration=%s", config.WhatsappPresencePulseInterval, config.WhatsappPresencePulseDuration)
	})
}

// startChatRetentionSchedulerIfEnabled starts the process-wide chat history retention scheduler once.
func startChatRetentionSchedulerIfEnabled() {
	if config.ChatStorageRetentionDays <= 0 {
		logrus.Info("chat retention scheduler disabled (CHAT_STORAGE_RETENTION_DAYS=0)")
		return
	}
	if chatStorageRepo == nil {
		logrus.Warn("chat storage repository is nil; retention scheduler not started")
		return
	}

	chatRetentionSchedulerOnce.Do(func() {
		var resolver func(deviceID string) int
		if config.ChatStorageRetentionPerDeviceEnabled && deviceSettingsUsecase != nil {
			resolver = func(deviceID string) int {
				settings, err := deviceSettingsUsecase.ResolveSettings(context.Background(), deviceID)
				if err != nil || settings == nil {
					return 0
				}
				return settings.HistoryRetentionDays
			}
		}

		chatstorage.StartRetentionScheduler(
			context.Background(),
			chatStorageRepo,
			config.ChatStorageRetentionInterval,
			config.ChatStorageRetentionDays,
			resolver,
		)
		logrus.Infof("chat retention scheduler started; days=%d interval=%s per_device=%v",
			config.ChatStorageRetentionDays,
			config.ChatStorageRetentionInterval,
			config.ChatStorageRetentionPerDeviceEnabled,
		)
	})
}
