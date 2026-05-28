import GowaModal from '../layout/GowaModal.js';

export default {
    name: 'ConnectionPanel',
    components: { GowaModal },
    inject: ['appState'],
    props: {
        loggedIn: { type: Boolean, default: false },
    },
    emits: ['reload-devices'],
    data() {
        return {
            qrOpen: false,
            codeOpen: false,
            loginLink: '',
            loginDurationSec: 0,
            countdownTimer: null,
            phone: '',
            pairCode: null,
            submittingCode: false,
            reconnecting: false,
            loggingOut: false,
        };
    },
    beforeUnmount() {
        this.stopCountdown();
    },
    methods: {
        async openQrModal() {
            if (this.loggedIn) {
                showErrorInfo('Device is already logged in.');
                return;
            }
            this.qrOpen = true;
            await this.refreshQr();
        },
        async refreshQr() {
            this.stopCountdown();
            try {
                const res = await window.http.get('app/login');
                const results = res.data.results;
                this.loginLink = results.qr_link;
                this.loginDurationSec = results.qr_duration;
                this.startCountdown();
            } catch (error) {
                const msg = error.response?.data?.message || error.message;
                showErrorInfo(msg);
            }
        },
        startCountdown() {
            this.stopCountdown();
            this.countdownTimer = setInterval(() => {
                if (this.loginDurationSec > 0) {
                    this.loginDurationSec--;
                } else {
                    this.refreshQr();
                }
            }, 1000);
        },
        stopCountdown() {
            if (this.countdownTimer) {
                clearInterval(this.countdownTimer);
                this.countdownTimer = null;
            }
        },
        closeQrModal() {
            this.qrOpen = false;
            this.stopCountdown();
        },
        openCodeModal() {
            if (this.loggedIn) {
                showErrorInfo('Device is already logged in.');
                return;
            }
            this.codeOpen = true;
            this.pairCode = null;
            this.phone = '';
        },
        async submitPairCode() {
            if (this.submittingCode || !this.phone.trim()) return;
            this.submittingCode = true;
            try {
                const { data } = await window.http.get('/app/login-with-code', {
                    params: { phone: this.phone.trim() },
                });
                this.pairCode = data.results.pair_code;
            } catch (err) {
                showErrorInfo(err.response?.data?.message || err.message);
            } finally {
                this.submittingCode = false;
            }
        },
        async reconnect() {
            this.reconnecting = true;
            try {
                await window.http.get('/app/reconnect');
                showSuccessInfo('Reconnect requested');
                this.$emit('reload-devices');
            } catch (err) {
                showErrorInfo(err.response?.data?.message || err.message);
            } finally {
                this.reconnecting = false;
            }
        },
        async logout() {
            this.loggingOut = true;
            try {
                await window.http.get('/app/logout');
                showSuccessInfo('Logout requested');
                this.$emit('reload-devices');
            } catch (err) {
                showErrorInfo(err.response?.data?.message || err.message);
            } finally {
                this.loggingOut = false;
            }
        },
    },
    template: `
    <div class="gowa-connection-panel">
        <div class="gowa-connection-status" :class="loggedIn ? 'online' : 'offline'">
            <span class="gowa-connection-dot"></span>
            <div>
                <strong>{{ loggedIn ? 'Connected to WhatsApp' : 'Not connected' }}</strong>
                <p v-if="appState.selectedDeviceId">Device <code>{{ appState.selectedDeviceId }}</code></p>
                <p v-else>Select a device above to connect.</p>
            </div>
        </div>

        <div class="gowa-action-grid">
            <button type="button" class="gowa-action-tile" :disabled="!appState.selectedDeviceId || loggedIn" @click="openQrModal">
                <span class="gowa-action-icon">QR</span>
                <span class="gowa-action-label">Scan QR code</span>
                <span class="gowa-action-desc">Pair via Linked Devices</span>
            </button>
            <button type="button" class="gowa-action-tile" :disabled="!appState.selectedDeviceId || loggedIn" @click="openCodeModal">
                <span class="gowa-action-icon">#</span>
                <span class="gowa-action-label">Pair with code</span>
                <span class="gowa-action-desc">Enter phone, get pairing code</span>
            </button>
            <button type="button" class="gowa-action-tile" :disabled="!appState.selectedDeviceId || reconnecting" @click="reconnect">
                <span class="gowa-action-icon">↻</span>
                <span class="gowa-action-label">{{ reconnecting ? 'Reconnecting…' : 'Reconnect' }}</span>
                <span class="gowa-action-desc">Restore WhatsApp session</span>
            </button>
            <button type="button" class="gowa-action-tile danger" :disabled="!appState.selectedDeviceId || !loggedIn || loggingOut" @click="logout">
                <span class="gowa-action-icon">⏻</span>
                <span class="gowa-action-label">{{ loggingOut ? 'Logging out…' : 'Logout' }}</span>
                <span class="gowa-action-desc">Disconnect this device</span>
            </button>
        </div>

        <gowa-modal v-model="qrOpen" title="Scan QR code" size="lg" @close="closeQrModal">
            <div class="gowa-qr-layout">
                <div class="gowa-qr-image">
                    <img v-if="loginLink" :src="loginLink" alt="WhatsApp QR code">
                    <div v-else class="gowa-qr-placeholder">Loading QR…</div>
                </div>
                <div class="gowa-qr-help">
                    <p><strong>How to pair</strong></p>
                    <ol>
                        <li>Open WhatsApp on your phone</li>
                        <li>Settings → Linked Devices → Link a device</li>
                        <li>Scan the QR code</li>
                    </ol>
                    <p class="gowa-text-muted" v-if="loginDurationSec > 0">Expires in {{ loginDurationSec }}s (auto-refresh)</p>
                    <p class="gowa-text-muted" v-else>Refreshing QR code…</p>
                </div>
            </div>
            <template #footer>
                <button type="button" class="gowa-btn" @click="closeQrModal">Close</button>
                <button type="button" class="gowa-btn gowa-btn-primary" @click="refreshQr">Refresh QR</button>
            </template>
        </gowa-modal>

        <gowa-modal v-model="codeOpen" title="Pair with code" size="md">
            <div class="gowa-form-stack">
                <p class="gowa-text-muted">WhatsApp → Linked Devices → Link with phone number instead.</p>
                <label class="gowa-field-label">Phone number (with country code)</label>
                <input type="text" class="gowa-input" v-model="phone" placeholder="5511999999999" @keyup.enter="submitPairCode" :disabled="submittingCode">
                <button type="button" class="gowa-btn gowa-btn-primary" :disabled="submittingCode || !phone.trim()" @click="submitPairCode">
                    {{ submittingCode ? 'Requesting…' : 'Get pair code' }}
                </button>
                <div v-if="pairCode" class="gowa-pair-code">
                    <span class="gowa-pair-code-label">Your pair code</span>
                    <span class="gowa-pair-code-value">{{ pairCode }}</span>
                </div>
            </div>
            <template #footer>
                <button type="button" class="gowa-btn" @click="codeOpen = false">Close</button>
            </template>
        </gowa-modal>
    </div>
    `,
};
