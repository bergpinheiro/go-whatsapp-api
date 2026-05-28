package whatsapp

import (
	"testing"
)

func TestPollOptionsCacheRegisterAndLookup(t *testing.T) {
	messageID := "poll-cache-test-id"
	options := []string{"Opcao A", "Opcao B"}

	RegisterPollOptions(messageID, options)
	got := LookupPollOptions(messageID)
	if len(got) != len(options) {
		t.Fatalf("LookupPollOptions() len = %d, want %d", len(got), len(options))
	}
	for i, want := range options {
		if got[i] != want {
			t.Fatalf("option[%d] = %q, want %q", i, got[i], want)
		}
	}

	got[0] = "mutated"
	if again := LookupPollOptions(messageID); again[0] != options[0] {
		t.Fatalf("cache should return a copy, got %q", again[0])
	}
}
