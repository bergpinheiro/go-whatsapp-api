package whatsapp

import (
	"context"
	"testing"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/stretchr/testify/assert"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestBuildEventPayloadIncludesIsFromMe(t *testing.T) {
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("123", types.DefaultUserServer),
				IsFromMe: true,
			},
			ID:        "MSG123",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			Conversation: protoString("hello"),
		},
	}

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessage {
		t.Fatalf("expected event type %s, got %s", EventTypeMessage, eventType)
	}
	if value, ok := payload["is_from_me"]; !ok {
		t.Fatalf("expected is_from_me in payload")
	} else if isFromMe, ok := value.(bool); !ok || !isFromMe {
		t.Fatalf("expected is_from_me=true, got %v", value)
	}
	if value, ok := payload["message_source"]; !ok {
		t.Fatalf("expected message_source in payload")
	} else if value != MessageSourceWhatsApp {
		t.Fatalf("expected message_source=%s, got %v", MessageSourceWhatsApp, value)
	}
}

func TestBuildEventPayloadMessageSourceContact(t *testing.T) {
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG456",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			Conversation: protoString("hello"),
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if payload["message_source"] != MessageSourceContact {
		t.Fatalf("expected message_source=%s, got %v", MessageSourceContact, payload["message_source"])
	}
}

func TestForwardAPISentMessageToWebhookSetsAPISource(t *testing.T) {
	originalSubmit := submitWebhookFnWithConfig
	defer func() { submitWebhookFnWithConfig = originalSubmit }()

	done := make(chan map[string]any, 1)
	submitWebhookFnWithConfig = func(_ context.Context, payload map[string]any, _ string, _ webhookDeliveryConfig) error {
		done <- payload
		return nil
	}

	inst := NewDeviceInstance("berg", nil, nil)
	ctx := ContextWithDevice(context.Background(), inst)
	SetDeviceSettingsProvider(&webhookSettingsTestProvider{})
	defer SetDeviceSettingsProvider(nil)

	clientJID := types.NewJID("5511999999999", types.DefaultUserServer)
	client := &whatsmeow.Client{
		Store: &store.Device{
			ID: &clientJID,
		},
	}

	recipient := types.NewJID("558591203123", types.DefaultUserServer)
	msg := &waE2E.Message{Conversation: protoString("via api")}
	err := ForwardAPISentMessageToWebhook(ctx, client, "API-MSG-1", recipient, msg, time.Date(2026, time.May, 27, 20, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ForwardAPISentMessageToWebhook() error = %v", err)
	}

	select {
	case payload := <-done:
		if payload["session_id"] != "berg" {
			t.Fatalf("expected session_id=berg, got %v", payload["session_id"])
		}
		inner, ok := payload["payload"].(map[string]any)
		if !ok {
			t.Fatalf("expected payload map, got %T", payload["payload"])
		}
		if inner["message_source"] != MessageSourceAPI {
			t.Fatalf("expected message_source=%s, got %v", MessageSourceAPI, inner["message_source"])
		}
		if inner["is_from_me"] != true {
			t.Fatalf("expected is_from_me=true, got %v", inner["is_from_me"])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for webhook payload")
	}
}

func TestBuildEventPayloadRevokedIncludesIsFromMe(t *testing.T) {
	key := &waCommon.MessageKey{
		RemoteJID: protoString("123@s.whatsapp.net"),
		FromMe:    protoBool(true),
		ID:        protoString("REV123"),
	}
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("123", types.DefaultUserServer),
				IsFromMe: true,
			},
			ID:        "MSG124",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ProtocolMessage: &waE2E.ProtocolMessage{
				Type: protoProtocolMessageType(waE2E.ProtocolMessage_REVOKE),
				Key:  key,
			},
		},
	}

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessageRevoked {
		t.Fatalf("expected event type %s, got %s", EventTypeMessageRevoked, eventType)
	}
	if value, ok := payload["is_from_me"]; !ok {
		t.Fatalf("expected is_from_me in payload")
	} else if isFromMe, ok := value.(bool); !ok || !isFromMe {
		t.Fatalf("expected is_from_me=true, got %v", value)
	}
}

