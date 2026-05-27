package device

// DeviceWebhookConfig defines a single outbound webhook target with its own event filter.
type DeviceWebhookConfig struct {
	URL                string   `json:"url"`
	Secret             string   `json:"secret,omitempty"`
	Events             []string `json:"events,omitempty"`
	InsecureSkipVerify bool     `json:"insecure_skip_verify,omitempty"`
}

// DeviceChatwootConfig holds per-device Chatwoot integration settings.
type DeviceChatwootConfig struct {
	Enabled                 bool   `json:"enabled"`
	URL                     string `json:"url,omitempty"`
	APIToken                string `json:"api_token,omitempty"`
	AccountID               int    `json:"account_id,omitempty"`
	InboxID                 int    `json:"inbox_id,omitempty"`
	ImportMessages          bool   `json:"import_messages,omitempty"`
	DaysLimitImportMessages int    `json:"days_limit_import_messages,omitempty"`
}

// DeviceSettings holds effective configuration for a WhatsApp device session.
type DeviceSettings struct {
	DeviceID string `json:"device_id"`

	AutoMarkReadOnReceive bool `json:"auto_mark_read_on_receive"`
	MarkChatReadOnReply   bool `json:"mark_chat_read_on_reply"`

	ComposingBeforeSend  bool `json:"composing_before_send"`
	ComposingDurationSec int  `json:"composing_duration_sec"`

	PresenceMode             string `json:"presence_mode"`
	PresenceOnConnect        string `json:"presence_on_connect"`
	PresenceActivityEnabled  bool   `json:"presence_activity_enabled"`
	PresenceIdleSeconds      int    `json:"presence_idle_seconds"`
	PresencePulseEnabled     bool   `json:"presence_pulse_enabled"`
	PresencePulseIntervalSec int    `json:"presence_pulse_interval_sec"`
	PresencePulseDurationSec int    `json:"presence_pulse_duration_sec"`

	Webhooks []DeviceWebhookConfig `json:"webhooks"`

	AutoReply         string `json:"auto_reply,omitempty"`
	AutoRejectCall    bool   `json:"auto_reject_call"`
	AutoDownloadMedia bool   `json:"auto_download_media"`
	AccountValidation bool   `json:"account_validation"`

	Chatwoot DeviceChatwootConfig `json:"chatwoot"`

	// HistoryRetentionDays overrides global CHAT_STORAGE_RETENTION_DAYS when per-device retention is enabled. 0 = inherit global.
	HistoryRetentionDays int `json:"history_retention_days"`
}

// PatchDeviceSettingsRequest supports partial updates; nil fields are ignored.
type PatchDeviceSettingsRequest struct {
	AutoMarkReadOnReceive *bool `json:"auto_mark_read_on_receive,omitempty"`
	MarkChatReadOnReply   *bool `json:"mark_chat_read_on_reply,omitempty"`

	ComposingBeforeSend  *bool `json:"composing_before_send,omitempty"`
	ComposingDurationSec *int  `json:"composing_duration_sec,omitempty"`

	PresenceMode             *string `json:"presence_mode,omitempty"`
	PresenceOnConnect        *string `json:"presence_on_connect,omitempty"`
	PresenceActivityEnabled  *bool   `json:"presence_activity_enabled,omitempty"`
	PresenceIdleSeconds      *int    `json:"presence_idle_seconds,omitempty"`
	PresencePulseEnabled     *bool   `json:"presence_pulse_enabled,omitempty"`
	PresencePulseIntervalSec *int    `json:"presence_pulse_interval_sec,omitempty"`
	PresencePulseDurationSec *int    `json:"presence_pulse_duration_sec,omitempty"`

	Webhooks *[]DeviceWebhookConfig `json:"webhooks,omitempty"`

	AutoReply         *string `json:"auto_reply,omitempty"`
	AutoRejectCall    *bool   `json:"auto_reject_call,omitempty"`
	AutoDownloadMedia *bool   `json:"auto_download_media,omitempty"`
	AccountValidation *bool   `json:"account_validation,omitempty"`

	Chatwoot *DeviceChatwootConfig `json:"chatwoot,omitempty"`

	HistoryRetentionDays *int `json:"history_retention_days,omitempty"`
}
