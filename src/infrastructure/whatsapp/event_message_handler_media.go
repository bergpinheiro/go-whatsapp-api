package whatsapp

import (
	"context"

	domainChatStorage "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/chatstorage"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/media"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
)

func handleAutoDownloadMedia(ctx context.Context, evt *events.Message, client *whatsmeow.Client, chatStorageRepo domainChatStorage.IChatStorageRepository) {
	settings := resolveRuntimeDeviceSettings(ctx, deviceIDFromContext(ctx))
	if !media.ShouldAutoDownload(settings.MediaAutoDownload) {
		return
	}
	if client == nil || evt == nil || evt.Message == nil {
		return
	}

	storageDeviceID := storageDeviceIDFromClient(client)
	if storageDeviceID == "" {
		storageDeviceID = deviceIDFromContext(ctx)
	}
	msg := utils.UnwrapMessage(evt.Message)

	downloads := []struct {
		kind  string
		media whatsmeow.DownloadableMessage
	}{
		{"image", msg.GetImageMessage()},
		{"audio", msg.GetAudioMessage()},
		{"document", msg.GetDocumentMessage()},
		{"sticker", msg.GetStickerMessage()},
		{"video", msg.GetVideoMessage()},
		{"video note", msg.GetPtvMessage()},
	}

	for _, item := range downloads {
		if item.media == nil {
			continue
		}
		extracted, err := media.DownloadFromMessage(ctx, client, storageDeviceID, evt, item.media)
		if err != nil {
			log.Errorf("Failed to download %s: %v", item.kind, err)
			continue
		}
		media.LogDownload(item.kind, extracted.MediaPath)
		persistLocalMediaPath(chatStorageRepo, storageDeviceID, evt, extracted.MediaPath)
	}
}

func persistLocalMediaPath(repo domainChatStorage.IChatStorageRepository, deviceID string, evt *events.Message, localPath string) {
	if repo == nil || evt == nil || localPath == "" || deviceID == "" {
		return
	}
	if err := repo.UpdateMessageLocalMediaPath(deviceID, evt.Info.Chat.String(), evt.Info.ID, localPath); err != nil {
		log.Errorf("Failed to persist local media path for %s: %v", evt.Info.ID, err)
	}
}

func storageDeviceIDFromClient(client *whatsmeow.Client) string {
	if client == nil || client.Store == nil || client.Store.ID == nil {
		return ""
	}
	return client.Store.ID.ToNonAD().String()
}
