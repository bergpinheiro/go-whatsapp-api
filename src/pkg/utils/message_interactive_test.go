package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
)

func TestBuildPollWebhookPayload(t *testing.T) {
	question := "Favorite color?"
	opt1 := "Blue"
	opt2 := "Red"
	hash1 := "hash-blue"
	count := uint32(1)
	allow := true

	payload := BuildPollWebhookPayload(&waE2E.Message{
		PollCreationMessage: &waE2E.PollCreationMessage{
			Name:                   &question,
			SelectableOptionsCount: &count,
			AllowAddOption:         &allow,
			Options: []*waE2E.PollCreationMessage_Option{
				{OptionName: &opt1, OptionHash: &hash1},
				{OptionName: &opt2},
			},
		},
	})
	if payload == nil {
		t.Fatal("expected poll payload")
	}
	if payload["question"] != question {
		t.Fatalf("question = %v", payload["question"])
	}
	options, ok := payload["options"].([]map[string]any)
	if !ok || len(options) != 2 {
		t.Fatalf("options = %#v", payload["options"])
	}
	if options[0]["name"] != opt1 || options[0]["hash"] != hash1 {
		t.Fatalf("first option = %#v", options[0])
	}
}

func TestBuildButtonResponseWebhookPayload(t *testing.T) {
	text := "Yes"
	id := "btn_yes"
	payload := BuildButtonResponseWebhookPayload(&waE2E.Message{
		ButtonsResponseMessage: &waE2E.ButtonsResponseMessage{
			SelectedButtonID: &id,
			Response:         &waE2E.ButtonsResponseMessage_SelectedDisplayText{SelectedDisplayText: text},
		},
	})
	if payload["selected_display_text"] != text {
		t.Fatalf("selected_display_text = %v", payload["selected_display_text"])
	}
	if payload["selected_button_id"] != id {
		t.Fatalf("selected_button_id = %v", payload["selected_button_id"])
	}
}

func TestBuildListResponseWebhookPayload(t *testing.T) {
	title := "Menu"
	rowID := "row_1"
	payload := BuildListResponseWebhookPayload(&waE2E.Message{
		ListResponseMessage: &waE2E.ListResponseMessage{
			Title: &title,
			SingleSelectReply: &waE2E.ListResponseMessage_SingleSelectReply{
				SelectedRowID: &rowID,
			},
		},
	})
	if payload["title"] != title {
		t.Fatalf("title = %v", payload["title"])
	}
	if payload["selected_row_id"] != rowID {
		t.Fatalf("selected_row_id = %v", payload["selected_row_id"])
	}
}

func TestBuildTemplateButtonResponseWebhookPayload(t *testing.T) {
	text := "Track order"
	id := "track"
	index := uint32(2)
	payload := BuildTemplateButtonResponseWebhookPayload(&waE2E.Message{
		TemplateButtonReplyMessage: &waE2E.TemplateButtonReplyMessage{
			SelectedID:          &id,
			SelectedDisplayText: &text,
			SelectedIndex:       &index,
		},
	})
	if payload["selected_display_text"] != text {
		t.Fatalf("selected_display_text = %v", payload["selected_display_text"])
	}
	if payload["selected_id"] != id {
		t.Fatalf("selected_id = %v", payload["selected_id"])
	}
	if payload["selected_index"] != index {
		t.Fatalf("selected_index = %v", payload["selected_index"])
	}
}

func TestExtractMessageTextFromProtoPollQuestion(t *testing.T) {
	question := "Pick one"
	got := ExtractMessageTextFromProto(&waE2E.Message{
		PollCreationMessage: &waE2E.PollCreationMessage{Name: &question},
	})
	if got != question {
		t.Fatalf("ExtractMessageTextFromProto() = %q, want %q", got, question)
	}
}

func TestExtractPollOptionNames(t *testing.T) {
	opt1 := "Opcao A"
	opt2 := "Opcao B"
	names := ExtractPollOptionNames(&waE2E.Message{
		PollCreationMessage: &waE2E.PollCreationMessage{
			Options: []*waE2E.PollCreationMessage_Option{
				{OptionName: &opt1},
				{OptionName: &opt2},
			},
		},
	})
	if len(names) != 2 || names[0] != opt1 || names[1] != opt2 {
		t.Fatalf("ExtractPollOptionNames() = %#v", names)
	}
}

func TestMatchPollOptionNames(t *testing.T) {
	opt1 := "Opcao A"
	opt2 := "Opcao B"
	hash1 := sha256.Sum256([]byte(opt1))
	hash2 := sha256.Sum256([]byte(opt2))

	matched := MatchPollOptionNames([][]byte{hash1[:], hash2[:]}, []string{opt2, opt1})
	if len(matched) != 2 || matched[0] != opt1 || matched[1] != opt2 {
		t.Fatalf("MatchPollOptionNames() = %#v", matched)
	}

	hexHash := hex.EncodeToString(hash1[:])
	if hexHash == "" {
		t.Fatal("expected non-empty hash")
	}
}
