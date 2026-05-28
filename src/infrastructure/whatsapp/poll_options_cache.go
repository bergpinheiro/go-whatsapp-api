package whatsapp

import (
	"sync"
	"time"
)

const pollOptionsCacheTTL = 7 * 24 * time.Hour

type pollOptionsEntry struct {
	options   []string
	expiresAt time.Time
}

var pollOptionsCache sync.Map

func RegisterPollOptions(messageID string, options []string) {
	if messageID == "" || len(options) == 0 {
		return
	}
	copied := append([]string(nil), options...)
	pollOptionsCache.Store(messageID, pollOptionsEntry{
		options:   copied,
		expiresAt: time.Now().Add(pollOptionsCacheTTL),
	})
}

func LookupPollOptions(messageID string) []string {
	if messageID == "" {
		return nil
	}
	value, ok := pollOptionsCache.Load(messageID)
	if !ok {
		return nil
	}
	entry, ok := value.(pollOptionsEntry)
	if !ok {
		pollOptionsCache.Delete(messageID)
		return nil
	}
	if time.Now().After(entry.expiresAt) {
		pollOptionsCache.Delete(messageID)
		return nil
	}
	return append([]string(nil), entry.options...)
}
