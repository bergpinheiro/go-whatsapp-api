export default {
    name: 'AppTopbar',
    inject: ['appState'],
    emits: ['toggle-sidebar'],
    computed: {
        pageTitle() {
            return this.$route.meta?.title || 'Console';
        },
        deviceOptions() {
            return this.appState.deviceList || [];
        },
        connectionLabel() {
            if (!this.appState.selectedDeviceId) return 'No device';
            return this.appState.isSelectedDeviceLoggedIn ? 'Online' : 'Offline';
        },
        connectionClass() {
            if (!this.appState.selectedDeviceId) return '';
            return this.appState.isSelectedDeviceLoggedIn ? 'online' : 'offline';
        },
        hasApiKey() {
            return !!this.appState.authProfile;
        },
    },
    methods: {
        onDeviceChange(event) {
            const id = event.target.value;
            this.appState.handleDeviceSelected(id);
        },
        toggleTheme() {
            this.appState.toggleTheme();
        },
    },
    template: `
    <header class="gowa-topbar">
        <button type="button" class="gowa-btn gowa-btn-icon hide-desktop" @click="$emit('toggle-sidebar')" aria-label="Menu">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 6h16M4 12h16M4 18h16"/></svg>
        </button>
        <div class="gowa-topbar-title">{{ pageTitle }}</div>
        <select v-if="deviceOptions.length"
                class="gowa-select hide-mobile"
                :value="appState.selectedDeviceId"
                @change="onDeviceChange">
            <option value="">Select device</option>
            <option v-for="d in deviceOptions" :key="d.id || d.device" :value="d.id || d.device">
                {{ d.id || d.device }} ({{ d.state || 'unknown' }})
            </option>
        </select>
        <span class="gowa-badge hide-mobile" :class="connectionClass">{{ connectionLabel }}</span>
        <span class="gowa-badge hide-mobile" :class="hasApiKey ? 'online' : 'offline'">
            {{ hasApiKey ? 'API key set' : 'No API key' }}
        </span>
        <button type="button" class="gowa-btn gowa-btn-icon" @click="toggleTheme" :title="appState.isDark ? 'Light mode' : 'Dark mode'">
            <svg v-if="!appState.isDark" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>
            <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="5"/><path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"/></svg>
        </button>
        <a class="gowa-btn hide-mobile" :href="appState.docsPath" target="_blank" rel="noopener">API Docs</a>
    </header>
    `,
};
