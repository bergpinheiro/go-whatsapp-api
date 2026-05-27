package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
)

func BootstrapGlobalKey(ctx context.Context, repo domainAuth.IAuthRepository) error {
	plainKey := strings.TrimSpace(config.AppGlobalAPIKey)
	if plainKey == "" {
		if config.AppRequireAuth {
			return fmt.Errorf("APP_GLOBAL_API_KEY is required when APP_REQUIRE_AUTH=true")
		}
		return nil
	}

	prefix, err := LookupPrefixFromPlainKey(plainKey)
	if err != nil {
		return fmt.Errorf("invalid APP_GLOBAL_API_KEY: %w", err)
	}
	hash, err := HashAPIKey(plainKey)
	if err != nil {
		return fmt.Errorf("hash APP_GLOBAL_API_KEY: %w", err)
	}

	return repo.UpsertGlobalKeyFromEnv(ctx, prefix, hash, "env-bootstrap")
}