func TestBuildEventPayloadReactionIncludesTargetMessageID(t *testing.T) {
	evt := reactionEventForTest("reaction-event-1", "MSG100", "\U0001f44d")

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessageReaction {
		t.Fatalf("expected event type %s, got %s", EventTypeMessageReaction, eventType)
	}
	if got := payload["reaction"]; got != "\U0001f44d" {
		t.Fatalf("expected reaction payload, got %v", got)
	}
	if got := payload["reacted_message_id"]; got != "MSG100" {
		t.Fatalf("expected reacted message id MSG100, got %v", got)
	}
}

func TestBuildEventPayloadReactionWithoutKeyDoesNotPanic(t *testing.T) {
	evt := reactionEventForTest("reaction-event-2", "MSG101", "\U0001f44d")
	evt.Message.ReactionMessage.Key = nil

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessageReaction {
		t.Fatalf("expected event type %s, got %s", EventTypeMessageReaction, eventType)
	}
	if _, ok := payload["reacted_message_id"]; ok {
		t.Fatalf("expected no reacted_message_id when reaction key is missing")
	}
}

func protoString(value string) *string {
	return &value
}

func protoBool(value bool) *bool {
	return &value
}

func protoProtocolMessageType(value waE2E.ProtocolMessage_Type) *waE2E.ProtocolMessage_Type {
	return &value
}

func TestBuildEventPayloadImageWithCaption(t *testing.T) {
	config.MediaAutoDownload = false
	caption := "Check this out!"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG200",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ImageMessage: &waE2E.ImageMessage{
				Caption: &caption,
			},
		},
	}

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessage {
		t.Fatalf("expected event type %s, got %s", EventTypeMessage, eventType)
	}
	body, ok := payload["body"]
	if !ok {
		t.Fatal("expected body in payload for image with caption")
	}
	if body != "Check this out!" {
		t.Fatalf("expected body='Check this out!', got %v", body)
	}
}

func TestBuildEventPayloadVideoWithCaption(t *testing.T) {
	config.MediaAutoDownload = false
	caption := "Watch this video"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG201",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			VideoMessage: &waE2E.VideoMessage{
				Caption: &caption,
			},
		},
	}

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessage {
		t.Fatalf("expected event type %s, got %s", EventTypeMessage, eventType)
	}
	body, ok := payload["body"]
	if !ok {
		t.Fatal("expected body in payload for video with caption")
	}
	if body != "Watch this video" {
		t.Fatalf("expected body='Watch this video', got %v", body)
	}
}

func TestBuildEventPayloadImageWithoutCaption(t *testing.T) {
	config.MediaAutoDownload = false
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG202",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ImageMessage: &waE2E.ImageMessage{},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if _, ok := payload["body"]; ok {
		t.Fatal("expected no body in payload for image without caption")
	}
}

func TestBuildEventPayloadDocumentWithCaption(t *testing.T) {
	config.MediaAutoDownload = false
	caption := "Important document"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG203",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			DocumentMessage: &waE2E.DocumentMessage{
				Caption: &caption,
			},
		},
	}

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypeMessage {
		t.Fatalf("expected event type %s, got %s", EventTypeMessage, eventType)
	}
	body, ok := payload["body"]
	if !ok {
		t.Fatal("expected body in payload for document with caption")
	}
	if body != "Important document" {
		t.Fatalf("expected body='Important document', got %v", body)
	}
}

