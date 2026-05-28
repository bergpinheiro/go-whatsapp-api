const WEBHOOK_EVENT_OPTIONS = [
    'message', 'message.ack', 'message.reaction', 'message.revoked', 'message.edited', 'message.deleted',
    'group.participants', 'group.joined', 'call.offer', 'read_receipt'
];

export default {
    name: 'DeviceSettings',
    props: {
        deviceId: { type: String, default: '' },
    },
    data() {
        return {
            loading: false,
            saving: false,
            settings: null,
            webhookEventsOptions: WEBHOOK_EVENT_OPTIONS,
            openSections: {
                read: true,
                presence: false,
                webhooks: false,
                chatwoot: false,
                retention: false,
                other: false,
            },
        };
    },
    watch: {
        deviceId: {
            immediate: true,
            handler(id) {
                if (id) this.fetchSettings();
                else this.settings = null;
            },
        },
    },
    methods: {
        toggleSection(key) {
            this.openSections[key] = !this.openSections[key];
        },
        defaultSettings() {
            return {
                device_id: this.deviceId,
                auto_mark_read_on_receive: false,
                mark_chat_read_on_reply: true,
                composing_before_send: true,
                composing_duration_sec: 3,
                presence_mode: 'activity',
                presence_on_connect: 'none',
                presence_activity_enabled: true,
                presence_idle_seconds: 30,
                presence_pulse_enabled: false,
                presence_pulse_interval_sec: 86400,
                presence_pulse_duration_sec: 300,
                webhooks: [],
                auto_reply: '',
                auto_reject_call: false,
                media_auto_download: true,
                account_validation: true,
                history_retention_days: 0,
                chatwoot: {
                    enabled: false,
                    url: '',
                    api_token: '',
                    account_id: 0,
                    inbox_id: 0,
                    import_messages: false,
                    days_limit_import_messages: 3,
                },
            };
        },
        async fetchSettings() {
            if (!this.deviceId) return;
            this.loading = true;
            try {
                const res = await window.http.get(`/me/devices/${encodeURIComponent(this.deviceId)}/settings`);
                this.settings = res.data?.results || this.defaultSettings();
                if (!this.settings.chatwoot) {
                    this.settings.chatwoot = this.defaultSettings().chatwoot;
                }
                if (!Array.isArray(this.settings.webhooks)) {
                    this.settings.webhooks = [];
                }
            } catch (err) {
                this.settings = null;
                const msg = err.response?.data?.message || err.message || 'Failed to load settings';
                showErrorInfo(msg);
            } finally {
                this.loading = false;
            }
        },
        addWebhook() {
            this.settings.webhooks.push({ url: '', secret: '', events: [], insecure_skip_verify: false });
        },
        removeWebhook(index) {
            this.settings.webhooks.splice(index, 1);
        },
        toggleWebhookEvent(webhook, eventName) {
            if (!Array.isArray(webhook.events)) webhook.events = [];
            const idx = webhook.events.indexOf(eventName);
            if (idx >= 0) webhook.events.splice(idx, 1);
            else webhook.events.push(eventName);
        },
        isWebhookEventSelected(webhook, eventName) {
            return Array.isArray(webhook.events) && webhook.events.includes(eventName);
        },
        buildPatchPayload() {
            const s = this.settings;
            return {
                auto_mark_read_on_receive: s.auto_mark_read_on_receive,
                mark_chat_read_on_reply: s.mark_chat_read_on_reply,
                composing_before_send: s.composing_before_send,
                composing_duration_sec: Number(s.composing_duration_sec) || 0,
                presence_mode: s.presence_mode,
                presence_on_connect: s.presence_on_connect,
                presence_activity_enabled: s.presence_activity_enabled,
                presence_idle_seconds: Number(s.presence_idle_seconds) || 0,
                presence_pulse_enabled: s.presence_pulse_enabled,
                presence_pulse_interval_sec: Number(s.presence_pulse_interval_sec) || 0,
                presence_pulse_duration_sec: Number(s.presence_pulse_duration_sec) || 0,
                webhooks: s.webhooks.map(w => ({
                    url: w.url,
                    secret: w.secret || '',
                    events: w.events || [],
                    insecure_skip_verify: !!w.insecure_skip_verify,
                })),
                auto_reply: s.auto_reply || '',
                auto_reject_call: s.auto_reject_call,
                media_auto_download: s.media_auto_download,
                account_validation: s.account_validation,
                history_retention_days: Number(s.history_retention_days) || 0,
                chatwoot: {
                    enabled: s.chatwoot.enabled,
                    url: s.chatwoot.url || '',
                    api_token: s.chatwoot.api_token || '',
                    account_id: Number(s.chatwoot.account_id) || 0,
                    inbox_id: Number(s.chatwoot.inbox_id) || 0,
                    import_messages: !!s.chatwoot.import_messages,
                    days_limit_import_messages: Number(s.chatwoot.days_limit_import_messages) || 3,
                },
            };
        },
        async saveSettings() {
            if (!this.deviceId || !this.settings) return;
            this.saving = true;
            try {
                const res = await window.http.patch(
                    `/me/devices/${encodeURIComponent(this.deviceId)}/settings`,
                    this.buildPatchPayload()
                );
                this.settings = res.data?.results || this.settings;
                showSuccessInfo('Device settings saved');
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to save settings';
                showErrorInfo(msg);
            } finally {
                this.saving = false;
            }
        },
    },
    template: `
    <div class="gowa-settings" v-if="deviceId">
        <div class="gowa-panel">
            <div class="gowa-panel-toolbar">
                <div>
                    <h2 class="gowa-panel-title">Device settings</h2>
                    <p class="gowa-panel-desc">Configuration for <code>{{ deviceId }}</code></p>
                </div>
                <div class="gowa-form-actions" v-if="settings">
                    <button type="button" class="gowa-btn" @click="fetchSettings">Reload</button>
                    <button type="button" class="gowa-btn gowa-btn-primary" :disabled="saving" @click="saveSettings">
                        {{ saving ? 'Saving…' : 'Save settings' }}
                    </button>
                </div>
            </div>

            <div v-if="loading" class="gowa-loading">Loading settings…</div>

            <div v-else-if="settings" class="gowa-settings-sections">
                <section class="gowa-settings-section">
                    <button type="button" class="gowa-settings-section-head" @click="toggleSection('read')">
                        <span>Read &amp; composing</span>
                        <span class="gowa-chevron" :class="{ open: openSections.read }">›</span>
                    </button>
                    <div v-show="openSections.read" class="gowa-settings-section-body">
                        <div class="gowa-check-grid">
                            <label class="gowa-check"><input type="checkbox" v-model="settings.auto_mark_read_on_receive"> Auto mark read on receive</label>
                            <label class="gowa-check"><input type="checkbox" v-model="settings.mark_chat_read_on_reply"> Mark chat read before reply</label>
                            <label class="gowa-check"><input type="checkbox" v-model="settings.composing_before_send"> Composing before send</label>
                        </div>
                        <label class="gowa-field-label">Composing duration (seconds)</label>
                        <input type="number" min="0" class="gowa-input gowa-input-sm" v-model.number="settings.composing_duration_sec">
                    </div>
                </section>

                <section class="gowa-settings-section">
                    <button type="button" class="gowa-settings-section-head" @click="toggleSection('presence')">
                        <span>Presence</span>
                        <span class="gowa-chevron" :class="{ open: openSections.presence }">›</span>
                    </button>
                    <div v-show="openSections.presence" class="gowa-settings-section-body">
                        <div class="gowa-form-row">
                            <div class="gowa-form-field">
                                <label class="gowa-field-label">Presence mode</label>
                                <select class="gowa-input" v-model="settings.presence_mode">
                                    <option value="none">none</option>
                                    <option value="connect">connect</option>
                                    <option value="activity">activity</option>
                                    <option value="pulse">pulse</option>
                                </select>
                            </div>
                            <div class="gowa-form-field">
                                <label class="gowa-field-label">On connect</label>
                                <select class="gowa-input" v-model="settings.presence_on_connect">
                                    <option value="none">none</option>
                                    <option value="available">available</option>
                                    <option value="unavailable">unavailable</option>
                                </select>
                            </div>
                        </div>
                        <div class="gowa-form-row">
                            <label class="gowa-check"><input type="checkbox" v-model="settings.presence_activity_enabled"> Activity enabled</label>
                            <div class="gowa-form-field">
                                <label class="gowa-field-label">Idle seconds</label>
                                <input type="number" min="0" class="gowa-input gowa-input-sm" v-model.number="settings.presence_idle_seconds">
                            </div>
                            <label class="gowa-check"><input type="checkbox" v-model="settings.presence_pulse_enabled"> Pulse enabled</label>
                        </div>
                        <div class="gowa-form-row" v-if="settings.presence_pulse_enabled">
                            <div class="gowa-form-field">
                                <label class="gowa-field-label">Pulse interval (sec)</label>
                                <input type="number" min="0" class="gowa-input gowa-input-sm" v-model.number="settings.presence_pulse_interval_sec">
                            </div>
                            <div class="gowa-form-field">
                                <label class="gowa-field-label">Pulse duration (sec)</label>
                                <input type="number" min="0" class="gowa-input gowa-input-sm" v-model.number="settings.presence_pulse_duration_sec">
                            </div>
                        </div>
                    </div>
                </section>

                <section class="gowa-settings-section">
                    <button type="button" class="gowa-settings-section-head" @click="toggleSection('webhooks')">
                        <span>Webhooks</span>
                        <span class="gowa-chevron" :class="{ open: openSections.webhooks }">›</span>
                    </button>
                    <div v-show="openSections.webhooks" class="gowa-settings-section-body">
                        <button type="button" class="gowa-btn gowa-btn-sm" @click="addWebhook">+ Add webhook</button>
                        <div v-for="(webhook, index) in settings.webhooks" :key="index" class="gowa-webhook-card">
                            <label class="gowa-field-label">URL</label>
                            <input type="url" class="gowa-input" v-model="webhook.url" placeholder="https://example.com/webhook">
                            <label class="gowa-field-label">Secret (optional)</label>
                            <input type="text" class="gowa-input" v-model="webhook.secret" placeholder="HMAC secret">
                            <label class="gowa-field-label">Events <span class="gowa-optional">empty = all</span></label>
                            <div class="gowa-tag-grid">
                                <button type="button" v-for="evt in webhookEventsOptions" :key="evt"
                                    class="gowa-tag" :class="{ active: isWebhookEventSelected(webhook, evt) }"
                                    @click="toggleWebhookEvent(webhook, evt)">{{ evt }}</button>
                            </div>
                            <label class="gowa-check"><input type="checkbox" v-model="webhook.insecure_skip_verify"> Insecure skip verify</label>
                            <button type="button" class="gowa-btn gowa-btn-sm gowa-btn-danger" @click="removeWebhook(index)">Remove</button>
                        </div>
                        <p v-if="!settings.webhooks.length" class="gowa-text-muted">No webhooks configured. Instance env fallback applies.</p>
                    </div>
                </section>

                <section class="gowa-settings-section">
                    <button type="button" class="gowa-settings-section-head" @click="toggleSection('chatwoot')">
                        <span>Chatwoot</span>
                        <span class="gowa-chevron" :class="{ open: openSections.chatwoot }">›</span>
                    </button>
                    <div v-show="openSections.chatwoot" class="gowa-settings-section-body">
                        <label class="gowa-check"><input type="checkbox" v-model="settings.chatwoot.enabled"> Enabled</label>
                        <div class="gowa-form-row">
                            <div class="gowa-form-field"><label class="gowa-field-label">URL</label><input type="url" class="gowa-input" v-model="settings.chatwoot.url"></div>
                            <div class="gowa-form-field"><label class="gowa-field-label">API token</label><input type="password" class="gowa-input" v-model="settings.chatwoot.api_token"></div>
                        </div>
                        <div class="gowa-form-row">
                            <div class="gowa-form-field"><label class="gowa-field-label">Account ID</label><input type="number" class="gowa-input" v-model.number="settings.chatwoot.account_id"></div>
                            <div class="gowa-form-field"><label class="gowa-field-label">Inbox ID</label><input type="number" class="gowa-input" v-model.number="settings.chatwoot.inbox_id"></div>
                            <div class="gowa-form-field"><label class="gowa-field-label">Import days limit</label><input type="number" class="gowa-input" v-model.number="settings.chatwoot.days_limit_import_messages"></div>
                        </div>
                        <label class="gowa-check"><input type="checkbox" v-model="settings.chatwoot.import_messages"> Import messages</label>
                    </div>
                </section>

                <section class="gowa-settings-section">
                    <button type="button" class="gowa-settings-section-head" @click="toggleSection('retention')">
                        <span>History retention</span>
                        <span class="gowa-chevron" :class="{ open: openSections.retention }">›</span>
                    </button>
                    <div v-show="openSections.retention" class="gowa-settings-section-body">
                        <label class="gowa-field-label">Retention days (0 = global default)</label>
                        <input type="number" min="0" class="gowa-input gowa-input-sm" v-model.number="settings.history_retention_days">
                        <p class="gowa-text-muted">Requires <code>CHAT_STORAGE_RETENTION_PER_DEVICE_ENABLED=true</code> on the server.</p>
                    </div>
                </section>

                <section class="gowa-settings-section">
                    <button type="button" class="gowa-settings-section-head" @click="toggleSection('other')">
                        <span>Other</span>
                        <span class="gowa-chevron" :class="{ open: openSections.other }">›</span>
                    </button>
                    <div v-show="openSections.other" class="gowa-settings-section-body">
                        <label class="gowa-field-label">Auto reply message</label>
                        <textarea rows="2" class="gowa-input" v-model="settings.auto_reply" placeholder="Leave empty to disable"></textarea>
                        <div class="gowa-check-grid">
                            <label class="gowa-check"><input type="checkbox" v-model="settings.auto_reject_call"> Auto reject calls</label>
                            <label class="gowa-check"><input type="checkbox" v-model="settings.media_auto_download"> Auto download media</label>
                            <label class="gowa-check"><input type="checkbox" v-model="settings.account_validation"> Account validation</label>
                        </div>
                    </div>
                </section>
            </div>
        </div>
    </div>
    `
};
