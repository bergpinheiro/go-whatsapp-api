export default {
    name: 'DeviceManager',
    props: {
        wsBasePath: {
            type: String,
            default: ''
        },
        authProfile: {
            type: Object,
            default: null
        },
        accounts: {
            type: Array,
            default: () => []
        }
    },
    data() {
        return {
            deviceList: [],
            selectedDeviceId: '',
            deviceIdInput: '',
            selectedAccountId: '',
            isCreatingDevice: false,
            deviceToDelete: { id: '', jid: '', state: '' },
            isDeleting: false
        }
    },
    computed: {
        selectedDevice() {
            if (!this.selectedDeviceId) return null;
            return this.deviceList.find(d => (d.id || d.device) === this.selectedDeviceId) || null;
        },
        isSelectedDeviceLoggedIn() {
            return this.selectedDevice?.state === 'logged_in';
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
        resolvedAccountId() {
            if (this.isGlobalKey) {
                return this.selectedAccountId;
            }
            if (this.authProfile?.account_id) {
                return this.authProfile.account_id;
            }
            return '';
        },
        accountOptions() {
            return this.accounts || [];
        }
    },
    watch: {
        authProfile: {
            immediate: true,
            handler(profile) {
                if (profile?.key_type === 'session' && profile.device_id) {
                    this.setDeviceContext(profile.device_id);
                }
                if (profile?.account_id && !this.selectedAccountId) {
                    this.selectedAccountId = profile.account_id;
                }
                if (profile) {
                    this.fetchDevices();
                } else {
                    this.deviceList = [];
                    this.selectedDeviceId = '';
                    this.$emit('device-selected', '');
                }
            }
        },
        accounts(list) {
            if (this.isGlobalKey && list.length && !this.selectedAccountId) {
                this.selectedAccountId = list[0].id;
            }
        }
    },
    methods: {
        async fetchDevices() {
            if (!this.authProfile) {
                this.deviceList = [];
                return;
            }
            try {
                const res = await window.http.get(`/devices`);
                this.deviceList = res.data.results || [];
                if (!this.selectedDeviceId && this.deviceList.length > 0) {
                    const first = this.deviceList[0].id || this.deviceList[0].device;
                    this.setDeviceContext(first);
                }
                this.$emit('devices-updated', this.deviceList);
            } catch (err) {
                console.error(err);
            }
        },
        setDeviceContext(id) {
            if (!id) {
                showErrorInfo('Device ID is required');
                return;
            }
            this.selectedDeviceId = id;
            this.$emit('device-selected', id);
            showSuccessInfo(`Using device ${id}`);
        },
        async createDevice() {
            if (!this.canCreateDevice) {
                showErrorInfo('Session keys cannot create devices');
                return;
            }
            if (this.isGlobalKey && !this.resolvedAccountId) {
                showErrorInfo('Select an account — global keys require account_id');
                return;
            }
            try {
                this.isCreatingDevice = true;
                const payload = {};
                if (this.deviceIdInput.trim()) {
                    payload.device_id = this.deviceIdInput.trim();
                }
                if (this.isGlobalKey) {
                    payload.account_id = this.resolvedAccountId;
                }
                const res = await window.http.post('/devices', payload);
                const deviceID = res.data?.results?.id || res.data?.results?.device_id || this.deviceIdInput;
                this.setDeviceContext(deviceID);
                this.deviceIdInput = '';
                await this.fetchDevices();
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to create device';
                showErrorInfo(msg);
            } finally {
                this.isCreatingDevice = false;
            }
        },
        useDeviceFromInput() {
            if (!this.deviceIdInput) {
                showErrorInfo('Enter a device_id or create one first.');
                return;
            }
            this.setDeviceContext(this.deviceIdInput.trim());
        },
        openDeleteModal(deviceId, jid) {
            const device = this.deviceList.find(d => (d.id || d.device) === deviceId);
            this.deviceToDelete = { id: deviceId, jid: jid || '', state: device?.state || '' };
            $('#deleteDeviceModal').modal({
                closable: false,
                onApprove: () => {
                    this.executeDelete();
                    return false;
                },
                onDeny: () => {
                    this.resetDeleteState();
                }
            }).modal('show');
        },
        resetDeleteState() {
            this.deviceToDelete = { id: '', jid: '', state: '' };
            this.isDeleting = false;
        },
        async executeDelete() {
            const deviceId = this.deviceToDelete.id;
            if (!deviceId) {
                showErrorInfo('No device selected for deletion');
                return;
            }
            try {
                this.isDeleting = true;

                window.http.get(`/app/logout`, {
                    headers: { 'X-Device-Id': encodeURIComponent(deviceId) }
                }).catch(() => {});

                await window.http.delete(`/devices/${encodeURIComponent(deviceId)}`);
                showSuccessInfo(`Device ${deviceId} deleted successfully`);
                $('#deleteDeviceModal').modal('hide');

                if (this.selectedDeviceId === deviceId) {
                    this.selectedDeviceId = '';
                    this.$emit('device-selected', '');
                }

                await this.fetchDevices();
                this.resetDeleteState();
            } catch (err) {
                const msg = err.response?.data?.message || err.message || 'Failed to delete device';
                showErrorInfo(msg);
                this.isDeleting = false;
            }
        },
        refresh() {
            this.fetchDevices();
        },
        updateDeviceList(devices) {
            if (Array.isArray(devices)) {
                this.deviceList = devices;
                this.$emit('devices-updated', devices);
            }
        }
    },
    mounted() {
        if (this.authProfile) {
            this.fetchDevices();
        }
    },
    template: `
    <div class="ui stackable grid">
        <div class="ten wide column">
            <div class="ui segment">
                <h3 class="ui header">
                    <i class="mobile alternate icon"></i>
                    <div class="content">
                        Devices
                        <div class="sub header">Create or select a device, then open login below.</div>
                    </div>
                </h3>
                <div class="ui warning message" v-if="!authProfile">
                    Save an API key above before managing devices.
                </div>
                <div class="ui form" v-else>
                    <div class="field" v-if="isGlobalKey">
                        <label>Account <span class="ui red tiny label">required for global key</span></label>
                        <select class="ui dropdown" v-model="selectedAccountId">
                            <option value="">Select account...</option>
                            <option v-for="acc in accountOptions" :key="acc.id" :value="acc.id">
                                {{ acc.name }} ({{ acc.slug }})
                            </option>
                        </select>
                        <div class="ui pointing label" v-if="!accountOptions.length">
                            Create an account in the panel above first.
                        </div>
                    </div>
                    <div class="two fields">
                        <div class="field">
                            <label>Device ID (optional)</label>
                            <input type="text" v-model="deviceIdInput" placeholder="Leave empty to auto-generate" :disabled="isSessionKey">
                        </div>
                        <div class="field">
                            <label>Actions</label>
                            <div class="ui buttons">
                                <button class="ui primary button"
                                        :class="{loading: isCreatingDevice, disabled: !canCreateDevice}"
                                        :disabled="!canCreateDevice"
                                        @click="createDevice">
                                    Create device
                                </button>
                                <div class="or"></div>
                                <button class="ui button" @click="useDeviceFromInput" :disabled="isSessionKey">Use this device</button>
                            </div>
                        </div>
                    </div>
                    <div class="ui info message" v-if="isSessionKey">
                        Session key is bound to device <code>{{ authProfile.device_id }}</code>.
                    </div>
                </div>
                <div class="ui divider"></div>

                <div class="ui relaxed list" v-if="deviceList.length">
                    <div class="item" v-for="dev in deviceList" :key="dev.id || dev.device">
                        <i class="mobile alternate icon"></i>
                        <div class="content">
                            <div class="header">{{ dev.id || dev.device }}</div>
                            <div class="description">
                                <span>State: {{ dev.state || 'unknown' }}</span>
                                <span v-if="dev.jid"> · JID: {{ dev.jid }}</span>
                            </div>
                        </div>
                        <div class="right floated content">
                            <button class="ui mini button"
                                    :class="{active: selectedDeviceId === (dev.id || dev.device)}"
                                    @click="setDeviceContext(dev.id || dev.device)">
                                {{ selectedDeviceId === (dev.id || dev.device) ? 'Selected' : 'Use' }}
                            </button>
                            <button class="ui mini red icon button"
                                    v-if="canCreateDevice"
                                    @click="openDeleteModal(dev.id || dev.device, dev.jid)"
                                    :class="{loading: isDeleting && deviceToDelete.id === (dev.id || dev.device)}">
                                <i class="trash icon" style="margin: 0;"></i>
                            </button>
                        </div>
                    </div>
                </div>
                <div class="ui message" v-else-if="authProfile">
                    No devices yet. Create one to begin.
                </div>
            </div>
        </div>
        <div class="six wide column">
            <div class="ui warning message">
                <div class="header">How to log in</div>
                <ul class="list">
                    <li>Step 1: Save API key and create/select a device.</li>
                    <li>Step 2: Configure device settings and session keys if needed.</li>
                    <li>Step 3: Open Login card to pair (QR or code).</li>
                    <li>REST sends <code>X-Device-Id</code>; WS: <code>{{ wsBasePath }}/ws?device_id=&lt;id&gt;</code></li>
                </ul>
            </div>
        </div>

        <div class="ui small modal" id="deleteDeviceModal">
            <div class="header">
                <i class="trash alternate icon"></i>
                Confirm Delete Device
            </div>
            <div class="content">
                <p>Are you sure you want to delete this device?</p>
                <div class="ui segment">
                    <p><strong>Device ID:</strong> <code>{{ deviceToDelete.id }}</code></p>
                    <p v-if="deviceToDelete.jid"><strong>JID:</strong> <code>{{ deviceToDelete.jid }}</code></p>
                </div>
                <div class="ui warning message">
                    <div class="header">Warning</div>
                    <p>This action will permanently delete the device and all associated data including chats and messages. This cannot be undone.</p>
                </div>
            </div>
            <div class="actions">
                <button class="ui cancel button">Cancel</button>
                <button class="ui red approve button" :class="{loading: isDeleting}">
                    <i class="trash icon"></i>
                    Delete Device
                </button>
            </div>
        </div>
    </div>
    `
}
