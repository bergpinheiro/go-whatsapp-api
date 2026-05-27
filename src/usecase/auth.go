package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	domainAccount "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/account"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	infraAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/auth"
	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
	"github.com/google/uuid"
)

type authService struct {
	repo domainAuth.IAuthRepository
}

func NewAuthService(repo domainAuth.IAuthRepository) domainAuth.IAuthUsecase {
	return &authService{repo: repo}
}

func (s *authService) ValidateAPIKey(ctx context.Context, plainKey string) (*domainAuth.AuthContext, error) {
	prefix, err := infraAuth.LookupPrefixFromPlainKey(plainKey)
	if err != nil {
		return nil, pkgError.AuthError("invalid api key format")
	}

	storedKey, hash, err := s.repo.GetAPIKeyByPrefix(ctx, prefix)
	if err != nil {
		return nil, err
	}
	if storedKey == nil {
		return nil, pkgError.AuthError("invalid api key")
	}
	if storedKey.RevokedAt != nil {
		return nil, pkgError.AuthError("api key revoked")
	}
	if storedKey.ExpiresAt != nil && time.Now().After(*storedKey.ExpiresAt) {
		return nil, pkgError.AuthError("api key expired")
	}
	if !infraAuth.CompareAPIKey(hash, plainKey) {
		return nil, pkgError.AuthError("invalid api key")
	}

	if storedKey.KeyType == domainAuth.KeyTypeAccount && storedKey.AccountID != nil {
		account, err := s.repo.GetAccountByID(ctx, *storedKey.AccountID)
		if err != nil {
			return nil, err
		}
		if account == nil || account.Status != domainAccount.StatusActive {
			return nil, pkgError.AuthError("account is not active")
		}
	}

	_ = s.repo.TouchAPIKeyLastUsed(ctx, storedKey.ID)

	return &domainAuth.AuthContext{
		KeyID:     storedKey.ID,
		KeyType:   storedKey.KeyType,
		AccountID: storedKey.AccountID,
		DeviceID:  storedKey.DeviceID,
	}, nil
}

func (s *authService) CreateAccount(ctx context.Context, req domainAccount.CreateAccountRequest) (*domainAccount.Account, error) {
	if err := s.requireGlobal(ctx); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	slug := strings.TrimSpace(req.Slug)
	if name == "" || slug == "" {
		return nil, fmt.Errorf("name and slug are required")
	}

	if existing, err := s.repo.GetAccountBySlug(ctx, slug); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("account slug already exists")
	}

	maxDevices := req.MaxDevices
	if maxDevices <= 0 {
		maxDevices = 5
	}

	account := &domainAccount.Account{
		ID:         uuid.NewString(),
		Name:       name,
		Slug:       slug,
		MaxDevices: maxDevices,
		Status:     domainAccount.StatusActive,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	if err := s.repo.CreateAccount(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *authService) ListAccounts(ctx context.Context) ([]domainAccount.Account, error) {
	if err := s.requireGlobal(ctx); err != nil {
		return nil, err
	}
	return s.repo.ListAccounts(ctx)
}

func (s *authService) GetAccount(ctx context.Context, accountID string) (*domainAccount.Account, error) {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return nil, pkgError.AuthError("authentication required")
	}
	if authCtx.IsGlobal() {
		return s.repo.GetAccountByID(ctx, accountID)
	}
	if authCtx.IsAccount() && authCtx.AccountID != nil && *authCtx.AccountID == accountID {
		return s.repo.GetAccountByID(ctx, accountID)
	}
	return nil, pkgError.AuthError("forbidden")
}

func (s *authService) UpdateAccount(ctx context.Context, accountID string, req domainAccount.UpdateAccountRequest) (*domainAccount.Account, error) {
	if err := s.requireGlobal(ctx); err != nil {
		return nil, err
	}

	account, err := s.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, fmt.Errorf("account not found")
	}

	if req.Name != nil {
		account.Name = strings.TrimSpace(*req.Name)
	}
	if req.MaxDevices != nil {
		account.MaxDevices = *req.MaxDevices
	}
	if req.Status != nil {
		account.Status = strings.TrimSpace(*req.Status)
	}

	if err := s.repo.UpdateAccount(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *authService) CreateAccountKey(ctx context.Context, accountID, name string, expiresAt *time.Time) (*domainAuth.CreateAPIKeyResult, error) {
	if err := s.requireGlobal(ctx); err != nil {
		return nil, err
	}

	account, err := s.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, fmt.Errorf("account not found")
	}

	return s.createKey(ctx, domainAuth.KeyTypeAccount, &accountID, nil, name, expiresAt)
}

