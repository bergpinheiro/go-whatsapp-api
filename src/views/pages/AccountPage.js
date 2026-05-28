import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'AccountPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Account</h1>
            <p>Profile, privacy and business information for the connected WhatsApp account.</p>
        </div>
        <device-required-banner></device-required-banner>
        <div class="gowa-action-grid" :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <account-avatar></account-avatar>
            <account-change-avatar></account-change-avatar>
            <account-change-push-name></account-change-push-name>
            <account-user-info></account-user-info>
            <account-business-profile></account-business-profile>
            <account-privacy></account-privacy>
            <account-contact></account-contact>
            <account-user-check></account-user-check>
        </div>
    </div>
    `,
};
