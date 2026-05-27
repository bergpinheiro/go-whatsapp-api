package cmd

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/sqlite"
)

func initChatStorageDB() (*sql.DB, string, error) {
	uri := strings.Trim(config.ChatStorageURI, `"'`)
	var (
		db      *sql.DB
		dialect string
		err     error
	)

	switch {
	case strings.HasPrefix(uri, "postgres:"):
		db, err = sql.Open("postgres", uri)
		dialect = "postgres"
	default:
		if !strings.HasPrefix(uri, "file:") {
			uri = sqlite.FormatChatStorageURI(uri, config.ChatStorageEnableWAL, config.ChatStorageEnableForeignKeys)
		} else {
			uri = sqlite.FormatChatStorageURI(uri, config.ChatStorageEnableWAL, config.ChatStorageEnableForeignKeys)
		}
		db, err = sql.Open(sqlite.DriverName, uri)
		dialect = "sqlite"
	}
	if err != nil {
		return nil, "", err
	}

	if dialect == "postgres" {
		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
	} else {
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, "", fmt.Errorf("failed to ping chat storage database: %w", err)
	}

	return db, dialect, nil
}
