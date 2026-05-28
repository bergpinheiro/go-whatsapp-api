export default {
    name: 'AdminPage',
    inject: ['appState'],
    computed: {
        isGlobal() {
            return this.appState.authProfile?.key_type === 'global';
        },
    },
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Admin</h1>
            <p>Global account and platform administration.</p>
        </div>
        <div v-if="!isGlobal" class="gowa-alert gowa-alert-warning">
            Admin tools require a global API key. Configure one in <a href="#/api-keys">API Keys</a>.
        </div>
        <auth-panel
            v-show="isGlobal"
            hide-auth
            @auth-updated="appState.handleAuthUpdated"
            @accounts-updated="appState.handleAccountsUpdated">
        </auth-panel>
    </div>
    `,
};
