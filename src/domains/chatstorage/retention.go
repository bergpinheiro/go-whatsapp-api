package chatstorage

import (
	"context"
	"time"
)

type PurgeChatStorageRequest struct {
	DeviceID string `json:"device_id"`
	Days     int    `json:"days"`
}

type PurgeChatStorageResult struct {
	DeviceID      string    `json:"device_id"`
	Days          int       `json:"days"`
	Cutoff        time.Time `json:"cutoff"`
	DeletedCount  int64     `json:"deleted_count"`
}

type IChatRetentionUsecase interface {
	PurgeChatStorage(ctx context.Context, req PurgeChatStorageRequest) (*PurgeChatStorageResult, error)
}
