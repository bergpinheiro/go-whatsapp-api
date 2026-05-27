package auth

import "time"

type KeyType string

const (
	KeyTypeGlobal  KeyType = "global"
	KeyTypeAccount KeyType = "account"
	KeyTypeSession KeyType = "session"
)

const APIKeyHeader = "X-API-Key"

type AuthContext struct {
	KeyID     string
	KeyType   KeyType
	AccountID *string
	DeviceID  *string
}

type APIKey struct {
	ID         string
	AccountID  *string
	DeviceID   *string
	KeyType    KeyType
	KeyPrefix  string
	Name       string
	ExpiresAt  *time.Time
	RevokedAt  *time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

type CreateAPIKeyResult struct {
	Key      APIKey
	PlainKey string
}
