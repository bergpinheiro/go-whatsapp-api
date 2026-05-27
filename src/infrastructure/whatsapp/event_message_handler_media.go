package whatsapp

import (
	"context"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/media"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
)

func handleAutoDownloadMedia(ctx context.Context, evt *events.Message, client *whatsmeow.Client) {
	settings := resolveRuntimeDeviceSettings(ctx, deviceIDFromContext(ctx))
	if !media.ShouldAutoDownload(settings.MediaAutoDownload) {
		return
	}
	if client == nil || evt == nil || evt.Message == nil {
		return
	}

	deviceID := deviceIDFromContext(ctx)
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
		extracted, err := media.DownloadFromMessage(ctx, client, deviceID, evt, item.media)
		if err != nil {
			log.Errorf("Failed to download %s: %v", item.kind, err)
			continue
		}
		media.LogDownload(item.kind, extracted.MediaPath)
	}
}
