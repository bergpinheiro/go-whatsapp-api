import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'MessagesPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    data() {
        return { tab: 'text' };
    },
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Messages</h1>
            <p>Send text, media and interactive content through the connected device.</p>
        </div>
        <device-required-banner></device-required-banner>

        <div :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <div class="gowa-tabs">
                <button type="button" class="gowa-tab" :class="{ active: tab === 'text' }" @click="tab = 'text'">Text &amp; links</button>
                <button type="button" class="gowa-tab" :class="{ active: tab === 'media' }" @click="tab = 'media'">Media</button>
                <button type="button" class="gowa-tab" :class="{ active: tab === 'interactive' }" @click="tab = 'interactive'">Interactive</button>
                <button type="button" class="gowa-tab" :class="{ active: tab === 'presence' }" @click="tab = 'presence'">Presence</button>
            </div>

            <div v-show="tab === 'text'" class="gowa-action-grid">
                <send-message></send-message>
                <send-link></send-link>
                <send-location></send-location>
                <send-contact></send-contact>
            </div>
            <div v-show="tab === 'media'" class="gowa-action-grid">
                <send-image></send-image>
                <send-file :max-file-size="appState.maxFileSize"></send-file>
                <send-video :max-video-size="appState.maxVideoSize"></send-video>
                <send-audio></send-audio>
                <send-sticker></send-sticker>
                <send-ptv :max-video-size="appState.maxVideoSize"></send-ptv>
            </div>
            <div v-show="tab === 'interactive'" class="gowa-action-grid">
                <send-poll></send-poll>
                <send-poll-vote></send-poll-vote>
                <send-buttons></send-buttons>
                <send-list></send-list>
            </div>
            <div v-show="tab === 'presence'" class="gowa-action-grid">
                <send-presence></send-presence>
                <send-chat-presence></send-chat-presence>
            </div>
        </div>
    </div>
    `,
};
