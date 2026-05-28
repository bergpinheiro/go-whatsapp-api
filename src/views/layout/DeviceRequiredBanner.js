export default {
    name: 'DeviceRequiredBanner',
    inject: ['appState'],
    template: `
    <div v-if="!appState.selectedDeviceId" class="gowa-alert gowa-alert-warning">
        <strong>Device required.</strong>
        Select or create a device in the <a href="#/devices">Devices</a> section to use this page.
    </div>
    `,
};
