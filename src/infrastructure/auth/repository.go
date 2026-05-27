package auth

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	domainAccount "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/account"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	"github.com/google/uuid"
)

type Repository struct {
	db      *sql.DB
	dialect string
}

func NewRepository(db *sql.DB, dialect string) domainAuth.IAuthRepository {
	if dialect == "" {
		dialect = "sqlite"
	}
	return &Repository{db: db, dialect: dialect}
}

func (r *Repository) q(query string) string {
	return bindQuery(r.dialect, query)
}

func (r *Repository) InitializeSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			slug TEXT NOT NULL UNIQUE,
			max_devices INTEGER NOT NULL DEFAULT 5,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id TEXT PRIMARY KEY,
			account_id TEXT,
			device_id TEXT,
			key_type TEXT NOT NULL,
			key_prefix TEXT NOT NULL UNIQUE,
			key_hash TEXT NOT NULL,
			name TEXT NOT NULL DEFAULT '',
			expires_at TIMESTAMP,
			revoked_at TIMESTAMP,
			last_used_at TIMESTAMP,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_account ON api_keys(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_device ON api_keys(device_id)`,
		`CREATE TABLE IF NOT EXISTS device_bindings (
			device_id TEXT PRIMARY KEY,
			account_id TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_device_bindings_account ON device_bindings(account_id)`,
		`CREATE TABLE IF NOT EXISTS device_settings (
			device_id TEXT PRIMARY KEY,
			settings_json TEXT NOT NULL DEFAULT '{}',
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return fmt.Errorf("initialize auth schema: %w", err)
		}
	}
	return nil
}

func (r *Repository) CreateAccount(ctx context.Context, account *domainAccount.Account) error {
	if account == nil || account.ID == "" {
		return fmt.Errorf("account is required")
	}
	now := time.Now().UTC()
	if account.CreatedAt.IsZero() {
		account.CreatedAt = now
	}
	if account.UpdatedAt.IsZero() {
		account.UpdatedAt = now
	}
	if account.Status == "" {
		account.Status = domainAccount.StatusActive
	}
	if account.MaxDevices <= 0 {
		account.MaxDevices = 5
	}

	_, err := r.db.ExecContext(ctx, r.q(`
		INSERT INTO accounts (id, name, slug, max_devices, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`), account.ID, account.Name, account.Slug, account.MaxDevices, account.Status, account.CreatedAt, account.UpdatedAt)
	return err
}

func (r *Repository) GetAccountByID(ctx context.Context, id string) (*domainAccount.Account, error) {
	row := r.db.QueryRowContext(ctx, r.q(`
		SELECT id, name, slug, max_devices, status, created_at, updated_at
		FROM accounts WHERE id = ?
	`), id)
	return scanAccount(row)
}

func (r *Repository) GetAccountBySlug(ctx context.Context, slug string) (*domainAccount.Account, error) {
	row := r.db.QueryRowContext(ctx, r.q(`
		SELECT id, name, slug, max_devices, status, created_at, updated_at
		FROM accounts WHERE slug = ?
	`), slug)
	return scanAccount(row)
}

func (r *Repository) ListAccounts(ctx context.Context) ([]domainAccount.Account, error) {
	rows, err := r.db.QueryContext(ctx, r.q(`
		SELECT id, name, slug, max_devices, status, created_at, updated_at
		FROM accounts ORDER BY created_at ASC
	`))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []domainAccount.Account
	for rows.Next() {
		account, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, *account)
	}
	return accounts, rows.Err()
}

func (r *Repository) UpdateAccount(ctx context.Context, account *domainAccount.Account) error {
	if account == nil || account.ID == "" {
		return fmt.Errorf("account is required")
	}
	account.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.q(`
		UPDATE accounts
		SET name = ?, slug = ?, max_devices = ?, status = ?, updated_at = ?
		WHERE id = ?
	`), account.Name, account.Slug, account.MaxDevices, account.Status, account.UpdatedAt, account.ID)
	return err
}

