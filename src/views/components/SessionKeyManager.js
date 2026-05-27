export default {
    name: 'SessionKeyManager',
    props: {
        deviceId: { type: String, default: '' },
        authProfile: { type: Object, default: null },
    },
    data() {
        return {
            keys: [],
            loading: false,
            creating: false,
            keyName: '',
            createdKey: '',
        };
    },
    computed: {
        canManageKeys() {
            if (!this.authProfile || !this.deviceId) return false;
            return this.authProfile.key_type === 'global' || this.authProfile.key_type === 'account';
        },
    },
    watch: {
        deviceId: {
            immediate: true,
            handler() {
                this.fetchKeys();
            },
        },
        authProfile() {
            this.fetchKeys();
        },
    },
    methods: {
        async fetchKeys() {
            if (!this.deviceId || !this.authProfile) {
                this.keys = [];
                return;
            }
            this.loading = true;
            try {
                const res = await window.http.get('/me/keys');
                const all = res.data?.results || [];
                this.keys = all.filter(k => k.device_id === this.deviceId);
            } catch (err) {
                this.keys = [];
                if (this.authProfile?.key_type !== 'session') {
                    const msg = err.response?.data?.message || err.message || 'Failed to list keys';
                    showErrorInfo(msg);
                }
            } finally {
                this.loading = false;
            }
        },
        async createSessionKey() {
            if (!this.canManageKeys) return;
            this.creating = true;
            this.createdKey = '';
            try {
                const payload = {};
                if (this.keyName.trim()) payload.name = this.keyName.trim();
                const res = await window.http.post(
                    `/me/devices/${encodeURIComponent(this.deviceId)}/keys`,
                    payload
                );
                this.createdKey = res.data?.results?.api_key || '';
                this.keyName = '';
                showSuccessInfo('Session key created — copy it now, it will not be shown again');
                await this.fetchKeys();
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to create session key';
                showErrorInfo(msg);
            } finally {
                this.creating = false;
            }
        },
        async revokeKey(keyId) {
            if (!keyId) return;
            try {
                await window.http.delete(`/me/keys/${encodeURIComponent(keyId)}`);
                showSuccessInfo('Key revoked');
                if (this.createdKey) this.createdKey = '';
                await this.fetchKeys();
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to revoke key';
                showErrorInfo(msg);
            }
        },
        copyCreatedKey() {
            if (!this.createdKey || !navigator.clipboard) return;
            navigator.clipboard.writeText(this.createdKey).then(() => {
                showSuccessInfo('Session key copied to clipboard');
            });
        },
    },
    template: `
    <div class="ui segment" v-if="deviceId">
        <h3 class="ui header">
            <i class="shield alternate icon"></i>
            <div class="content">
                Session API keys
                <div class="sub header">Scoped keys for device <code>{{ deviceId }}</code></div>
            </div>
        </h3>
        <div class="ui warning message" v-if="!canManageKeys">
            Session keys cannot create other keys. Use a global or account key to manage session keys.
        </div>
        <div v-else>
            <div class="ui form">
                <div class="two fields">
                    <div class="field">
                        <label>Key name (optional)</label>
                        <input type="text" v-model="keyName" placeholder="Production bot">
                    </div>
                    <div class="field">
                        <label>&nbsp;</label>
                        <button type="button" class="ui teal button" :class="{loading: creating}" @click="createSessionKey">
                            Create session key
                        </button>
                    </div>
                </div>
            </div>
            <div class="ui positive message" v-if="createdKey">
                <div class="header">New session key (shown once)</div>
                <div class="ui action input fluid">
                    <input type="text" readonly :value="createdKey">
                    <button type="button" class="ui button" @click="copyCreatedKey">Copy</button>
                </div>
            </div>
            <div class="ui divider"></div>
            <div class="ui active inline loader" v-if="loading"></div>
            <table class="ui celled compact table" v-else-if="keys.length">
                <thead>
                    <tr>
                        <th>Name</th>
                        <th>Prefix</th>
                        <th>Created</th>
                        <th></th>
                    </tr>
                </thead>
                <tbody>
                    <tr v-for="key in keys" :key="key.id">
                        <td>{{ key.name || '—' }}</td>
                        <td><code>{{ key.key_prefix }}</code></td>
                        <td>{{ key.created_at }}</td>
                        <td>
                            <button type="button" class="ui mini red button" @click="revokeKey(key.id)">Revoke</button>
                        </td>
                    </tr>
                </tbody>
            </table>
            <div class="ui message" v-else>No session keys for this device.</div>
        </div>
    </div>
    `
};
