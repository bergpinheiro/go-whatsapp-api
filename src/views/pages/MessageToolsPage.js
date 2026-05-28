import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'MessageToolsPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Message tools</h1>
            <p>Revoke, react, update, delete and mark messages as read.</p>
        </div>
        <device-required-banner></device-required-banner>
        <div class="gowa-action-grid" :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <message-delete></message-delete>
            <message-revoke></message-revoke>
            <message-react></message-react>
            <message-update></message-update>
            <message-read></message-read>
        </div>
    </div>
    `,
};
