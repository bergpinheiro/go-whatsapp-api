package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"

	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
)

const lookupPrefixLength = 20

func GenerateAPIKey(keyType domainAuth.KeyType) (plainKey, lookupPrefix string, err error) {
	var prefix string
	switch keyType {
	case domainAuth.KeyTypeGlobal:
		prefix = "gowa_glb_"
	case domainAuth.KeyTypeAccount:
		prefix = "gowa_acc_"
	case domainAuth.KeyTypeSession:
		prefix = "gowa_ses_"
	default:
		return "", "", fmt.Errorf("unsupported key type: %s", keyType)
	}

	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", "", fmt.Errorf("generate api key secret: %w", err)
	}

	secret := base64.RawURLEncoding.EncodeToString(secretBytes)
	plainKey = prefix + secret
	if len(plainKey) < lookupPrefixLength {
		return "", "", fmt.Errorf("generated api key is too short")
	}

	return plainKey, plainKey[:lookupPrefixLength], nil
}

func KeyTypeFromPlainKey(plainKey string) (domainAuth.KeyType, error) {
	switch {
	case strings.HasPrefix(plainKey, "gowa_glb_"):
		return domainAuth.KeyTypeGlobal, nil
	case strings.HasPrefix(plainKey, "gowa_acc_"):
		return domainAuth.KeyTypeAccount, nil
	case strings.HasPrefix(plainKey, "gowa_ses_"):
		return domainAuth.KeyTypeSession, nil
	default:
		return "", fmt.Errorf("invalid api key format")
	}
}

func LookupPrefixFromPlainKey(plainKey string) (string, error) {
	plainKey = strings.TrimSpace(plainKey)
	if plainKey == "" {
		return "", fmt.Errorf("api key is required")
	}
	if len(plainKey) < lookupPrefixLength {
		return "", fmt.Errorf("invalid api key format")
	}
	if _, err := KeyTypeFromPlainKey(plainKey); err != nil {
		return "", err
	}
	return plainKey[:lookupPrefixLength], nil
}