func (r *Repository) BindDeviceToAccount(ctx context.Context, deviceID, accountID string) error {
	if _, err := r.db.ExecContext(ctx, r.q(`DELETE FROM device_bindings WHERE device_id = ?`), deviceID); err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.q(`
		INSERT INTO device_bindings (device_id, account_id, created_at)
		VALUES (?, ?, ?)
	`), deviceID, accountID, now)
	return err
}

func (r *Repository) UnbindDevice(ctx context.Context, deviceID string) error {
	_, err := r.db.ExecContext(ctx, r.q(`DELETE FROM device_bindings WHERE device_id = ?`), deviceID)
	return err
}

func (r *Repository) GetDeviceAccountID(ctx context.Context, deviceID string) (string, error) {
	var accountID string
	err := r.db.QueryRowContext(ctx, r.q(`
		SELECT account_id FROM device_bindings WHERE device_id = ?
	`), deviceID).Scan(&accountID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return accountID, err
}

func (r *Repository) CountDevicesByAccount(ctx context.Context, accountID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, r.q(`
		SELECT COUNT(*) FROM device_bindings WHERE account_id = ?
	`), accountID).Scan(&count)
	return count, err
}

func (r *Repository) ListDeviceIDsByAccount(ctx context.Context, accountID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, r.q(`
		SELECT device_id FROM device_bindings WHERE account_id = ? ORDER BY created_at ASC
	`), accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *Repository) CreateAPIKey(ctx context.Context, key *domainAuth.APIKey, keyHash string) error {
	if key == nil || key.ID == "" || key.KeyPrefix == "" || keyHash == "" {
		return fmt.Errorf("api key payload is incomplete")
	}
	if key.CreatedAt.IsZero() {
		key.CreatedAt = time.Now().UTC()
	}

	_, err := r.db.ExecContext(ctx, r.q(`
		INSERT INTO api_keys (
			id, account_id, device_id, key_type, key_prefix, key_hash, name, expires_at, revoked_at, last_used_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), key.ID, nullableString(key.AccountID), nullableString(key.DeviceID), string(key.KeyType),
		key.KeyPrefix, keyHash, key.Name, nullableTime(key.ExpiresAt), nullableTime(key.RevokedAt),
		nullableTime(key.LastUsedAt), key.CreatedAt)
	return err
}

func (r *Repository) GetAPIKeyByPrefix(ctx context.Context, prefix string) (*domainAuth.APIKey, string, error) {
	row := r.db.QueryRowContext(ctx, r.q(`
		SELECT id, account_id, device_id, key_type, key_prefix, key_hash, name, expires_at, revoked_at, last_used_at, created_at
		FROM api_keys
		WHERE key_prefix = ? AND revoked_at IS NULL
	`), prefix)

	key, hash, err := scanAPIKey(row)
	if err == sql.ErrNoRows {
		return nil, "", nil
	}
	return key, hash, err
}

func (r *Repository) ListAPIKeysByAccount(ctx context.Context, accountID string) ([]domainAuth.APIKey, error) {
	rows, err := r.db.QueryContext(ctx, r.q(`
		SELECT id, account_id, device_id, key_type, key_prefix, key_hash, name, expires_at, revoked_at, last_used_at, created_at
		FROM api_keys
		WHERE account_id = ? AND revoked_at IS NULL
		ORDER BY created_at DESC
	`), accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAPIKeyRows(rows)
}

func (r *Repository) ListAPIKeysByDevice(ctx context.Context, deviceID string) ([]domainAuth.APIKey, error) {
	rows, err := r.db.QueryContext(ctx, r.q(`
		SELECT id, account_id, device_id, key_type, key_prefix, key_hash, name, expires_at, revoked_at, last_used_at, created_at
		FROM api_keys
		WHERE device_id = ? AND revoked_at IS NULL
		ORDER BY created_at DESC
	`), deviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAPIKeyRows(rows)
}

func (r *Repository) RevokeAPIKey(ctx context.Context, keyID string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.q(`
		UPDATE api_keys SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL
	`), now, keyID)
	return err
}

func (r *Repository) RevokeAPIKeysByDevice(ctx context.Context, deviceID string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.q(`
		UPDATE api_keys SET revoked_at = ? WHERE device_id = ? AND revoked_at IS NULL
	`), now, deviceID)
	return err
}

func (r *Repository) TouchAPIKeyLastUsed(ctx context.Context, keyID string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.q(`
		UPDATE api_keys SET last_used_at = ? WHERE id = ?
	`), now, keyID)
	return err
}

func (r *Repository) UpsertGlobalKeyFromEnv(ctx context.Context, prefix, keyHash, name string) error {
	existing, existingHash, err := r.GetAPIKeyByPrefix(ctx, prefix)
	if err != nil {
		return err
	}
	if existing != nil {
		if existingHash == keyHash {
			return nil
		}
		_, err := r.db.ExecContext(ctx, r.q(`
			UPDATE api_keys
			SET key_hash = ?, revoked_at = NULL, name = ?, key_type = ?
			WHERE id = ?
		`), keyHash, name, domainAuth.KeyTypeGlobal, existing.ID)
		return err
	}

	var existingID string
	err = r.db.QueryRowContext(ctx, r.q(`
		SELECT id FROM api_keys WHERE key_prefix = ?
	`), prefix).Scan(&existingID)
	if err == nil {
		_, err = r.db.ExecContext(ctx, r.q(`
			UPDATE api_keys
			SET key_hash = ?, revoked_at = NULL, name = ?, key_type = ?
			WHERE id = ?
		`), keyHash, name, domainAuth.KeyTypeGlobal, existingID)
		return err
	}
	if err != sql.ErrNoRows {
		return err
	}

	key := &domainAuth.APIKey{
		ID:        uuid.NewString(),
		KeyType:   domainAuth.KeyTypeGlobal,
		KeyPrefix: prefix,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	return r.CreateAPIKey(ctx, key, keyHash)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAccount(row rowScanner) (*domainAccount.Account, error) {
	var account domainAccount.Account
	if err := row.Scan(
		&account.ID,
		&account.Name,
		&account.Slug,
		&account.MaxDevices,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &account, nil
}

func scanAPIKey(row rowScanner) (*domainAuth.APIKey, string, error) {
	var key domainAuth.APIKey
	var accountID, deviceID sql.NullString
	var expiresAt, revokedAt, lastUsedAt sql.NullTime
	var keyHash string
	var keyType string

	err := row.Scan(
		&key.ID,
		&accountID,
		&deviceID,
		&keyType,
		&key.KeyPrefix,
		&keyHash,
		&key.Name,
		&expiresAt,
		&revokedAt,
		&lastUsedAt,
		&key.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}
	key.KeyType = domainAuth.KeyType(keyType)

	if accountID.Valid {
		value := accountID.String
		key.AccountID = &value
	}
	if deviceID.Valid {
		value := deviceID.String
		key.DeviceID = &value
	}
	if expiresAt.Valid {
		value := expiresAt.Time
		key.ExpiresAt = &value
	}
	if revokedAt.Valid {
		value := revokedAt.Time
		key.RevokedAt = &value
	}
	if lastUsedAt.Valid {
		value := lastUsedAt.Time
		key.LastUsedAt = &value
	}

	return &key, keyHash, nil
}

func scanAPIKeyRows(rows *sql.Rows) ([]domainAuth.APIKey, error) {
	var keys []domainAuth.APIKey
	for rows.Next() {
		key, _, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		keys = append(keys, *key)
	}
	return keys, rows.Err()
}

func nullableString(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	return *value
}

func nullableTime(value *time.Time) any {
	if value == nil || value.IsZero() {
		return nil
	}
	return *value
}