func TestBuildEventPayloadQuotedBodyUsesQuotedCaption(t *testing.T) {
	oldAutoDownload := config.MediaAutoDownload
	config.MediaAutoDownload = false
	t.Cleanup(func() {
		config.MediaAutoDownload = oldAutoDownload
	})

	tests := []struct {
		name           string
		quotedMessage  func(*string) *waE2E.Message
		wantQuotedBody string
	}{
		{
			name: "uses quoted image caption",
			quotedMessage: func(caption *string) *waE2E.Message {
				return &waE2E.Message{
					ImageMessage: &waE2E.ImageMessage{
						Caption: caption,
					},
				}
			},
			wantQuotedBody: "Launch checklist",
		},
		{
			name: "uses quoted document caption",
			quotedMessage: func(caption *string) *waE2E.Message {
				return &waE2E.Message{
					DocumentMessage: &waE2E.DocumentMessage{
						Caption: caption,
					},
				}
			},
			wantQuotedBody: "Project brief",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replyText := "Thanks for the update"
			quotedCaption := tt.wantQuotedBody
			evt := &events.Message{
				Info: types.MessageInfo{
					MessageSource: types.MessageSource{
						Chat:     types.NewJID("123", types.DefaultUserServer),
						Sender:   types.NewJID("456", types.DefaultUserServer),
						IsFromMe: false,
					},
					ID:        "MSG206",
					Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
				},
				Message: &waE2E.Message{
					ExtendedTextMessage: &waE2E.ExtendedTextMessage{
						Text: &replyText,
						ContextInfo: &waE2E.ContextInfo{
							StanzaID:      protoString("QUOTE206"),
							QuotedMessage: tt.quotedMessage(&quotedCaption),
						},
					},
				},
			}

			eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
			assert.NoError(t, err)
			assert.Equal(t, EventTypeMessage, eventType)
			assert.Contains(t, payload, "quoted_body")
			assert.Equal(t, tt.wantQuotedBody, payload["quoted_body"])
		})
	}
}

func TestBuildEventPayloadContactIncludesPhoneNumber(t *testing.T) {
	name := "Alice"
	vcard := "BEGIN:VCARD\nVERSION:3.0\nN:;Alice;;;\nFN:Alice\nTEL;type=Mobile:+62 812 3456 7890\nEND:VCARD"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG204",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ContactMessage: &waE2E.ContactMessage{
				DisplayName: &name,
				Vcard:       &vcard,
			},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	contact, ok := payload["contact"].(webhookContactPayload)
	if !ok {
		t.Fatalf("expected contact payload to be webhookContactPayload, got %T", payload["contact"])
	}
	if contact.DisplayName != "Alice" {
		t.Fatalf("expected display name Alice, got %q", contact.DisplayName)
	}
	if contact.PhoneNumber != "+62 812 3456 7890" {
		t.Fatalf("expected phone number from vCard, got %q", contact.PhoneNumber)
	}
}

func TestBuildEventPayloadContactsArrayIncludesPhoneNumbers(t *testing.T) {
	nameOne := "Alice"
	vcardOne := "BEGIN:VCARD\nVERSION:3.0\nN:;Alice;;;\nFN:Alice\nTEL;type=Mobile:+62 812 3456 7890\nEND:VCARD"
	nameTwo := "Bob"
	vcardTwo := "BEGIN:VCARD\nVERSION:3.0\nN:;Bob;;;\nFN:Bob\nTEL;type=Mobile:+62 813 9876 5432\nEND:VCARD"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "MSG205",
			Timestamp: time.Date(2026, time.February, 8, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ContactsArrayMessage: &waE2E.ContactsArrayMessage{
				Contacts: []*waE2E.ContactMessage{
					{
						DisplayName: &nameOne,
						Vcard:       &vcardOne,
					},
					{
						DisplayName: &nameTwo,
						Vcard:       &vcardTwo,
					},
				},
			},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	contacts, ok := payload["contacts_array"].([]webhookContactPayload)
	if !ok {
		t.Fatalf("expected contacts_array to be []webhookContactPayload, got %T", payload["contacts_array"])
	}
	if len(contacts) != 2 {
		t.Fatalf("expected 2 contacts, got %d", len(contacts))
	}
	if contacts[0].PhoneNumber != "+62 812 3456 7890" {
		t.Fatalf("expected first phone number, got %q", contacts[0].PhoneNumber)
	}
	if contacts[1].PhoneNumber != "+62 813 9876 5432" {
		t.Fatalf("expected second phone number, got %q", contacts[1].PhoneNumber)
	}
}

func TestBuildEventPayloadPollCreation(t *testing.T) {
	question := "Best framework?"
	opt := "Go"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "POLL1",
			Timestamp: time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			PollCreationMessage: &waE2E.PollCreationMessage{
				Name: &question,
				Options: []*waE2E.PollCreationMessage_Option{
					{OptionName: &opt},
				},
			},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("buildEventPayload() error = %v", err)
	}
	if payload["body"] != question {
		t.Fatalf("body = %v, want %q", payload["body"], question)
	}
	poll, ok := payload["poll"].(map[string]any)
	if !ok {
		t.Fatalf("poll payload missing, got %#v", payload["poll"])
	}
	if poll["question"] != question {
		t.Fatalf("poll.question = %v", poll["question"])
	}
	if got := LookupPollOptions("POLL1"); len(got) != 1 || got[0] != opt {
		t.Fatalf("LookupPollOptions(POLL1) = %#v, want [%q]", got, opt)
	}
}

