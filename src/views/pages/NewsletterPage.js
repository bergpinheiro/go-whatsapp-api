import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'NewsletterPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Newsletter</h1>
            <p>Manage WhatsApp newsletter channels.</p>
        </div>
        <device-required-banner></device-required-banner>
        <div class="gowa-action-grid" :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <newsletter-list></newsletter-list>
        </div>
    </div>
    `,
};
