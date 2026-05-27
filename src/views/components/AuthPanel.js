export default {
    name: 'AuthPanel',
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
    <div class="platform-panel">
        <div class="ui stackable grid">
            <div class="eleven wide column">
                <div class="ui segment">
                    <h3 class="ui header">
                        <i class="key icon"></i>
                        <div class="content">
                            Authentication
                            <div class="sub header">Global, account, or session API key via X-API-Key.</div>
                        </div>
                    </h3>
                    <div class="ui form">
                        <div class="field">
                            <label>API Key</label>
                            <div class="ui action input fluid">
                                <input type="password" v-model="apiKeyInput" placeholder="gowa_glb_... / gowa_acc_... / gowa_ses_...">
                                <button class="ui primary button" type="button" :class="{loading: loadingProfile}" @click="saveApiKey">Save</button>
                                <button class="ui button" type="button" @click="clearApiKey">Clear</button>
                            </div>
                        </div>
                    </div>
                    <div class="ui message" :class="isAuthenticated ? 'positive' : 'warning'">
                        <div class="header" v-if="isAuthenticated">Connected as {{ keyTypeLabel }} key</div>
                        <div class="header" v-else>No API key configured</div>
                        <div v-if="isAuthenticated" class="ui list">
                            <div class="item" v-if="profile.key_id"><b>Key ID:</b> <code>{{ profile.key_id }}</code></div>
                            <div class="item" v-if="profile.account_id"><b>Account ID:</b> <code>{{ profile.account_id }}</code></div>
                            <div class="item" v-if="profile.device_id"><b>Device ID:</b> <code>{{ profile.device_id }}</code></div>
                            <div class="item" v-if="profile.account"><b>Account:</b> {{ profile.account.name }} ({{ profile.account.slug }})</div>
                        </div>
                        <p v-else>Paste your API key and click Save to unlock platform features.</p>
                    </div>
                </div>
            </div>
            <div class="five wide column" v-if="isGlobalKey">
                <div class="ui segment">
                    <h4 class="ui header">
                        <i class="building icon"></i>
                        <div class="content">Accounts</div>
                    </h4>
                    <p class="ui tiny text">Create accounts, then generate an account API key below.</p>
                    <div class="ui form">
                        <div class="field">
                            <label>Name</label>
                            <input type="text" v-model="newAccount.name" @input="onAccountNameInput" placeholder="My Company">
                        </div>
                        <div class="field">
                            <label>Slug</label>
                            <input type="text" v-model="newAccount.slug" placeholder="my-company">
                        </div>
                        <div class="field">
                            <label>Max devices</label>
                            <input type="number" min="1" v-model.number="newAccount.max_devices">
                        </div>
                        <button class="ui teal button fluid" :class="{loading: creatingAccount}" @click="createAccount">
                            Create account
                        </button>
                    </div>
                    <div class="ui divider"></div>
                    <div class="ui relaxed divided list" v-if="accounts.length">
                        <div class="item" v-for="acc in accounts" :key="acc.id">
                            <div class="content">
                                <div class="header">{{ acc.name }}</div>
                                <div class="description">
                                    <code>{{ acc.id }}</code><br>
                                    slug: {{ acc.slug }} · max: {{ acc.max_devices }}
                                </div>
                            </div>
                        </div>
                    </div>
                    <div class="ui message" v-else-if="!loadingAccounts">No accounts yet.</div>
                    <div class="ui active inline loader" v-if="loadingAccounts"></div>
                </div>
            </div>
        </div>

        <div class="ui segment" v-if="isGlobalKey || isAccountKey">
            <h3 class="ui header">
                <i class="id badge icon"></i>
                <div class="content">
                    Account API keys
                    <div class="sub header">
                        <span v-if="isGlobalKey">Generate <code>gowa_acc_...</code> keys per account. Plaintext is shown once.</span>
                        <span v-else>Your account keys (only a global key can create new ones).</span>
                    </div>
                </div>
            </h3>

            <div class="ui positive message" v-if="createdAccountKey">
                <div class="header">New account key for {{ accountNameById(createdAccountKey.accountId) }}</div>
                <p>Copy and store it securely. It will not be shown again.</p>
                <div class="ui action input fluid">
                    <input type="text" readonly :value="createdAccountKey.apiKey">
                    <button type="button" class="ui button" @click="copyText(createdAccountKey.apiKey)">Copy</button>
                    <button type="button" class="ui primary button" @click="useCreatedAccountKey">Use this key</button>
                </div>
            </div>

            <div class="ui active inline loader" v-if="loadingAccountKeys"></div>

            <div v-else-if="isGlobalKey && accounts.length">
                <div class="ui styled accordion fluid account-keys-accordion">
                    <template v-for="acc in accounts" :key="acc.id">
                        <div class="title">
                            <i class="dropdown icon"></i>
                            {{ acc.name }}
                            <span class="ui mini label">{{ keysForAccount(acc.id).length }} key(s)</span>
                        </div>
                        <div class="content">
                            <div class="ui form">
                                <div class="two fields">
                                    <div class="field">
                                        <label>Key name (optional)</label>
                                        <input type="text"
                                               :value="accountKeyName(acc.id)"
                                               @input="setAccountKeyName(acc.id, $event.target.value)"
                                               placeholder="Production integration">
                                    </div>
                                    <div class="field">
                                        <label>&nbsp;</label>
                                        <button type="button"
                                                class="ui teal button"
                                                :class="{loading: creatingAccountKeyFor === acc.id}"
                                                @click="createAccountKey(acc.id)">
                                            Generate account API key
                                        </button>
                                    </div>
                                </div>
                            </div>
                            <table class="ui celled compact table" v-if="keysForAccount(acc.id).length">
                                <thead>
                                    <tr>
                                        <th>Name</th>
                                        <th>Prefix</th>
                                        <th>Created</th>
                                        <th></th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr v-for="key in keysForAccount(acc.id)" :key="key.id">
                                        <td>{{ key.name || '—' }}</td>
                                        <td><code>{{ key.key_prefix }}</code></td>
                                        <td>{{ key.created_at }}</td>
                                        <td>
                                            <button type="button" class="ui mini red button" @click="revokeAccountKey(key.id)">Revoke</button>
                                        </td>
                                    </tr>
                                </tbody>
                            </table>
                            <div class="ui message" v-else>No keys for this account yet.</div>
                        </div>
                    </template>
                </div>
            </div>

            <table class="ui celled compact table" v-else-if="visibleAccountKeys.length">
                <thead>
                    <tr>
                        <th>Name</th>
                        <th>Prefix</th>
                        <th>Account</th>
                        <th>Created</th>
                        <th v-if="isGlobalKey"></th>
                    </tr>
                </thead>
                <tbody>
                    <tr v-for="key in visibleAccountKeys" :key="key.id">
                        <td>{{ key.name || '—' }}</td>
                        <td><code>{{ key.key_prefix }}</code></td>
                        <td><code>{{ key.account_id }}</code></td>
                        <td>{{ key.created_at }}</td>
                        <td v-if="isGlobalKey">
                            <button type="button" class="ui mini red button" @click="revokeAccountKey(key.id)">Revoke</button>
                        </td>
                    </tr>
                </tbody>
            </table>

            <div class="ui message" v-else-if="!loadingAccountKeys">
                No account API keys yet.
                <span v-if="isGlobalKey"> Create an account above, then generate a key.</span>
            </div>
        </div>
    </div>
    `
};