func TestBuildEventPayloadButtonResponse(t *testing.T) {
	text := "Confirm"
	id := "confirm_btn"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "BTN1",
			Timestamp: time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ButtonsResponseMessage: &waE2E.ButtonsResponseMessage{
				SelectedButtonID: &id,
				Response:         &waE2E.ButtonsResponseMessage_SelectedDisplayText{SelectedDisplayText: text},
			},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("buildEventPayload() error = %v", err)
	}
	if payload["body"] != text {
		t.Fatalf("body = %v, want %q", payload["body"], text)
	}
	button, ok := payload["button_response"].(map[string]any)
	if !ok {
		t.Fatalf("button_response missing")
	}
	if button["selected_button_id"] != id {
		t.Fatalf("selected_button_id = %v", button["selected_button_id"])
	}
}

func TestBuildEventPayloadListResponse(t *testing.T) {
	title := "Products"
	rowID := "prod_42"
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "LIST1",
			Timestamp: time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			ListResponseMessage: &waE2E.ListResponseMessage{
				Title: &title,
				SingleSelectReply: &waE2E.ListResponseMessage_SingleSelectReply{
					SelectedRowID: &rowID,
				},
			},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("buildEventPayload() error = %v", err)
	}
	if payload["body"] != title {
		t.Fatalf("body = %v, want %q", payload["body"], title)
	}
	list, ok := payload["list_response"].(map[string]any)
	if !ok {
		t.Fatalf("list_response missing")
	}
	if list["selected_row_id"] != rowID {
		t.Fatalf("selected_row_id = %v", list["selected_row_id"])
	}
}

func TestBuildEventPayloadPollVoteMetadata(t *testing.T) {
	pollID := "POLL-ORIG"
	chatJID := "123@s.whatsapp.net"
	fromMe := true
	RegisterPollOptions(pollID, []string{"Opcao A", "Opcao B"})

	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     types.NewJID("123", types.DefaultUserServer),
				Sender:   types.NewJID("456", types.DefaultUserServer),
				IsFromMe: false,
			},
			ID:        "VOTE1",
			Timestamp: time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC),
		},
		Message: &waE2E.Message{
			PollUpdateMessage: &waE2E.PollUpdateMessage{
				PollCreationMessageKey: &waCommon.MessageKey{
					ID:        &pollID,
					RemoteJID: &chatJID,
					FromMe:    &fromMe,
				},
			},
		},
	}

	_, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("buildEventPayload() error = %v", err)
	}
	vote, ok := payload["poll_vote"].(map[string]any)
	if !ok {
		t.Fatalf("poll_vote missing")
	}
	if vote["poll_message_id"] != pollID {
		t.Fatalf("poll_message_id = %v", vote["poll_message_id"])
	}
	if vote["poll_chat_id"] != chatJID {
		t.Fatalf("poll_chat_id = %v", vote["poll_chat_id"])
	}
	if vote["poll_from_me"] != true {
		t.Fatalf("poll_from_me = %v", vote["poll_from_me"])
	}
}
