package whatsapp

import (
	"sync"
	"time"
)

const apiSentMessageCacheTTL = 2 * time.Minute

var apiSentMessageCache sync.Map

func markMessageSentViaAPI(messageID string) {
	if messageID == "" {
		return
	}
	apiSentMessageCache.Store(messageID, time.Now())
}

func wasMessageSentViaAPI(messageID string) bool {
	if messageID == "" {
		return false
	}
	value, ok := apiSentMessageCache.Load(messageID)
	if !ok {
		return false
	}
	sentAt, ok := value.(time.Time)
	if !ok {
		apiSentMessageCache.Delete(messageID)
		return false
	}
	if time.Since(sentAt) > apiSentMessageCacheTTL {
		apiSentMessageCache.Delete(messageID)
		return false
	}
	return true
}
