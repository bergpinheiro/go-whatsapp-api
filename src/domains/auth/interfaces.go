package auth

import (
	"context"
	"time"

	domainAccount "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/account"
)

type IAuthRepository interface {
	InitializeSchema() error

	CreateAccount(ctx context.Context, account *domainAccount.Account) error
	GetAccountByID(ctx context.Context, id string) (*domainAccount.Account, error)
	GetAccountBySlug(ctx context.Context, slug string) (*domainAccount.Account, error)
	ListAccounts(ctx context.Context) ([]domainAccount.Account, error)
	UpdateAccount(ctx context.Context, account *domainAccount.Account) error

	BindDeviceToAccount(ctx context.Context, deviceID, accountID string) error
	UnbindDevice(ctx context.Context, deviceID string) error
	GetDeviceAccountID(ctx context.Context, deviceID string) (string, error)
	CountDevicesByAccount(ctx context.Context, accountID string) (int, error)
	ListDeviceIDsByAccount(ctx context.Context, accountID string) ([]string, error)

	CreateAPIKey(ctx context.Context, key *APIKey, keyHash string) error
	GetAPIKeyByPrefix(ctx context.Context, prefix string) (*APIKey, string, error)
	ListAPIKeysByAccount(ctx context.Context, accountID string) ([]APIKey, error)
	ListAPIKeysByDevice(ctx context.Context, deviceID string) ([]APIKey, error)
	RevokeAPIKey(ctx context.Context, keyID string) error
	RevokeAPIKeysByDevice(ctx context.Context, deviceID string) error
	TouchAPIKeyLastUsed(ctx context.Context, keyID string) error
	UpsertGlobalKeyFromEnv(ctx context.Context, prefix, keyHash, name string) error

	GetSettingsRaw(ctx context.Context, deviceID string) (rawJSON []byte, exists bool, err error)
	UpsertSettingsRaw(ctx context.Context, deviceID string, rawJSON []byte) error
	DeleteSettings(ctx context.Context, deviceID string) error
}

type IAuthUsecase interface {
	ValidateAPIKey(ctx context.Context, plainKey string) (*AuthContext, error)

	CreateAccount(ctx context.Context, req domainAccount.CreateAccountRequest) (*domainAccount.Account, error)
	ListAccounts(ctx context.Context) ([]domainAccount.Account, error)
	GetAccount(ctx context.Context, accountID string) (*domainAccount.Account, error)
	UpdateAccount(ctx context.Context, accountID string, req domainAccount.UpdateAccountRequest) (*domainAccount.Account, error)

	CreateAccountKey(ctx context.Context, accountID, name string, expiresAt *time.Time) (*CreateAPIKeyResult, error)
	CreateSessionKey(ctx context.Context, deviceID, name string, expiresAt *time.Time) (*CreateAPIKeyResult, error)
	ListAccessibleKeys(ctx context.Context) ([]APIKey, error)
	RevokeKey(ctx context.Context, keyID string) error

	CanAccessDevice(ctx context.Context, deviceID string) error
	CanManageDevices(ctx context.Context) error
	ResolveAccountIDForNewDevice(ctx context.Context, requestedAccountID string) (string, error)
	BindDevice(ctx context.Context, deviceID, accountID string) error
	UnbindDevice(ctx context.Context, deviceID string) error
	AllowedDeviceIDs(ctx context.Context) ([]string, bool, error)
}
