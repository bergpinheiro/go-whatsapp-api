export default {
    name: 'ApiKeyConnect',
    inject: ['appState'],
    props: {
        compact: { type: Boolean, default: false },
    },
    emits: ['auth-updated', 'accounts-updated'],
    data() {
        return {
            apiKeyInput: '',
            loading: false,
            showKey: false,
            expanded: false,
        };
    },
    computed: {
        isAuthenticated() {
            return !!this.appState.authProfile;
        },
        keyTypeLabel() {
            const type = this.appState.authProfile?.key_type;
            const map = { global: 'Global', account: 'Account', session: 'Session' };
            return map[type] || 'Unknown';
        },
        keyHints() {
            return [
                { prefix: 'gowa_glb_', label: 'Global', desc: 'Manage accounts, devices and platform admin.' },
                { prefix: 'gowa_acc_', label: 'Account', desc: 'Manage devices and session keys for one account.' },
                { prefix: 'gowa_ses_', label: 'Session', desc: 'Scoped to a single device; X-Device-Id is optional.' },
            ];
        },
    },
    mounted() {
        this.apiKeyInput = localStorage.getItem(window.API_KEY_STORAGE || 'gowa_api_key') || '';
        if (this.apiKeyInput && !this.isAuthenticated) {
            this.connect();
        }
    },
    methods: {
        detectHint(value) {
            const key = (value || '').trim();
            if (key.startsWith('gowa_glb_')) return 'global';
            if (key.startsWith('gowa_acc_')) return 'account';
            if (key.startsWith('gowa_ses_')) return 'session';
            return '';
        },
        async connect() {
            const key = this.apiKeyInput.trim();
            if (!key) {
                window.showErrorInfo('Paste your API key first');
                return;
            }
            this.loading = true;
            window.applyApiKeyHeader(key);
            try {
                const res = await window.http.get('/me');
                const profile = res.data?.results || null;
                this.appState.handleAuthUpdated(profile);
                this.expanded = false;

                let accounts = [];
                if (profile?.key_type === 'global') {
                    const accRes = await window.http.get('/admin/accounts');
                    accounts = accRes.data?.results || [];
                    this.appState.handleAccountsUpdated(accounts);
                } else {
                    this.appState.handleAccountsUpdated([]);
                }

                this.$emit('auth-updated', profile);
                this.$emit('accounts-updated', accounts);
                window.showSuccessInfo(`Connected with ${this.keyTypeLabel} API key`);
            } catch (err) {
                window.applyApiKeyHeader('');
                this.apiKeyInput = '';
                this.appState.handleAuthUpdated(null);
                this.appState.handleAccountsUpdated([]);
                const msg = err.response?.data?.message || err.message || 'Invalid API key';
                window.showErrorInfo(msg);
            } finally {
                this.loading = false;
            }
        },
        disconnect() {
            this.apiKeyInput = '';
            window.applyApiKeyHeader('');
            this.appState.handleAuthUpdated(null);
            this.appState.handleAccountsUpdated([]);
            this.$emit('auth-updated', null);
            this.$emit('accounts-updated', []);
            window.showSuccessInfo('API key cleared');
        },
    },
    template: `
    <div class="gowa-panel gowa-auth-panel" :class="{ 'gowa-auth-compact': compact && isAuthenticated && !expanded }">
        <div v-if="compact && isAuthenticated && !expanded" class="gowa-auth-compact-bar">
            <span class="gowa-badge online">{{ keyTypeLabel }} key connected</span>
            <code class="gowa-auth-compact-id">{{ appState.authProfile.key_id }}</code>
            <div class="gowa-auth-compact-actions">
                <router-link to="/api-keys" class="gowa-btn gowa-btn-sm">Manage keys</router-link>
                <button type="button" class="gowa-btn gowa-btn-sm" @click="expanded = true">Change key</button>
            </div>
        </div>

        <template v-else>
        <div class="gowa-auth-header">
            <div>
                <h2 class="gowa-panel-title" style="margin-bottom:0.25rem;">Connect with API key</h2>
                <p class="gowa-auth-subtitle">
                    Paste a global, account or session key. The console uses <code>X-API-Key</code> on every request.
                </p>
            </div>
            <span v-if="isAuthenticated" class="gowa-badge online">{{ keyTypeLabel }} key</span>
            <span v-else class="gowa-badge offline">Not connected</span>
        </div>

        <div class="gowa-auth-hints">
            <div v-for="hint in keyHints" :key="hint.prefix" class="gowa-auth-hint" :class="{ active: detectHint(apiKeyInput) === hint.label.toLowerCase() }">
                <div class="gowa-auth-hint-title">{{ hint.prefix }}…</div>
                <div class="gowa-auth-hint-label">{{ hint.label }}</div>
                <div class="gowa-auth-hint-desc">{{ hint.desc }}</div>
            </div>
        </div>

        <div class="gowa-auth-form">
            <label class="gowa-auth-label" for="gowa-api-key-input">API key</label>
            <div class="gowa-auth-input-row">
                <input
                    id="gowa-api-key-input"
                    v-model="apiKeyInput"
                    :type="showKey ? 'text' : 'password'"
                    class="gowa-auth-input"
                    placeholder="gowa_glb_... / gowa_acc_... / gowa_ses_..."
                    @keyup.enter="connect">
                <button type="button" class="gowa-btn" @click="showKey = !showKey">{{ showKey ? 'Hide' : 'Show' }}</button>
                <button type="button" class="gowa-btn gowa-btn-primary" :disabled="loading" @click="connect">
                    {{ loading ? 'Connecting…' : (isAuthenticated ? 'Update key' : 'Connect') }}
                </button>
                <button v-if="isAuthenticated" type="button" class="gowa-btn" @click="disconnect">Clear</button>
            </div>
        </div>

        <div v-if="isAuthenticated" class="gowa-auth-profile">
            <div v-if="appState.authProfile.key_id"><span>Key ID</span><code>{{ appState.authProfile.key_id }}</code></div>
            <div v-if="appState.authProfile.account_id"><span>Account ID</span><code>{{ appState.authProfile.account_id }}</code></div>
            <div v-if="appState.authProfile.device_id"><span>Device ID</span><code>{{ appState.authProfile.device_id }}</code></div>
            <div v-if="appState.authProfile.account"><span>Account</span><code>{{ appState.authProfile.account.name }} ({{ appState.authProfile.account.slug }})</code></div>
        </div>
        </template>
    </div>
    `,
};
