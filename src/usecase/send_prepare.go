package usecase

import (
	"context"
	"time"

	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/whatsapp"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func (service serviceSend) maybeMarkChatReadBeforeSend(ctx context.Context, client *whatsmeow.Client, request domainSend.BaseRequest) error {
	shouldMark := false
	if request.MarkChatRead != nil {
		shouldMark = *request.MarkChatRead
	} else if service.deviceSettings != nil {
		settings := ResolveDeviceSettings(ctx, service.deviceSettings, deviceStorageID(ctx))
		shouldMark = settings.MarkChatReadOnReply
	}
	if !shouldMark {
		return nil
	}

	chatJID, err := utils.ValidateJidWithLogin(client, request.Phone)
	if err != nil {
		return err
	}

	_, err = MarkChatAsRead(ctx, service.chatStorageRepo, client, chatJID, nil)
	return err
}

func (service serviceSend) maybeComposingBeforeSend(ctx context.Context, client *whatsmeow.Client, request domainSend.BaseRequest) error {
	enabled, durationSec := shouldComposingBeforeSend(ctx, service.deviceSettings, request)
	if !enabled || durationSec <= 0 {
		return nil
	}

	chatJID, err := utils.ValidateJidWithLogin(client, request.Phone)
	if err != nil {
		return err
	}

	if err := client.SendChatPresence(ctx, chatJID, types.ChatPresenceComposing, types.ChatPresenceMedia("")); err != nil {
		return err
	}

	timer := time.NewTimer(time.Duration(durationSec) * time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}

	return client.SendChatPresence(ctx, chatJID, types.ChatPresencePaused, types.ChatPresenceMedia(""))
}

func shouldComposingBeforeSend(ctx context.Context, svc domainDevice.IDeviceSettingsUsecase, request domainSend.BaseRequest) (bool, int) {
	if request.ComposingBeforeSend != nil {
		duration := 3
		if svc != nil {
			settings := ResolveDeviceSettings(ctx, svc, deviceStorageID(ctx))
			if settings.ComposingDurationSec > 0 {
				duration = settings.ComposingDurationSec
			}
		}
		return *request.ComposingBeforeSend, duration
	}
	if svc == nil {
		return false, 0
	}
	settings := ResolveDeviceSettings(ctx, svc, deviceStorageID(ctx))
	return settings.ComposingBeforeSend, settings.ComposingDurationSec
}

func (service serviceSend) prepareOutgoingSend(ctx context.Context, client *whatsmeow.Client, request domainSend.BaseRequest) error {
	if err := service.maybeMarkChatReadBeforeSend(ctx, client, request); err != nil {
		return err
	}
	if err := service.maybeComposingBeforeSend(ctx, client, request); err != nil {
		return err
	}
	whatsapp.TouchPresenceActivityForClient(ctx, deviceStorageID(ctx), client)
	return nil
}
