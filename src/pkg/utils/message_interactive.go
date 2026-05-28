package utils

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

func BuildPollWebhookPayload(msg *waE2E.Message) map[string]any {
	if msg == nil {
		return nil
	}
	poll := msg.GetPollCreationMessage()
	if poll == nil {
		return nil
	}

	result := map[string]any{}
	if question := poll.GetName(); question != "" {
		result["question"] = question
	}
	if count := poll.GetSelectableOptionsCount(); count > 0 {
		result["selectable_options_count"] = count
	}
	if poll.AllowAddOption != nil {
		result["allow_add_option"] = poll.GetAllowAddOption()
	}
	if endTime := poll.GetEndTime(); endTime > 0 {
		result["end_time"] = endTime
	}

	options := poll.GetOptions()
	if len(options) > 0 {
		optionItems := make([]map[string]any, 0, len(options))
		for _, opt := range options {
			if opt == nil {
				continue
			}
			item := map[string]any{}
			if name := opt.GetOptionName(); name != "" {
				item["name"] = name
			}
			if hash := opt.GetOptionHash(); hash != "" {
				item["hash"] = hash
			}
			if len(item) > 0 {
				optionItems = append(optionItems, item)
			}
		}
		if len(optionItems) > 0 {
			result["options"] = optionItems
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

func ExtractPollOptionNames(msg *waE2E.Message) []string {
	if msg == nil {
		return nil
	}
	poll := msg.GetPollCreationMessage()
	if poll == nil {
		poll = msg.GetPollCreationMessageV2()
	}
	if poll == nil {
		poll = msg.GetPollCreationMessageV3()
	}
	if poll == nil {
		poll = msg.GetPollCreationMessageV5()
	}
	if poll == nil {
		poll = msg.GetPollCreationMessageV6()
	}
	if poll == nil {
		return nil
	}

	options := poll.GetOptions()
	names := make([]string, 0, len(options))
	for _, opt := range options {
		if opt == nil {
			continue
		}
		if name := opt.GetOptionName(); name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	return names
}

func MatchPollOptionNames(selectedHashes [][]byte, optionNames []string) []string {
	if len(selectedHashes) == 0 || len(optionNames) == 0 {
		return nil
	}

	nameByHash := make(map[string]string, len(optionNames))
	for _, name := range optionNames {
		hash := sha256.Sum256([]byte(name))
		nameByHash[string(hash[:])] = name
	}

	matched := make([]string, 0, len(selectedHashes))
	for _, selected := range selectedHashes {
		if name, ok := nameByHash[string(selected)]; ok {
			matched = append(matched, name)
		}
	}
	if len(matched) == 0 {
		return nil
	}
	return matched
}

func BuildPollVoteWebhookPayload(ctx context.Context, client *whatsmeow.Client, evt *events.Message, msg *waE2E.Message, pollOptionNames []string) map[string]any {
	if msg == nil {
		return nil
	}
	pollUpdate := msg.GetPollUpdateMessage()
	if pollUpdate == nil {
		return nil
	}

	result := map[string]any{}
	if key := pollUpdate.GetPollCreationMessageKey(); key != nil {
		if id := key.GetID(); id != "" {
			result["poll_message_id"] = id
		}
		if jid := key.GetRemoteJID(); jid != "" {
			result["poll_chat_id"] = jid
		}
		if key.GetFromMe() {
			result["poll_from_me"] = true
		}
	}
	if ts := pollUpdate.GetSenderTimestampMS(); ts > 0 {
		result["sender_timestamp_ms"] = ts
	}

	if client != nil && evt != nil {
		if vote, err := client.DecryptPollVote(ctx, evt); err == nil && vote != nil {
			selectedHashes := make([][]byte, 0, len(vote.GetSelectedOptions()))
			selectedHex := make([]string, 0, len(vote.GetSelectedOptions()))
			for _, option := range vote.GetSelectedOptions() {
				if len(option) == 0 {
					continue
				}
				selectedHashes = append(selectedHashes, append([]byte(nil), option...))
				selectedHex = append(selectedHex, hex.EncodeToString(option))
			}
			if len(selectedHex) > 0 {
				result["selected_options"] = selectedHex
			}
			if names := MatchPollOptionNames(selectedHashes, pollOptionNames); len(names) > 0 {
				result["selected_option_names"] = names
			}
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

func BuildButtonResponseWebhookPayload(msg *waE2E.Message) map[string]any {
	if msg == nil {
		return nil
	}
	buttons := msg.GetButtonsResponseMessage()
	if buttons == nil {
		return nil
	}

	result := map[string]any{}
	if text := buttons.GetSelectedDisplayText(); text != "" {
		result["selected_display_text"] = text
	}
	if id := buttons.GetSelectedButtonID(); id != "" {
		result["selected_button_id"] = id
	}
	if buttons.Type != nil {
		result["type"] = buttons.GetType().String()
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func BuildListResponseWebhookPayload(msg *waE2E.Message) map[string]any {
	if msg == nil {
		return nil
	}
	list := msg.GetListResponseMessage()
	if list == nil {
		return nil
	}

	result := map[string]any{}
	if title := list.GetTitle(); title != "" {
		result["title"] = title
	}
	if description := list.GetDescription(); description != "" {
		result["description"] = description
	}
	if list.ListType != nil {
		result["list_type"] = list.GetListType().String()
	}
	if reply := list.GetSingleSelectReply(); reply != nil {
		if rowID := reply.GetSelectedRowID(); rowID != "" {
			result["selected_row_id"] = rowID
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func BuildTemplateButtonResponseWebhookPayload(msg *waE2E.Message) map[string]any {
	if msg == nil {
		return nil
	}
	template := msg.GetTemplateButtonReplyMessage()
	if template == nil {
		return nil
	}

	result := map[string]any{}
	if text := template.GetSelectedDisplayText(); text != "" {
		result["selected_display_text"] = text
	}
	if id := template.GetSelectedID(); id != "" {
		result["selected_id"] = id
	}
	if template.SelectedIndex != nil {
		result["selected_index"] = template.GetSelectedIndex()
	}
	if template.SelectedCarouselCardIndex != nil {
		result["selected_carousel_card_index"] = template.GetSelectedCarouselCardIndex()
	}
	if len(result) == 0 {
		return nil
	}
	return result
}
