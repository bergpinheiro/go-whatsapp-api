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
    updated() {
        this.$nextTick(() => {
            $('.device-settings-accordion').accordion();
        });
    },
    methods: {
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
    <div class="ui segment" v-if="deviceId">
        <h3 class="ui header">
            <i class="cog icon"></i>
            <div class="content">
                Device settings
                <div class="sub header">Per-device read, presence, webhooks and Chatwoot for <code>{{ deviceId }}</code></div>
            </div>
        </h3>
        <div class="ui active centered inline loader" v-if="loading"></div>
        <div v-else-if="settings" class="ui form">
            <div class="ui styled accordion fluid device-settings-accordion">
                <div class="title active"><i class="dropdown icon"></i> Read &amp; composing</div>
                <div class="content active">
                    <div class="three fields">
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.auto_mark_read_on_receive">
                                <label>Auto mark read on receive</label>
                            </div>
                        </div>
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.mark_chat_read_on_reply">
                                <label>Mark chat read before reply</label>
                            </div>
                        </div>
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.composing_before_send">
                                <label>Composing before send</label>
                            </div>
                        </div>
                    </div>
                    <div class="field">
                        <label>Composing duration (seconds)</label>
                        <input type="number" min="0" v-model.number="settings.composing_duration_sec">
                    </div>
                </div>

                <div class="title"><i class="dropdown icon"></i> Presence</div>
                <div class="content">
                    <div class="two fields">
                        <div class="field">
                            <label>Presence mode</label>
                            <select class="ui dropdown" v-model="settings.presence_mode">
                                <option value="none">none</option>
                                <option value="connect">connect</option>
                                <option value="activity">activity</option>
                                <option value="pulse">pulse</option>
                            </select>
                        </div>
                        <div class="field">
                            <label>On connect</label>
                            <select class="ui dropdown" v-model="settings.presence_on_connect">
                                <option value="none">none</option>
                                <option value="available">available</option>
                                <option value="unavailable">unavailable</option>
                            </select>
                        </div>
                    </div>
                    <div class="three fields">
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.presence_activity_enabled">
                                <label>Activity enabled</label>
                            </div>
                        </div>
                        <div class="field">
                            <label>Idle seconds</label>
                            <input type="number" min="0" v-model.number="settings.presence_idle_seconds">
                        </div>
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.presence_pulse_enabled">
                                <label>Pulse enabled</label>
                            </div>
                        </div>
                    </div>
                    <div class="two fields" v-if="settings.presence_pulse_enabled">
                        <div class="field">
                            <label>Pulse interval (sec)</label>
                            <input type="number" min="0" v-model.number="settings.presence_pulse_interval_sec">
                        </div>
                        <div class="field">
                            <label>Pulse duration (sec)</label>
                            <input type="number" min="0" v-model.number="settings.presence_pulse_duration_sec">
                        </div>
                    </div>
                </div>

                <div class="title"><i class="dropdown icon"></i> Webhooks</div>
                <div class="content">
                    <button type="button" class="ui mini button" @click="addWebhook"><i class="plus icon"></i> Add webhook</button>
                    <div class="ui segment" v-for="(webhook, index) in settings.webhooks" :key="index">
                        <div class="field">
                            <label>URL</label>
                            <input type="url" v-model="webhook.url" placeholder="https://example.com/webhook">
                        </div>
                        <div class="field">
                            <label>Secret (optional)</label>
                            <input type="text" v-model="webhook.secret" placeholder="HMAC secret">
                        </div>
                        <div class="field">
                            <label>Events (empty = all)</label>
                            <div class="ui labels">
                                <a class="ui label"
                                   v-for="evt in webhookEventsOptions"
                                   :key="evt"
                                   :class="{ teal: isWebhookEventSelected(webhook, evt) }"
                                   @click.prevent="toggleWebhookEvent(webhook, evt)">
                                    {{ evt }}
                                </a>
                            </div>
                        </div>
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="webhook.insecure_skip_verify">
                                <label>Insecure skip verify</label>
                            </div>
                        </div>
                        <button type="button" class="ui mini red button" @click="removeWebhook(index)">Remove</button>
                    </div>
                    <div class="ui message" v-if="!settings.webhooks.length">No webhooks configured. Instance env fallback applies.</div>
                </div>

                <div class="title"><i class="dropdown icon"></i> Chatwoot</div>
                <div class="content">
                    <div class="field">
                        <div class="ui toggle checkbox">
                            <input type="checkbox" v-model="settings.chatwoot.enabled">
                            <label>Enabled</label>
                        </div>
                    </div>
                    <div class="two fields">
                        <div class="field">
                            <label>URL</label>
                            <input type="url" v-model="settings.chatwoot.url">
                        </div>
                        <div class="field">
                            <label>API token</label>
                            <input type="password" v-model="settings.chatwoot.api_token">
                        </div>
                    </div>
                    <div class="three fields">
                        <div class="field">
                            <label>Account ID</label>
                            <input type="number" v-model.number="settings.chatwoot.account_id">
                        </div>
                        <div class="field">
                            <label>Inbox ID</label>
                            <input type="number" v-model.number="settings.chatwoot.inbox_id">
                        </div>
                        <div class="field">
                            <label>Import days limit</label>
                            <input type="number" v-model.number="settings.chatwoot.days_limit_import_messages">
                        </div>
                    </div>
                    <div class="field">
                        <div class="ui toggle checkbox">
                            <input type="checkbox" v-model="settings.chatwoot.import_messages">
                            <label>Import messages</label>
                        </div>
                    </div>
                </div>

                <div class="title"><i class="dropdown icon"></i> History retention</div>
                <div class="content">
                    <div class="field">
                        <label>Retention days (0 = use global CHAT_STORAGE_RETENTION_DAYS)</label>
                        <input type="number" min="0" v-model.number="settings.history_retention_days">
                    </div>
                    <p class="ui tiny text">Requires <code>CHAT_STORAGE_RETENTION_PER_DEVICE_ENABLED=true</code> on the server.</p>
                </div>

                <div class="title"><i class="dropdown icon"></i> Other</div>
                <div class="content">
                    <div class="field">
                        <label>Auto reply message</label>
                        <textarea rows="2" v-model="settings.auto_reply" placeholder="Leave empty to disable"></textarea>
                    </div>
                    <div class="three fields">
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.auto_reject_call">
                                <label>Auto reject calls</label>
                            </div>
                        </div>
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.media_auto_download">
                                <label>Auto download media</label>
                            </div>
                        </div>
                        <div class="field">
                            <div class="ui toggle checkbox">
                                <input type="checkbox" v-model="settings.account_validation">
                                <label>Account validation</label>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            <div class="ui divider"></div>
            <button type="button" class="ui primary button" :class="{loading: saving}" @click="saveSettings">
                Save settings
            </button>
            <button type="button" class="ui button" @click="fetchSettings">Reload</button>
        </div>
    </div>
    `
};
