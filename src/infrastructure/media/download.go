package media

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/sirupsen/logrus"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

type DownloadRequest struct {
	DeviceID  string
	ChatJID   string
	MessageID string
	Timestamp time.Time
	Media     whatsmeow.DownloadableMessage
}

func TargetDir(deviceID, chatJID string, timestamp time.Time) string {
	devicePart := sanitizePathSegment(deviceID)
	chatPart := sanitizePathSegment(utils.ExtractPhoneNumber(chatJID))
	if chatPart == "" {
		chatPart = sanitizePathSegment(chatJID)
	}
	return filepath.Join(config.PathMedia, devicePart, chatPart, timestamp.UTC().Format("2006-01-02"))
}

func TargetPath(deviceID, chatJID, messageID string, timestamp time.Time, extension string) string {
	return filepath.Join(TargetDir(deviceID, chatJID, timestamp), messageID+extension)
}

// Download stores media under statics/media/{device}/{chat}/{date}/{messageID}.{ext}.
// Skips re-download when the file already exists.
func Download(ctx context.Context, client *whatsmeow.Client, req DownloadRequest) (utils.ExtractedMedia, error) {
	var extracted utils.ExtractedMedia
	if req.Media == nil {
		return extracted, nil
	}
	if client == nil {
		return extracted, fmt.Errorf("whatsapp client is not available")
	}
	if strings.TrimSpace(req.MessageID) == "" {
		return extracted, fmt.Errorf("message id is required")
	}

	mimeType, caption, originalFilename := mediaMetadata(req.Media)

	if existing, ok := findExisting(req.DeviceID, req.ChatJID, req.MessageID, req.Timestamp); ok {
		extracted.MediaPath = existing
		extracted.MimeType = mimeType
		if strings.HasSuffix(strings.ToLower(existing), ".webp") {
			extracted.MimeType = "image/webp"
		}
		extracted.Caption = caption
		return extracted, nil
	}

	data, err := client.Download(ctx, req.Media)
	if err != nil {
		return extracted, err
	}

	maxFileSize := config.WhatsappSettingMaxDownloadSize
	if int64(len(data)) > maxFileSize {
		return extracted, fmt.Errorf("file size exceeds the maximum limit of %d bytes", maxFileSize)
	}

	if converted, newMime, convertedOK, convErr := MaybeConvertLottieSticker(ctx, mimeType, data); convErr != nil {
		logrus.WithError(convErr).Warn("Lottie sticker conversion failed, storing original file")
	} else if convertedOK {
		data = converted
		mimeType = newMime
	}

	targetDir := TargetDir(req.DeviceID, req.ChatJID, req.Timestamp)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return extracted, fmt.Errorf("failed to create media directory: %w", err)
	}

	extension := determineExtension(originalFilename, mimeType)
	targetPath := filepath.Join(targetDir, req.MessageID+extension)
	if err := os.WriteFile(targetPath, data, 0600); err != nil {
		return extracted, err
	}

	extracted.MediaPath = targetPath
	extracted.MimeType = mimeType
	extracted.Caption = caption
	return extracted, nil
}

func findExisting(deviceID, chatJID, messageID string, timestamp time.Time) (string, bool) {
	matches, err := filepath.Glob(filepath.Join(TargetDir(deviceID, chatJID, timestamp), messageID+".*"))
	if err != nil || len(matches) == 0 {
		return "", false
	}
	return matches[0], true
}

func mediaMetadata(mediaFile whatsmeow.DownloadableMessage) (mimeType, caption, originalFilename string) {
	switch media := mediaFile.(type) {
	case *waE2E.ImageMessage:
		return media.GetMimetype(), media.GetCaption(), ""
	case *waE2E.AudioMessage:
		return media.GetMimetype(), "", ""
	case *waE2E.VideoMessage:
		return media.GetMimetype(), media.GetCaption(), ""
	case *waE2E.StickerMessage:
		return media.GetMimetype(), "", ""
	case *waE2E.DocumentMessage:
		return media.GetMimetype(), media.GetCaption(), media.GetFileName()
	default:
		return "", "", ""
	}
}

func determineExtension(originalFilename, mimeType string) string {
	if originalFilename != "" {
		if ext := filepath.Ext(originalFilename); ext != "" {
			return ext
		}
	}

	switch {
	case mimeType == LottieStickerMimeType, strings.HasPrefix(mimeType, "image/webp"):
		return ".webp"
	case strings.HasPrefix(mimeType, "image/"):
		return ".jpg"
	case strings.HasPrefix(mimeType, "video/"):
		return ".mp4"
	case strings.HasPrefix(mimeType, "audio/"):
		return ".ogg"
	default:
		return ".bin"
	}
}

func sanitizePathSegment(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "..", "_")
	return replacer.Replace(value)
}

func DownloadFromMessage(ctx context.Context, client *whatsmeow.Client, deviceID string, evt *events.Message, media whatsmeow.DownloadableMessage) (utils.ExtractedMedia, error) {
	if evt == nil {
		return utils.ExtractedMedia{}, fmt.Errorf("message event is nil")
	}
	return Download(ctx, client, DownloadRequest{
		DeviceID:  deviceID,
		ChatJID:   evt.Info.Chat.String(),
		MessageID: evt.Info.ID,
		Timestamp: evt.Info.Timestamp,
		Media:     media,
	})
}

// LogDownload logs a successful media download at info level.
func LogDownload(kind, path string) {
	logrus.Infof("%s downloaded to %s", kind, path)
}