func (s *authService) CreateSessionKey(ctx context.Context, deviceID, name string, expiresAt *time.Time) (*domainAuth.CreateAPIKeyResult, error) {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return nil, pkgError.AuthError("authentication required")
	}
	if authCtx.IsSession() {
		return nil, pkgError.AuthError("session keys cannot create other keys")
	}

	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return nil, fmt.Errorf("device_id is required")
	}
	if err := s.CanAccessDevice(ctx, deviceID); err != nil {
		return nil, err
	}

	accountID, err := s.repo.GetDeviceAccountID(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if accountID == "" && !authCtx.IsGlobal() {
		return nil, fmt.Errorf("device is not bound to an account")
	}

	var accountRef *string
	if accountID != "" {
		accountRef = &accountID
	}

	return s.createKey(ctx, domainAuth.KeyTypeSession, accountRef, &deviceID, name, expiresAt)
}

func (s *authService) ListAccessibleKeys(ctx context.Context) ([]domainAuth.APIKey, error) {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return nil, pkgError.AuthError("authentication required")
	}

	switch authCtx.KeyType {
	case domainAuth.KeyTypeGlobal:
		var keys []domainAuth.APIKey
		accounts, err := s.repo.ListAccounts(ctx)
		if err != nil {
			return nil, err
		}
		for _, account := range accounts {
			accountKeys, err := s.repo.ListAPIKeysByAccount(ctx, account.ID)
			if err != nil {
				return nil, err
			}
			keys = append(keys, accountKeys...)
		}
		return keys, nil
	case domainAuth.KeyTypeAccount:
		if authCtx.AccountID == nil {
			return nil, pkgError.AuthError("invalid account key")
		}
		return s.repo.ListAPIKeysByAccount(ctx, *authCtx.AccountID)
	default:
		return nil, pkgError.AuthError("forbidden")
	}
}

func (s *authService) RevokeKey(ctx context.Context, keyID string) error {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return pkgError.AuthError("authentication required")
	}
	if authCtx.IsSession() {
		return pkgError.AuthError("forbidden")
	}

	if authCtx.IsGlobal() {
		return s.repo.RevokeAPIKey(ctx, keyID)
	}

	if authCtx.IsAccount() && authCtx.AccountID != nil {
		keys, err := s.repo.ListAPIKeysByAccount(ctx, *authCtx.AccountID)
		if err != nil {
			return err
		}
		for _, key := range keys {
			if key.ID == keyID {
				return s.repo.RevokeAPIKey(ctx, keyID)
			}
		}
		deviceIDs, err := s.repo.ListDeviceIDsByAccount(ctx, *authCtx.AccountID)
		if err != nil {
			return err
		}
		for _, deviceID := range deviceIDs {
			deviceKeys, err := s.repo.ListAPIKeysByDevice(ctx, deviceID)
			if err != nil {
				return err
			}
			for _, key := range deviceKeys {
				if key.ID == keyID {
					return s.repo.RevokeAPIKey(ctx, keyID)
				}
			}
		}
	}

	return pkgError.AuthError("forbidden")
}

func (s *authService) CanAccessDevice(ctx context.Context, deviceID string) error {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return pkgError.AuthError("authentication required")
	}
	if authCtx.IsGlobal() {
		return nil
	}
	if authCtx.IsSession() {
		if authCtx.DeviceID != nil && *authCtx.DeviceID == deviceID {
			return nil
		}
		return pkgError.AuthError("forbidden")
	}
	if authCtx.IsAccount() && authCtx.AccountID != nil {
		ownerID, err := s.repo.GetDeviceAccountID(ctx, deviceID)
		if err != nil {
			return err
		}
		if ownerID == *authCtx.AccountID {
			return nil
		}
		return pkgError.AuthError("forbidden")
	}
	return pkgError.AuthError("forbidden")
}

