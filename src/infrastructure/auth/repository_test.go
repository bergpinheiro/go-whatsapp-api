package auth

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	domainAccount "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/account"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestRepositoryAPIKeyLifecycle(t *testing.T) {
	db := openTestDB(t)
	repo := NewRepository(db, "sqlite")
	require.NoError(t, repo.InitializeSchema())

	account := &domainAccount.Account{
		ID:         uuid.NewString(),
		Name:       "Acme",
		Slug:       "acme",
		MaxDevices: 2,
		Status:     domainAccount.StatusActive,
	}
	require.NoError(t, repo.CreateAccount(context.Background(), account))

	plainKey, prefix, err := GenerateAPIKey(domainAuth.KeyTypeAccount)
	require.NoError(t, err)
	hash, err := HashAPIKey(plainKey)
	require.NoError(t, err)

	key := &domainAuth.APIKey{
		ID:        uuid.NewString(),
		AccountID: &account.ID,
		KeyType:   domainAuth.KeyTypeAccount,
		KeyPrefix: prefix,
		Name:      "test",
		CreatedAt: time.Now().UTC(),
	}
	require.NoError(t, repo.CreateAPIKey(context.Background(), key, hash))

	stored, storedHash, err := repo.GetAPIKeyByPrefix(context.Background(), prefix)
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.True(t, CompareAPIKey(storedHash, plainKey))
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "platform.db")+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}
