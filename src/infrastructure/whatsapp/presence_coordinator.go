package whatsapp

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
	"github.com/sirupsen/logrus"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// DeviceSettingsProvider resolves effective settings for a device at runtime.
type DeviceSettingsProvider interface {
	ResolveSettings(ctx context.Context, deviceID string) *domainDevice.DeviceSettings
}

var globalDeviceSettingsProvider DeviceSettingsProvider

func SetDeviceSettingsProvider(provider DeviceSettingsProvider) {
	globalDeviceSettingsProvider = provider
}

func resolveRuntimeDeviceSettings(ctx context.Context, deviceID string) *domainDevice.DeviceSettings {
	deviceID = settingsDeviceID(ctx, deviceID)
	if globalDeviceSettingsProvider != nil {
		if settings := globalDeviceSettingsProvider.ResolveSettings(ctx, deviceID); settings != nil {
			return settings
		}
	}
	defaults := domainDevice.DeviceSettings{
		PresenceMode:            "activity",
		PresenceOnConnect:       "none",
		PresenceActivityEnabled: true,
		PresenceIdleSeconds:     30,
	}
	return &defaults
}

type presenceDeviceState struct {
	idleTimer *time.Timer
}

type PresenceCoordinator struct {
	mu      sync.Mutex
	devices map[string]*presenceDeviceState
}

var globalPresenceCoordinator = NewPresenceCoordinator()

func GetPresenceCoordinator() *PresenceCoordinator {
	return globalPresenceCoordinator
}

func NewPresenceCoordinator() *PresenceCoordinator {
	return &PresenceCoordinator{
		devices: make(map[string]*presenceDeviceState),
	}
}

func (c *PresenceCoordinator) TouchActivity(ctx context.Context, deviceID string, client *whatsmeow.Client) {
	if c == nil || deviceID == "" || !presenceClientReady(client) {
		return
	}

	settings := resolveRuntimeDeviceSettings(ctx, deviceID)
	if !presenceActivityEnabled(settings) {
		return
	}

	if err := client.SendPresence(ctx, types.PresenceAvailable); err != nil {
		logrus.WithError(err).WithField("device_id", deviceID).Warn("[PRESENCE] failed to mark available on activity")
		return
	}

	idle := time.Duration(settings.PresenceIdleSeconds) * time.Second
	if idle <= 0 {
		idle = 30 * time.Second
	}
	c.resetIdleTimer(deviceID, client, idle)
}

func (c *PresenceCoordinator) HandleConnect(ctx context.Context, deviceID string, client *whatsmeow.Client) {
	if c == nil || deviceID == "" || !presenceClientReady(client) {
		return
	}

	settings := resolveRuntimeDeviceSettings(ctx, deviceID)
	switch settings.PresenceMode {
	case "none":
		return
	case "pulse":
		return
	case "connect":
		sendPresenceOnConnect(ctx, client, settings.PresenceOnConnect)
	case "activity":
		if settings.PresenceActivityEnabled {
			sendPresenceOnConnect(ctx, client, "unavailable")
		}
	default:
		if presenceActivityEnabled(settings) {
			sendPresenceOnConnect(ctx, client, "unavailable")
		}
	}
}

func (c *PresenceCoordinator) resetIdleTimer(deviceID string, client *whatsmeow.Client, idle time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, ok := c.devices[deviceID]
	if !ok {
		state = &presenceDeviceState{}
		c.devices[deviceID] = state
	}
	if state.idleTimer != nil {
		state.idleTimer.Stop()
	}

	deviceIDCopy := deviceID
	state.idleTimer = time.AfterFunc(idle, func() {
		if !presenceClientReady(client) {
			return
		}
		if err := client.SendPresence(context.Background(), types.PresenceUnavailable); err != nil {
			logrus.WithError(err).WithField("device_id", deviceIDCopy).Warn("[PRESENCE] failed to mark unavailable after idle")
		}
	})
}

func sendPresenceOnConnect(ctx context.Context, client *whatsmeow.Client, configured string) {
	switch configured {
	case "available":
		_ = client.SendPresence(ctx, types.PresenceAvailable)
	case "unavailable":
		_ = client.SendPresence(ctx, types.PresenceUnavailable)
	case "none", "":
		return
	}
}

func presenceActivityEnabled(settings *domainDevice.DeviceSettings) bool {
	if settings == nil {
		return true
	}
	if settings.PresenceMode == "activity" || settings.PresenceMode == "" {
		return settings.PresenceActivityEnabled
	}
	return false
}

func presenceClientReady(client *whatsmeow.Client) bool {
	return client != nil && client.IsConnected() && client.IsLoggedIn()
}

func deviceIDFromInstance(instance *DeviceInstance) string {
	if instance == nil {
		return ""
	}
	if jid := instance.JID(); jid != "" {
		return jid
	}
	return instance.ID()
}

func TouchPresenceActivity(ctx context.Context, instance *DeviceInstance) {
	if instance == nil {
		return
	}
	GetPresenceCoordinator().TouchActivity(ctx, deviceIDFromInstance(instance), instance.GetClient())
}

func TouchPresenceActivityForClient(ctx context.Context, deviceID string, client *whatsmeow.Client) {
	GetPresenceCoordinator().TouchActivity(ctx, deviceID, client)
}

func deviceIDFromContext(ctx context.Context) string {
	if inst, ok := DeviceFromContext(ctx); ok && inst != nil {
		return deviceIDFromInstance(inst)
	}
	return ""
}

func instanceIDFromContext(ctx context.Context) string {
	if inst, ok := DeviceFromContext(ctx); ok && inst != nil {
		return inst.ID()
	}
	return ""
}

// settingsDeviceID resolves the registry device ID used for device_settings lookups.
// Settings are stored under the instance alias (e.g. "berg"), not the WhatsApp JID.
func settingsDeviceID(ctx context.Context, fallback string) string {
	if inst, ok := DeviceFromContext(ctx); ok && inst != nil {
		if id := strings.TrimSpace(inst.ID()); id != "" && !strings.Contains(id, "@") {
			return id
		}

		jid := strings.TrimSpace(inst.JID())
		if jid == "" && strings.Contains(inst.ID(), "@") {
			jid = strings.TrimSpace(inst.ID())
		}
		if alias := registryAliasForJID(jid); alias != "" {
			return alias
		}
		if id := strings.TrimSpace(inst.ID()); id != "" {
			return id
		}
	}

	fallback = strings.TrimSpace(fallback)
	if fallback == "" {
		return ""
	}

	if alias := registryAliasForJID(fallback); alias != "" {
		return alias
	}
	if dm := GetDeviceManager(); dm != nil {
		if inst, ok := dm.GetDevice(fallback); ok && inst != nil {
			return inst.ID()
		}
	}

	return fallback
}

func registryAliasForJID(jid string) string {
	jid = strings.TrimSpace(jid)
	if jid == "" || !strings.Contains(jid, "@") {
		return ""
	}
	if dm := GetDeviceManager(); dm != nil {
		if inst := dm.FindByJID(jid); inst != nil {
			if id := strings.TrimSpace(inst.ID()); id != "" && !strings.Contains(id, "@") {
				return id
			}
		}
	}
	return ""
}

func hasWebhookTargets(ctx context.Context) bool {
	settings := resolveRuntimeDeviceSettings(ctx, deviceIDFromContext(ctx))
	if len(resolveDeviceWebhookTargets(settings)) > 0 {
		return true
	}
	if settings != nil && settings.Chatwoot.Enabled {
		return true
	}
	return config.ChatwootEnabled
}
