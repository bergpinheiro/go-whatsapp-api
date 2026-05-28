import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'GroupsPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    data() {
        return { tab: 'browse' };
    },
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Groups</h1>
            <p>Create, join and manage WhatsApp groups.</p>
        </div>
        <device-required-banner></device-required-banner>
        <div :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <div class="gowa-tabs">
                <button type="button" class="gowa-tab" :class="{ active: tab === 'browse' }" @click="tab = 'browse'">Browse</button>
                <button type="button" class="gowa-tab" :class="{ active: tab === 'create' }" @click="tab = 'create'">Create &amp; join</button>
                <button type="button" class="gowa-tab" :class="{ active: tab === 'manage' }" @click="tab = 'manage'">Manage</button>
            </div>
            <div v-show="tab === 'browse'" class="gowa-action-grid">
                <group-list :connected="appState.connected_devices"></group-list>
                <group-info></group-info>
                <group-info-from-link></group-info-from-link>
            </div>
            <div v-show="tab === 'create'" class="gowa-action-grid">
                <group-create></group-create>
                <group-join-with-link></group-join-with-link>
                <group-get-invite-link></group-get-invite-link>
            </div>
            <div v-show="tab === 'manage'" class="gowa-action-grid">
                <group-add-participants></group-add-participants>
                <group-set-photo></group-set-photo>
                <group-set-name></group-set-name>
                <group-set-locked></group-set-locked>
                <group-set-announce></group-set-announce>
                <group-set-topic></group-set-topic>
            </div>
        </div>
    </div>
    `,
};