func (s *authService) CanManageDevices(ctx context.Context) error {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return pkgError.AuthError("authentication required")
	}
	if authCtx.IsSession() {
		return pkgError.AuthError("session keys cannot manage devices")
	}
	return nil
}

func (s *authService) ResolveAccountIDForNewDevice(ctx context.Context, requestedAccountID string) (string, error) {
	if err := s.CanManageDevices(ctx); err != nil {
		return "", err
	}

	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx.IsAccount() {
		if authCtx.AccountID == nil {
			return "", pkgError.AuthError("invalid account key")
		}
		if err := s.ensureDeviceCapacity(ctx, *authCtx.AccountID); err != nil {
			return "", err
		}
		return *authCtx.AccountID, nil
	}

	if !authCtx.IsGlobal() {
		return "", pkgError.AuthError("forbidden")
	}

	requestedAccountID = strings.TrimSpace(requestedAccountID)
	if requestedAccountID == "" {
		return "", fmt.Errorf("account_id is required for global keys")
	}
	account, err := s.repo.GetAccountByID(ctx, requestedAccountID)
	if err != nil {
		return "", err
	}
	if account == nil {
		return "", fmt.Errorf("account not found")
	}
	if err := s.ensureDeviceCapacity(ctx, requestedAccountID); err != nil {
		return "", err
	}
	return requestedAccountID, nil
}

func (s *authService) ensureDeviceCapacity(ctx context.Context, accountID string) error {
	account, err := s.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if account == nil {
		return fmt.Errorf("account not found")
	}
	if account.Status != domainAccount.StatusActive {
		return fmt.Errorf("account is not active")
	}

	count, err := s.repo.CountDevicesByAccount(ctx, accountID)
	if err != nil {
		return err
	}
	if count >= account.MaxDevices {
		return fmt.Errorf("account reached max devices limit (%d)", account.MaxDevices)
	}
	return nil
}

func (s *authService) createKey(
	ctx context.Context,
	keyType domainAuth.KeyType,
	accountID *string,
	deviceID *string,
	name string,
	expiresAt *time.Time,
) (*domainAuth.CreateAPIKeyResult, error) {
	plainKey, prefix, err := infraAuth.GenerateAPIKey(keyType)
	if err != nil {
		return nil, err
	}
	hash, err := infraAuth.HashAPIKey(plainKey)
	if err != nil {
		return nil, err
	}

	key := &domainAuth.APIKey{
		ID:        uuid.NewString(),
		AccountID: accountID,
		DeviceID:  deviceID,
		KeyType:   keyType,
		KeyPrefix: prefix,
		Name:      strings.TrimSpace(name),
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.CreateAPIKey(ctx, key, hash); err != nil {
		return nil, err
	}

	return &domainAuth.CreateAPIKeyResult{
		Key:      *key,
		PlainKey: plainKey,
	}, nil
}

func (s *authService) requireGlobal(ctx context.Context) error {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return pkgError.AuthError("authentication required")
	}
	if !authCtx.IsGlobal() {
		return pkgError.AuthError("global key required")
	}
	return nil
}

func (s *authService) BindDevice(ctx context.Context, deviceID, accountID string) error {
	return s.repo.BindDeviceToAccount(ctx, deviceID, accountID)
}

func (s *authService) UnbindDevice(ctx context.Context, deviceID string) error {
	if err := s.repo.RevokeAPIKeysByDevice(ctx, deviceID); err != nil {
		return err
	}
	return s.repo.UnbindDevice(ctx, deviceID)
}

func (s *authService) AllowedDeviceIDs(ctx context.Context) ([]string, bool, error) {
	authCtx := domainAuth.MustFromContext(ctx)
	if authCtx == nil {
		return nil, false, pkgError.AuthError("authentication required")
	}
	if authCtx.IsGlobal() {
		return nil, true, nil
	}
	if authCtx.IsSession() && authCtx.DeviceID != nil {
		return []string{*authCtx.DeviceID}, false, nil
	}
	if authCtx.IsAccount() && authCtx.AccountID != nil {
		ids, err := s.repo.ListDeviceIDsByAccount(ctx, *authCtx.AccountID)
		return ids, false, err
	}
	return nil, false, pkgError.AuthError("forbidden")
}
