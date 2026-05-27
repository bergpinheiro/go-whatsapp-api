package chatstorage

import (
	"context"
	"time"

	domainChatStorage "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/chatstorage"
	"github.com/sirupsen/logrus"
)

// StartRetentionScheduler periodically purges chat history older than retentionDays.
// When retentionDays <= 0 the scheduler is a no-op.
func StartRetentionScheduler(ctx context.Context, repo domainChatStorage.IChatStorageRepository, interval time.Duration, retentionDays int, resolveDeviceRetention func(deviceID string) int) {
	if repo == nil || retentionDays <= 0 {
		return
	}
	if interval <= 0 {
		interval = time.Hour
	}

	go func() {
		runRetentionPass(repo, retentionDays, resolveDeviceRetention)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runRetentionPass(repo, retentionDays, resolveDeviceRetention)
			}
		}
	}()
}

func runRetentionPass(repo domainChatStorage.IChatStorageRepository, defaultDays int, resolveDeviceRetention func(deviceID string) int) {
	now := time.Now()

	if resolveDeviceRetention == nil {
		cutoff := now.AddDate(0, 0, -defaultDays)
		deleted, err := repo.PurgeMessagesOlderThan("", cutoff)
		if err != nil {
			logrus.Errorf("[CHAT_RETENTION] global purge failed: %v", err)
			return
		}
		if deleted > 0 {
			logrus.Infof("[CHAT_RETENTION] purged %d messages older than %d days", deleted, defaultDays)
		}
		return
	}

	records, err := repo.ListDeviceRecords()
	if err != nil {
		logrus.Errorf("[CHAT_RETENTION] list devices failed: %v", err)
		return
	}
	if len(records) == 0 {
		cutoff := now.AddDate(0, 0, -defaultDays)
		deleted, err := repo.PurgeMessagesOlderThan("", cutoff)
		if err != nil {
			logrus.Errorf("[CHAT_RETENTION] global purge failed: %v", err)
			return
		}
		if deleted > 0 {
			logrus.Infof("[CHAT_RETENTION] purged %d messages older than %d days", deleted, defaultDays)
		}
		return
	}

	for _, rec := range records {
		if rec == nil || rec.DeviceID == "" {
			continue
		}
		days := resolveDeviceRetention(rec.DeviceID)
		if days <= 0 {
			days = defaultDays
		}
		if days <= 0 {
			continue
		}
		cutoff := now.AddDate(0, 0, -days)
		deleted, err := repo.PurgeMessagesOlderThan(rec.DeviceID, cutoff)
		if err != nil {
			logrus.Errorf("[CHAT_RETENTION] purge device %s failed: %v", rec.DeviceID, err)
			continue
		}
		if deleted > 0 {
			logrus.Infof("[CHAT_RETENTION] purged %d messages for device %s older than %d days", deleted, rec.DeviceID, days)
		}
	}
}
