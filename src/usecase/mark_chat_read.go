package usecase

import (
	"context"
	"fmt"
	"time"

	domainChatStorage "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/chatstorage"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/whatsapp"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/sirupsen/logrus"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// MarkChatAsRead marks all incoming messages in a chat as read and syncs app state.
func MarkChatAsRead(
	ctx context.Context,
	repo domainChatStorage.IChatStorageRepository,
	client *whatsmeow.Client,
	chatJID types.JID,
	lastMessageID *string,
) (markedCount int, err error) {
	if client == nil {
		return 0, fmt.Errorf("whatsapp client is not available")
	}

	deviceID := deviceIDFromContext(ctx)
	isFromMe := false
	filter := &domainChatStorage.MessageFilter{
		DeviceID: deviceID,
		ChatJID:  chatJID.String(),
		IsFromMe: &isFromMe,
		Limit:    1000,
	}

	messages, err := repo.GetMessages(filter)
	if err != nil {
		return 0, err
	}

	if lastMessageID != nil && *lastMessageID != "" {
		messages, err = filterMessagesUpToID(messages, *lastMessageID)
		if err != nil {
			return 0, err
		}
	}

	latestTime := time.Now()
	var latestMessage *domainChatStorage.Message
	grouped := make(map[string][]types.MessageID)

	for _, message := range messages {
		if message == nil || message.IsFromMe {
			continue
		}
		grouped[message.Sender] = append(grouped[message.Sender], message.ID)
		if latestMessage == nil || message.Timestamp.After(latestMessage.Timestamp) {
			latestMessage = message
			latestTime = message.Timestamp
		}
	}

	for sender, ids := range grouped {
		if len(ids) == 0 {
			continue
		}
		senderJID, parseErr := types.ParseJID(sender)
		if parseErr != nil {
			senderJID = chatJID
		}
		if markErr := client.MarkRead(ctx, ids, time.Now(), chatJID, senderJID); markErr != nil {
			logrus.WithError(markErr).WithFields(logrus.Fields{
				"chat_jid": chatJID.String(),
				"sender":   sender,
				"count":    len(ids),
			}).Warn("failed to mark messages as read")
			continue
		}
		markedCount += len(ids)
	}

	var messageKey *waCommon.MessageKey
	if latestMessage != nil {
		messageKey = &waCommon.MessageKey{
			RemoteJID: proto.String(chatJID.String()),
			FromMe:    proto.Bool(false),
			ID:        proto.String(latestMessage.ID),
		}
	}

	patch := appstate.BuildMarkChatAsRead(chatJID, true, latestTime, messageKey)
	if appErr := client.SendAppState(ctx, patch); appErr != nil {
		logrus.WithError(appErr).WithField("chat_jid", chatJID.String()).Warn("failed to sync mark-chat-as-read app state")
	}

	whatsapp.TouchPresenceActivityForClient(ctx, deviceStorageID(ctx), client)

	return markedCount, nil
}

func filterMessagesUpToID(messages []*domainChatStorage.Message, lastMessageID string) ([]*domainChatStorage.Message, error) {
	var cutoff time.Time
	found := false
	for _, message := range messages {
		if message != nil && message.ID == lastMessageID {
			cutoff = message.Timestamp
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("last_message_id not found in chat history")
	}

	filtered := make([]*domainChatStorage.Message, 0, len(messages))
	for _, message := range messages {
		if message != nil && !message.Timestamp.After(cutoff) {
			filtered = append(filtered, message)
		}
	}
	return filtered, nil
}

func resolveChatJID(client *whatsmeow.Client, chatJID string, phone string) (types.JID, error) {
	if phone != "" {
		return utils.ValidateJidWithLogin(client, phone)
	}
	if chatJID == "" {
		return types.EmptyJID, fmt.Errorf("phone or chat_jid is required")
	}
	parsed, err := types.ParseJID(chatJID)
	if err != nil {
		return types.EmptyJID, fmt.Errorf("invalid chat_jid: %w", err)
	}
	if client != nil && !client.IsLoggedIn() {
		return types.EmptyJID, fmt.Errorf("whatsapp client is not logged in")
	}
	return parsed, nil
}

func deviceStorageID(ctx context.Context) string {
	if inst, ok := whatsapp.DeviceFromContext(ctx); ok && inst != nil {
		if jid := inst.JID(); jid != "" {
			return jid
		}
		return inst.ID()
	}
	return deviceIDFromContext(ctx)
}
