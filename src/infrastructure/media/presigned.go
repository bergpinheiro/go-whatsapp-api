package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
)

type signedMediaClaims struct {
	Path string `json:"p"`
	Exp  int64  `json:"e"`
}

func signingKey() []byte {
	if secret := strings.TrimSpace(config.WhatsappWebhookSecret); secret != "" {
		return []byte(secret)
	}
	return []byte(strings.TrimSpace(config.AppGlobalAPIKey))
}

// SignDownloadURL creates a time-limited download URL for a local media path.
func SignDownloadURL(localPath string) (downloadURL string, expiresAt time.Time, err error) {
	localPath = strings.TrimSpace(localPath)
	if localPath == "" {
		return "", time.Time{}, fmt.Errorf("media path is required")
	}
	if !IsPathUnderMediaRoot(localPath) {
		return "", time.Time{}, fmt.Errorf("media path is outside media root")
	}

	ttl := config.MediaPresignedTTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	expiresAt = time.Now().UTC().Add(ttl)

	token, err := signToken(signedMediaClaims{
		Path: localPath,
		Exp:  expiresAt.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	return buildPublicDownloadURL(token), expiresAt, nil
}

func signToken(claims signedMediaClaims) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, signingKey())
	_, _ = mac.Write([]byte(encodedPayload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encodedPayload + "." + signature, nil
}

// VerifyDownloadToken validates a presigned media token and returns the local file path.
func VerifyDownloadToken(token string) (string, error) {
	token = strings.TrimSpace(token)
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid token format")
	}

	expectedMac := hmac.New(sha256.New, signingKey())
	_, _ = expectedMac.Write([]byte(parts[0]))
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid token signature")
	}
	if !hmac.Equal(sig, expectedMac.Sum(nil)) {
		return "", fmt.Errorf("invalid token signature")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid token payload")
	}

	var claims signedMediaClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("invalid token claims")
	}
	if claims.Exp <= time.Now().UTC().Unix() {
		return "", fmt.Errorf("token expired")
	}
	if claims.Path == "" {
		return "", fmt.Errorf("token missing media path")
	}

	return ResolveSafeMediaPath(claims.Path)
}

func buildPublicDownloadURL(token string) string {
	base := strings.TrimRight(strings.TrimSpace(config.MediaPublicBaseURL), "/")
	if base == "" {
		host := strings.TrimSpace(config.AppHost)
		if host == "" || host == "0.0.0.0" {
			host = "localhost"
		}
		base = fmt.Sprintf("http://%s:%s", host, config.AppPort)
	}

	prefix := strings.TrimRight(config.AppBasePath, "/")
	return fmt.Sprintf("%s%s/media/s/%s", base, prefix, token)
}

// BuildWebhookMediaPayload builds webhook media metadata with a presigned download URL.
func BuildWebhookMediaPayload(extracted ExtractedMediaView) map[string]any {
	payload := map[string]any{
		"path":      extracted.MediaPath,
		"mime_type": extracted.MimeType,
	}
	if extracted.Caption != "" {
		payload["caption"] = extracted.Caption
	}
	if downloadURL, expiresAt, err := SignDownloadURL(extracted.MediaPath); err == nil {
		payload["download_url"] = downloadURL
		payload["expires_at"] = expiresAt.Format(time.RFC3339)
	}
	return payload
}

type ExtractedMediaView struct {
	MediaPath string
	MimeType  string
	Caption   string
}
