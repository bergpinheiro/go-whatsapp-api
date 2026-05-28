export default {
    name: 'AuthPanel',
    props: {
        hideAuth: { type: Boolean, default: false },
    },
    data() {
        return {
            apiKeyInput: '',
            profile: null,
            accounts: [],
            accountKeys: [],
            loadingProfile: false,
            loadingAccounts: false,
            loadingAccountKeys: false,
            creatingAccount: false,
            creatingAccountKeyFor: '',
            accountKeyNames: {},
            createdAccountKey: null,
            newAccount: { name: '', slug: '', max_devices: 5 },
        };
    },
    computed: {
        isAuthenticated() {
            return !!this.profile;
        },
        isGlobalKey() {
            return this.profile?.key_type === 'global';
        },
        isAccountKey() {
            return this.profile?.key_type === 'account';
        },
        isSessionKey() {
            return this.profile?.key_type === 'session';
        },
        keyTypeLabel() {
            const map = { global: 'Global', account: 'Account', session: 'Session' };
            return map[this.profile?.key_type] || 'Unknown';
        },
        canManageAccountKeys() {
            return this.isGlobalKey;
        },
        visibleAccountKeys() {
            if (this.isAccountKey && this.profile?.account_id) {
                return this.accountKeys.filter(k => k.account_id === this.profile.account_id);
            }
            return this.accountKeys;
        },
    },
    methods: {
        loadStoredKey() {
            this.apiKeyInput = localStorage.getItem('gowa_api_key') || '';
        },
        async saveApiKey() {
            window.applyApiKeyHeader(this.apiKeyInput);
            await this.refreshProfile();
            showSuccessInfo('API key saved');
        },
        clearApiKey() {
            this.apiKeyInput = '';
            window.applyApiKeyHeader('');
            this.profile = null;
            this.accounts = [];
            this.accountKeys = [];
            this.createdAccountKey = null;
            this.$emit('auth-updated', null);
            this.$emit('accounts-updated', []);
            showSuccessInfo('API key cleared');
        },
        async refreshProfile() {
            this.loadingProfile = true;
            try {
                const res = await window.http.get('/me');
                this.profile = res.data?.results || null;
                this.$emit('auth-updated', this.profile);
                if (this.isGlobalKey) {
                    await this.fetchAccounts();
                } else {
                    this.accounts = [];
                    this.$emit('accounts-updated', []);
                }
                if (this.isGlobalKey || this.isAccountKey) {
                    await this.fetchAccountKeys();
                } else {
                    this.accountKeys = [];
                }
            } catch (err) {
                this.profile = null;
                this.accounts = [];
                this.accountKeys = [];
                this.$emit('auth-updated', null);
                this.$emit('accounts-updated', []);
                const msg = err.response?.data?.message || err.message || 'Invalid API key';
                showErrorInfo(msg);
            } finally {
                this.loadingProfile = false;
            }
        },
        async fetchAccounts() {
            if (!this.isGlobalKey) return;
            this.loadingAccounts = true;
            try {
                const res = await window.http.get('/admin/accounts');
                this.accounts = res.data?.results || [];
                this.$emit('accounts-updated', this.accounts);
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to load accounts';
                showErrorInfo(msg);
            } finally {
                this.loadingAccounts = false;
            }
        },
        async fetchAccountKeys() {
            if (!this.isGlobalKey && !this.isAccountKey) return;
            this.loadingAccountKeys = true;
            try {
                const res = await window.http.get('/me/keys');
                const all = res.data?.results || [];
                this.accountKeys = all.filter(k => k.key_type === 'account');
            } catch (err) {
                this.accountKeys = [];
                const msg = err.response?.data?.message || err.message || 'Failed to load account keys';
                showErrorInfo(msg);
            } finally {
                this.loadingAccountKeys = false;
            }
        },
        keysForAccount(accountId) {
            return this.accountKeys.filter(k => k.account_id === accountId);
        },
        accountKeyName(accountId) {
            return this.accountKeyNames[accountId] || '';
        },
        setAccountKeyName(accountId, value) {
            this.accountKeyNames = { ...this.accountKeyNames, [accountId]: value };
        },
        slugify(value) {
            return (value || '')
                .toLowerCase()
                .trim()
                .replace(/[^a-z0-9]+/g, '-')
                .replace(/^-+|-+$/g, '');
        },
        onAccountNameInput() {
            if (!this.newAccount.slug) {
                this.newAccount.slug = this.slugify(this.newAccount.name);
            }
        },
        async createAccount() {
            if (!this.newAccount.name.trim()) {
                showErrorInfo('Account name is required');
                return;
            }
            this.creatingAccount = true;
            try {
                const payload = {
                    name: this.newAccount.name.trim(),
                    slug: this.newAccount.slug.trim() || this.slugify(this.newAccount.name),
                    max_devices: Number(this.newAccount.max_devices) || 5,
                };
                const res = await window.http.post('/admin/accounts', payload);
                showSuccessInfo('Account created');
                this.newAccount = { name: '', slug: '', max_devices: 5 };
                await this.fetchAccounts();
                if (res.data?.results?.id) {
                    this.$emit('account-created', res.data.results);
                }
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to create account';
                showErrorInfo(msg);
            } finally {
                this.creatingAccount = false;
            }
        },
        async createAccountKey(accountId) {
            if (!this.canManageAccountKeys || !accountId) return;
            this.creatingAccountKeyFor = accountId;
            this.createdAccountKey = null;
            try {
                const payload = {};
                const name = (this.accountKeyNames[accountId] || '').trim();
                if (name) payload.name = name;
                const res = await window.http.post(
                    `/admin/accounts/${encodeURIComponent(accountId)}/keys`,
                    payload
                );
                this.createdAccountKey = {
                    accountId,
                    apiKey: res.data?.results?.api_key || '',
                    prefix: res.data?.results?.key?.key_prefix || '',
                    name: res.data?.results?.key?.name || name,
                };
                this.setAccountKeyName(accountId, '');
                showSuccessInfo('Account API key created — copy it now, it will not be shown again');
                await this.fetchAccountKeys();
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to create account key';
                showErrorInfo(msg);
            } finally {
                this.creatingAccountKeyFor = '';
            }
        },
        async revokeAccountKey(keyId) {
            if (!keyId) return;
            try {
                await window.http.delete(`/me/keys/${encodeURIComponent(keyId)}`);
                showSuccessInfo('Account key revoked');
                if (this.createdAccountKey) this.createdAccountKey = null;
                await this.fetchAccountKeys();
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to revoke key';
                showErrorInfo(msg);
            }
        },
        useCreatedAccountKey() {
            if (!this.createdAccountKey?.apiKey) return;
            this.useApiKey(this.createdAccountKey.apiKey);
        },
        useApiKey(apiKey) {
            if (!apiKey) return;
            this.apiKeyInput = apiKey;
            this.saveApiKey();
        },
        copyText(value) {
            if (!value || !navigator.clipboard) return;
            navigator.clipboard.writeText(value).then(() => {
                showSuccessInfo('Copied to clipboard');
            });
        },
        accountNameById(accountId) {
            const acc = this.accounts.find(a => a.id === accountId);
            return acc ? acc.name : accountId;
        },
    },
    updated() {
        if (this.hideAuth) return;
        this.$nextTick(() => {
            $('.account-keys-accordion').accordion();
        });
    },
    mounted() {
        this.loadStoredKey();
        if (this.apiKeyInput) {
            this.refreshProfile();
        }
    },
    template: `
    <div class="gowa-admin">
        <div v-if="!hideAuth" class="gowa-panel">
            <h2 class="gowa-panel-title">Authentication</h2>
            <p class="gowa-panel-desc">Global, account, or session API key via <code>X-API-Key</code>.</p>
            <div class="gowa-auth-input-row">
                <input type="password" class="gowa-auth-input" v-model="apiKeyInput" placeholder="gowa_glb_... / gowa_acc_... / gowa_ses_...">
                <button type="button" class="gowa-btn gowa-btn-primary" :disabled="loadingProfile" @click="saveApiKey">Save</button>
                <button type="button" class="gowa-btn" @click="clearApiKey">Clear</button>
            </div>
            <div v-if="isAuthenticated" class="gowa-auth-profile" style="margin-top:0.75rem;">
                <div><span>Connected as</span><code>{{ keyTypeLabel }} key</code></div>
                <div v-if="profile.key_id"><span>Key ID</span><code>{{ profile.key_id }}</code></div>
            </div>
            <div v-else class="gowa-alert gowa-alert-warning" style="margin-top:0.75rem;margin-bottom:0;">Paste your API key and click Save.</div>
        </div>

        <div class="gowa-admin-grid" v-if="isGlobalKey">
            <div class="gowa-panel">
                <h2 class="gowa-panel-title">Accounts</h2>
                <p class="gowa-panel-desc">Create accounts, then generate account API keys below.</p>
                <div class="gowa-form-stack">
                    <label class="gowa-field-label">Name</label>
                    <input type="text" class="gowa-input" v-model="newAccount.name" @input="onAccountNameInput" placeholder="My Company">
                    <label class="gowa-field-label">Slug</label>
                    <input type="text" class="gowa-input" v-model="newAccount.slug" placeholder="my-company">
                    <label class="gowa-field-label">Max devices</label>
                    <input type="number" min="1" class="gowa-input gowa-input-sm" v-model.number="newAccount.max_devices">
                    <button type="button" class="gowa-btn gowa-btn-primary" :disabled="creatingAccount" @click="createAccount">
                        {{ creatingAccount ? 'Creating…' : 'Create account' }}
                    </button>
                </div>
                <div class="gowa-account-list" v-if="accounts.length">
                    <div v-for="acc in accounts" :key="acc.id" class="gowa-account-item">
                        <strong>{{ acc.name }}</strong>
                        <span class="gowa-text-muted">{{ acc.slug }} · max {{ acc.max_devices }}</span>
                        <code>{{ acc.id }}</code>
                    </div>
                </div>
                <p v-else-if="!loadingAccounts" class="gowa-text-muted">No accounts yet.</p>
            </div>
        </div>

        <div class="gowa-panel" v-if="isGlobalKey || isAccountKey">
            <h2 class="gowa-panel-title">Account API keys</h2>
            <p class="gowa-panel-desc" v-if="isGlobalKey">Generate <code>gowa_acc_...</code> keys per account. Plaintext is shown once.</p>
            <p class="gowa-panel-desc" v-else>Your account keys.</p>

            <div class="gowa-alert gowa-alert-info" v-if="createdAccountKey">
                <strong>New key for {{ accountNameById(createdAccountKey.accountId) }}</strong>
                <p>Copy and store securely — it won't be shown again.</p>
                <div class="gowa-auth-input-row">
                    <input type="text" class="gowa-auth-input" readonly :value="createdAccountKey.apiKey">
                    <button type="button" class="gowa-btn" @click="copyText(createdAccountKey.apiKey)">Copy</button>
                    <button type="button" class="gowa-btn gowa-btn-primary" @click="useCreatedAccountKey">Use key</button>
                </div>
            </div>

            <div v-if="loadingAccountKeys" class="gowa-loading">Loading keys…</div>

            <div v-else-if="isGlobalKey && accounts.length" class="gowa-keys-by-account">
                <div v-for="acc in accounts" :key="acc.id" class="gowa-keys-account-block">
                    <h3 class="gowa-panel-subtitle">{{ acc.name }} <span class="gowa-badge">{{ keysForAccount(acc.id).length }} key(s)</span></h3>
                    <div class="gowa-form-row">
                        <div class="gowa-form-field">
                            <label class="gowa-field-label">Key name (optional)</label>
                            <input type="text" class="gowa-input" :value="accountKeyName(acc.id)" @input="setAccountKeyName(acc.id, $event.target.value)" placeholder="Production integration">
                        </div>
                        <div class="gowa-form-actions">
                            <button type="button" class="gowa-btn gowa-btn-primary" :disabled="creatingAccountKeyFor === acc.id" @click="createAccountKey(acc.id)">
                                {{ creatingAccountKeyFor === acc.id ? 'Generating…' : 'Generate key' }}
                            </button>
                        </div>
                    </div>
                    <div class="gowa-table-wrap" v-if="keysForAccount(acc.id).length">
                        <table class="gowa-table">
                            <thead><tr><th>Name</th><th>Prefix</th><th>Created</th><th></th></tr></thead>
                            <tbody>
                                <tr v-for="key in keysForAccount(acc.id)" :key="key.id">
                                    <td>{{ key.name || '—' }}</td>
                                    <td><code>{{ key.key_prefix }}</code></td>
                                    <td>{{ key.created_at }}</td>
                                    <td><button type="button" class="gowa-btn gowa-btn-sm gowa-btn-danger" @click="revokeAccountKey(key.id)">Revoke</button></td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                    <p v-else class="gowa-text-muted">No keys for this account yet.</p>
                </div>
            </div>

            <div class="gowa-table-wrap" v-else-if="visibleAccountKeys.length">
                <table class="gowa-table">
                    <thead><tr><th>Name</th><th>Prefix</th><th>Account</th><th>Created</th><th v-if="isGlobalKey"></th></tr></thead>
                    <tbody>
                        <tr v-for="key in visibleAccountKeys" :key="key.id">
                            <td>{{ key.name || '—' }}</td>
                            <td><code>{{ key.key_prefix }}</code></td>
                            <td><code>{{ key.account_id }}</code></td>
                            <td>{{ key.created_at }}</td>
                            <td v-if="isGlobalKey"><button type="button" class="gowa-btn gowa-btn-sm gowa-btn-danger" @click="revokeAccountKey(key.id)">Revoke</button></td>
                        </tr>
                    </tbody>
                </table>
            </div>
            <p v-else-if="!loadingAccountKeys" class="gowa-text-muted">No account API keys yet.</p>
        </div>
    </div>
    `
};
