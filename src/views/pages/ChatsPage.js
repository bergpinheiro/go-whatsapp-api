import DeviceRequiredBanner from '../layout/DeviceRequiredBanner.js';

export default {
    name: 'ChatsPage',
    components: { DeviceRequiredBanner },
    inject: ['appState'],
    data() {
        return { selectedChatJid: '' };
    },
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Chats</h1>
            <p>Browse conversations, messages and chat-level settings.</p>
        </div>
        <device-required-banner></device-required-banner>
        <div :class="{ 'gowa-disabled-section': !appState.selectedDeviceId }">
            <div class="gowa-split">
                <div>
                    <div class="gowa-panel" style="margin-bottom:0.75rem;">
                        <h2 class="gowa-panel-title">Conversations</h2>
                        <chat-list embedded @chat-selected="selectedChatJid = $event"></chat-list>
                    </div>
                    <div class="gowa-panel">
                        <h2 class="gowa-panel-title">Chat tools</h2>
                        <div class="gowa-action-grid">
                            <chat-pin-manager></chat-pin-manager>
                            <chat-disappearing-manager></chat-disappearing-manager>
                        </div>
                    </div>
                </div>
                <div class="gowa-panel">
                    <chat-messages embedded :chat-jid="selectedChatJid"></chat-messages>
                </div>
            </div>
        </div>
    </div>
    `,
};
