export default {
    name: 'DashboardPage',
    inject: ['appState'],
    computed: {
        totalDevices() {
            return (this.appState.deviceList || []).length;
        },
        onlineDevices() {
            return (this.appState.deviceList || []).filter(d => d.state === 'logged_in').length;
        },
        selectedLabel() {
            return this.appState.selectedDeviceId || 'None';
        },
        keyType() {
            return this.appState.authProfile?.key_type || 'none';
        },
        isAuthenticated() {
            return !!this.appState.authProfile;
        },
        quickLinks() {
            return [
                { to: '/devices', label: 'Devices', desc: 'Manage sessions & connect WhatsApp', icon: '◫' },
                { to: '/messages', label: 'Messages', desc: 'Send text, media and interactive', icon: '✉' },
                { to: '/chats', label: 'Chats', desc: 'Browse stored conversations', icon: '💬' },
                { to: '/settings', label: 'Settings', desc: 'Webhooks, presence & Chatwoot', icon: '⚙' },
                { to: '/api-keys', label: 'API Keys', desc: 'Manage authentication keys', icon: '🔑' },
                { to: '/developer', label: 'Developer', desc: 'Docs, headers & WebSocket', icon: '</>' },
            ];
        },
    },
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Dashboard</h1>
            <p>Overview of your workspace, devices and API access.</p>
        </div>

        <api-key-connect compact></api-key-connect>

        <template v-if="isAuthenticated">
            <div class="gowa-stat-grid">
                <div class="gowa-stat">
                    <div class="gowa-stat-label">Devices</div>
                    <div class="gowa-stat-value">{{ totalDevices }}</div>
                </div>
                <div class="gowa-stat">
                    <div class="gowa-stat-label">Online</div>
                    <div class="gowa-stat-value">{{ onlineDevices }}</div>
                </div>
                <div class="gowa-stat">
                    <div class="gowa-stat-label">Active device</div>
                    <div class="gowa-stat-value gowa-stat-value-sm">{{ selectedLabel }}</div>
                </div>
                <div class="gowa-stat">
                    <div class="gowa-stat-label">API key type</div>
                    <div class="gowa-stat-value gowa-stat-value-sm" style="text-transform:capitalize;">{{ keyType }}</div>
                </div>
            </div>

            <div class="gowa-panel">
                <h2 class="gowa-panel-title">Workspace</h2>
                <p class="gowa-panel-desc">Jump to the area you need. Device-scoped pages require an active session.</p>
                <div class="gowa-action-grid gowa-action-grid-nav">
                    <router-link v-for="link in quickLinks" :key="link.to" :to="link.to" class="gowa-action-tile gowa-action-tile-link">
                        <span class="gowa-action-icon">{{ link.icon }}</span>
                        <span class="gowa-action-label">{{ link.label }}</span>
                        <span class="gowa-action-desc">{{ link.desc }}</span>
                    </router-link>
                </div>
            </div>

            <div v-if="!appState.selectedDeviceId" class="gowa-alert gowa-alert-info">
                No active device. Go to <router-link to="/devices">Devices</router-link> to create or select a session and connect WhatsApp.
            </div>
            <div v-else-if="!appState.isSelectedDeviceLoggedIn" class="gowa-alert gowa-alert-warning">
                Device <code>{{ appState.selectedDeviceId }}</code> is not logged in. Open <router-link to="/devices">Devices</router-link> to scan QR or pair with code.
            </div>
        </template>
    </div>
    `,
};
