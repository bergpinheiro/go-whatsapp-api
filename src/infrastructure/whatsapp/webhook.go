package whatsapp

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/sirupsen/logrus"
)

type webhookDeliveryConfig struct {
	Secret             string
	InsecureSkipVerify bool
}

func submitWebhook(ctx context.Context, payload map[string]any, url string) error {
	return submitWebhookWithConfig(ctx, payload, url, webhookDeliveryConfig{
		Secret:             config.WhatsappWebhookSecret,
		InsecureSkipVerify: config.WhatsappWebhookInsecureSkipVerify,
	})
}

func submitWebhookWithConfig(ctx context.Context, payload map[string]any, url string, cfg webhookDeliveryConfig) error {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.InsecureSkipVerify,
		},
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
	}

	postBody, err := json.Marshal(payload)
	if err != nil {
		return pkgError.WebhookError(fmt.Sprintf("Failed to marshal body: %v", err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return pkgError.WebhookError(fmt.Sprintf("error when create http object %v", err))
	}

	secret := cfg.Secret
	if secret == "" {
		secret = config.WhatsappWebhookSecret
	}
	signature, err := utils.GetMessageDigestOrSignature(postBody, []byte(secret))
	if err != nil {
		return pkgError.WebhookError(fmt.Sprintf("error when create signature %v", err))
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Signature-256", fmt.Sprintf("sha256=%s", signature))

	var attempt int
	maxAttempts := 5
	sleepDuration := 1 * time.Second

	for attempt = 0; attempt < maxAttempts; attempt++ {
		req.Body = io.NopCloser(bytes.NewBuffer(postBody))
		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				logrus.Infof("Successfully submitted webhook on attempt %d", attempt+1)
				return nil
			}
			err = fmt.Errorf("webhook returned status %d", resp.StatusCode)
		}
		logrus.Warnf("Attempt %d to submit webhook failed: %v", attempt+1, err)
		if attempt < maxAttempts-1 {
			time.Sleep(sleepDuration)
			sleepDuration *= 2
		}
	}

	return pkgError.WebhookError(fmt.Sprintf("error when submit webhook after %d attempts: %v", attempt, err))
}

func resolveDeviceWebhookTargets(settings *domainDevice.DeviceSettings) []domainDevice.DeviceWebhookConfig {
	if settings != nil && len(settings.Webhooks) > 0 {
		return settings.Webhooks
	}

	targets := make([]domainDevice.DeviceWebhookConfig, 0, len(config.WhatsappWebhook))
	for _, url := range config.WhatsappWebhook {
		if url == "" {
			continue
		}
		targets = append(targets, domainDevice.DeviceWebhookConfig{
			URL:                url,
			Secret:             config.WhatsappWebhookSecret,
			Events:             append([]string(nil), config.WhatsappWebhookEvents...),
			InsecureSkipVerify: config.WhatsappWebhookInsecureSkipVerify,
		})
	}
	return targets
}

func isEventAllowedForWebhook(eventName string, allowedEvents []string) bool {
	if len(allowedEvents) == 0 {
		return true
	}
	for _, allowed := range allowedEvents {
		if strings.EqualFold(strings.TrimSpace(allowed), eventName) {
			return true
		}
	}
	return false
}

func deviceIDFromWebhookPayload(payload map[string]any) string {
	if deviceID, ok := payload["device_id"].(string); ok {
		return deviceID
	}
	return ""
}
