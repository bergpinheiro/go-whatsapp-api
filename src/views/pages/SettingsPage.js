import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'SettingsPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Settings</h1>
            <p>Webhooks, media, presence and retention for the active device.</p>
        </div>
        <device-required-banner></device-required-banner>
        <div :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <device-settings :device-id="appState.selectedDeviceId"></device-settings>
        </div>
    </div>
    `,
};
