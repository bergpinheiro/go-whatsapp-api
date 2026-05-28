import GowaModal from '../layout/GowaModal.js';

export default {
    name: 'DeviceManager',
    components: { GowaModal },
    props: {
        wsBasePath: { type: String, default: '' },
        authProfile: { type: Object, default: null },
        accounts: { type: Array, default: () => [] },
        activeDeviceId: { type: String, default: '' },
    },
    emits: ['device-selected', 'devices-updated'],
    data() {
        return {
            deviceList: [],
            deviceIdInput: '',
            selectedAccountId: '',
            isCreatingDevice: false,
            deleteOpen: false,
            deviceToDelete: { id: '', jid: '', state: '' },
            isDeleting: false,
        };
    },
    computed: {
        selectedDeviceId() {
            return this.activeDeviceId;
        },
        isGlobalKey() {
            return this.authProfile?.key_type === 'global';
        },
        isSessionKey() {
            return this.authProfile?.key_type === 'session';
        },
        canCreateDevice() {
            return this.authProfile && !this.isSessionKey;
        },
        accountOptions() {
            return this.accounts || [];
        },
    },
    watch: {
        authProfile: {
            immediate: true,
            handler(profile) {
                if (profile?.key_type === 'session' && profile.device_id) {
                    this.selectDevice(profile.device_id, true);
                }
                if (profile?.account_id && !this.selectedAccountId) {
                    this.selectedAccountId = profile.account_id;
                }
                if (profile) {
                    this.fetchDevices();
                } else {
                    this.deviceList = [];
                    this.$emit('device-selected', '');
                }
            },
        },
        accounts(list) {
            if (this.isGlobalKey && list.length && !this.selectedAccountId) {
                this.selectedAccountId = list[0].id;
            }
        },
    },
    methods: {
        async fetchDevices() {
            if (!this.authProfile) {
                this.deviceList = [];
                return;
            }
            try {
                const res = await window.http.get('/devices');
                this.deviceList = res.data.results || [];
                this.$emit('devices-updated', this.deviceList);
                if (!this.activeDeviceId && this.deviceList.length > 0) {
                    const first = this.deviceList[0].id || this.deviceList[0].device;
                    this.selectDevice(first, true);
                }
            } catch (err) {
                console.error(err);
            }
        },
        selectDevice(id, silent = false) {
            if (!id) return;
            this.$emit('device-selected', id);
            if (!silent) {
                showSuccessInfo(`Using device ${id}`);
            }
        },
        async createDevice() {
            if (!this.canCreateDevice) {
                showErrorInfo('Session keys cannot create devices');
                return;
            }
            if (this.isGlobalKey && !this.selectedAccountId) {
                showErrorInfo('Select an account first');
                return;
            }
            try {
                this.isCreatingDevice = true;
                const payload = {};
                if (this.deviceIdInput.trim()) {
                    payload.device_id = this.deviceIdInput.trim();
                }
                if (this.isGlobalKey) {
                    payload.account_id = this.selectedAccountId;
                }
                const res = await window.http.post('/devices', payload);
                const deviceID = res.data?.results?.id || res.data?.results?.device_id || this.deviceIdInput;
                this.deviceIdInput = '';
                await this.fetchDevices();
                this.selectDevice(deviceID);
            } catch (err) {
                showErrorInfo(err.response?.data?.message || err.message || 'Failed to create device');
            } finally {
                this.isCreatingDevice = false;
            }
        },
        useDeviceFromInput() {
            if (!this.deviceIdInput.trim()) {
                showErrorInfo('Enter a device ID');
                return;
            }
            this.selectDevice(this.deviceIdInput.trim());
        },
        confirmDelete(dev) {
            const id = dev.id || dev.device;
            this.deviceToDelete = { id, jid: dev.jid || '', state: dev.state || '' };
            this.deleteOpen = true;
        },
        async executeDelete() {
            const deviceId = this.deviceToDelete.id;
            if (!deviceId) return;
            try {
                this.isDeleting = true;
                window.http.get('/app/logout', {
                    headers: { 'X-Device-Id': encodeURIComponent(deviceId) },
                }).catch(() => {});
                await window.http.delete(`/devices/${encodeURIComponent(deviceId)}`);
                showSuccessInfo(`Device ${deviceId} deleted`);
                this.deleteOpen = false;
                if (this.activeDeviceId === deviceId) {
                    this.$emit('device-selected', '');
                }
                await this.fetchDevices();
            } catch (err) {
                showErrorInfo(err.response?.data?.message || err.message || 'Failed to delete device');
            } finally {
                this.isDeleting = false;
                this.deviceToDelete = { id: '', jid: '', state: '' };
            }
        },
        refresh() {
            this.fetchDevices();
        },
        stateBadgeClass(state) {
            if (state === 'logged_in') return 'online';
            if (state === 'connecting') return 'warning';
            return 'offline';
        },
    },
    mounted() {
        if (this.authProfile) {
            this.fetchDevices();
        }
    },
    template: `
    <div class="gowa-device-manager">
        <div v-if="!authProfile" class="gowa-alert gowa-alert-warning">
            Connect with an API key in <a href="#/api-keys">API Keys</a> before managing devices.
        </div>

        <template v-else>
            <div class="gowa-panel">
                <div class="gowa-panel-toolbar">
                    <div>
                        <h2 class="gowa-panel-title">Your devices</h2>
                        <p class="gowa-panel-desc">Create or select a WhatsApp session. REST uses header <code>X-Device-Id</code>.</p>
                    </div>
                </div>

                <div class="gowa-form-row" v-if="canCreateDevice">
                    <div class="gowa-form-field" v-if="isGlobalKey">
                        <label class="gowa-field-label">Account</label>
                        <select class="gowa-input" v-model="selectedAccountId">
                            <option value="">Select account…</option>
                            <option v-for="acc in accountOptions" :key="acc.id" :value="acc.id">
                                {{ acc.name }} ({{ acc.slug }})
                            </option>
                        </select>
                    </div>
                    <div class="gowa-form-field">
                        <label class="gowa-field-label">Device ID <span class="gowa-optional">optional</span></label>
                        <input type="text" class="gowa-input" v-model="deviceIdInput" placeholder="Auto-generate if empty" :disabled="isSessionKey">
                    </div>
                    <div class="gowa-form-actions">
                        <button type="button" class="gowa-btn gowa-btn-primary" :disabled="!canCreateDevice || isCreatingDevice" @click="createDevice">
                            {{ isCreatingDevice ? 'Creating…' : 'Create device' }}
                        </button>
                        <button type="button" class="gowa-btn" :disabled="isSessionKey" @click="useDeviceFromInput">Use ID</button>
                    </div>
                </div>

                <div v-if="isSessionKey" class="gowa-alert gowa-alert-info">
                    Session key is bound to device <code>{{ authProfile.device_id }}</code>.
                </div>

                <div class="gowa-table-wrap" v-if="deviceList.length">
                    <table class="gowa-table">
                        <thead>
                            <tr>
                                <th>Device</th>
                                <th>State</th>
                                <th>JID</th>
                                <th></th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr v-for="dev in deviceList" :key="dev.id || dev.device" :class="{ active: selectedDeviceId === (dev.id || dev.device) }">
                                <td><code>{{ dev.id || dev.device }}</code></td>
                                <td><span class="gowa-badge" :class="stateBadgeClass(dev.state)">{{ dev.state || 'unknown' }}</span></td>
                                <td class="gowa-text-muted"><code v-if="dev.jid">{{ dev.jid }}</code><span v-else>—</span></td>
                                <td class="gowa-table-actions">
                                    <button type="button" class="gowa-btn gowa-btn-sm" :class="{ 'gowa-btn-primary': selectedDeviceId === (dev.id || dev.device) }" @click="selectDevice(dev.id || dev.device)">
                                        {{ selectedDeviceId === (dev.id || dev.device) ? 'Active' : 'Select' }}
                                    </button>
                                    <button v-if="canCreateDevice" type="button" class="gowa-btn gowa-btn-sm gowa-btn-danger" @click="confirmDelete(dev)">Delete</button>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
                <div v-else class="gowa-empty">No devices yet. Create one to get started.</div>
            </div>

            <div class="gowa-panel gowa-panel-muted">
                <h3 class="gowa-panel-subtitle">WebSocket</h3>
                <code class="gowa-code-block">{{ wsBasePath }}/ws?device_id=&lt;device_id&gt;</code>
            </div>
        </template>

        <gowa-modal v-model="deleteOpen" title="Delete device" size="sm">
            <p>Permanently delete <code>{{ deviceToDelete.id }}</code>?</p>
            <p v-if="deviceToDelete.jid" class="gowa-text-muted">JID: <code>{{ deviceToDelete.jid }}</code></p>
            <div class="gowa-alert gowa-alert-warning" style="margin-top:0.75rem;margin-bottom:0;">
                All chats, messages and session data for this device will be removed. This cannot be undone.
            </div>
            <template #footer>
                <button type="button" class="gowa-btn" @click="deleteOpen = false">Cancel</button>
                <button type="button" class="gowa-btn gowa-btn-danger" :disabled="isDeleting" @click="executeDelete">
                    {{ isDeleting ? 'Deleting…' : 'Delete device' }}
                </button>
            </template>
        </gowa-modal>
    </div>
    `,
};
