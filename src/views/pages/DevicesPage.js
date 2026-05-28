import ConnectionPanel from '../components/ConnectionPanel.js';

export default {
    name: 'DevicesPage',
    components: { ConnectionPanel },
    inject: ['appState'],
    mounted() {
        this.appState.registerDeviceManager(this.$refs.deviceManager);
    },
    beforeUnmount() {
        this.appState.registerDeviceManager(null);
    },
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Devices</h1>
            <p>Manage WhatsApp sessions, connection state and device context.</p>
        </div>

        <device-manager
            ref="deviceManager"
            :ws-base-path="appState.wsBasePath"
            :auth-profile="appState.authProfile"
            :accounts="appState.accounts"
            :active-device-id="appState.selectedDeviceId"
            @device-selected="appState.handleDeviceSelected"
            @devices-updated="appState.handleDevicesUpdated">
        </device-manager>

        <div class="gowa-panel" v-if="appState.authProfile">
            <h2 class="gowa-panel-title">Connection</h2>
            <p class="gowa-panel-desc">Pair WhatsApp to the selected device or manage the active session.</p>
            <connection-panel
                :logged-in="appState.isSelectedDeviceLoggedIn"
                @reload-devices="appState.handleReloadDevice">
            </connection-panel>
        </div>
    </div>
    `,
};
