export default {
    name: 'ApiKeysPage',
    inject: ['appState'],
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>API Keys</h1>
            <p>Connect with global, account or session keys and manage session credentials.</p>
        </div>

        <api-key-connect></api-key-connect>

        <div class="gowa-panel" v-if="appState.authProfile && appState.authProfile.key_type !== 'session'">
            <h2 class="gowa-panel-title">Session keys</h2>
            <p style="margin:0 0 0.75rem;color:var(--text-muted);font-size:0.875rem;">
                Create <code>gowa_ses_...</code> keys scoped to a device. Requires a selected device.
            </p>
            <session-key-manager
                :device-id="appState.selectedDeviceId"
                :auth-profile="appState.authProfile">
            </session-key-manager>
        </div>

        <div class="gowa-alert gowa-alert-info" v-if="appState.authProfile?.key_type === 'global'">
            Global key connected. Manage accounts and account keys in <a href="#/admin">Admin</a>.
        </div>
    </div>
    `,
};
