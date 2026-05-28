const ICONS = {
    dashboard: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/></svg>',
    devices: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="3" width="20" height="14" rx="1"/><path d="M8 21h8M12 17v4"/></svg>',
    messages: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>',
    tools: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>',
    chats: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 6H3"/><path d="M21 12H3"/><path d="M15 18H3"/></svg>',
    groups: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>',
    account: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>',
    newsletter: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 4h16v16H4z"/><path d="M22 6 12 13 2 6"/></svg>',
    settings: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/><path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"/></svg>',
    keys: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m21 2-2 2"/><circle cx="7.5" cy="15.5" r="5.5"/><path d="m21 2-5 5"/></svg>',
    admin: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3 2 9l10 6 10-6-10-6Z"/><path d="m2 15 10 6 10-6"/></svg>',
    developer: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/></svg>',
};

export default {
    name: 'AppSidebar',
    inject: ['appState'],
    props: {
        open: { type: Boolean, default: false },
    },
    emits: ['close'],
    computed: {
        navSections() {
            const device = [
                { to: '/dashboard', label: 'Dashboard', icon: 'dashboard' },
                { to: '/devices', label: 'Devices', icon: 'devices' },
                { to: '/messages', label: 'Messages', icon: 'messages', device: true },
                { to: '/message-tools', label: 'Message tools', icon: 'tools', device: true },
                { to: '/chats', label: 'Chats', icon: 'chats', device: true },
                { to: '/groups', label: 'Groups', icon: 'groups', device: true },
                { to: '/account', label: 'Account', icon: 'account', device: true },
                { to: '/newsletter', label: 'Newsletter', icon: 'newsletter', device: true },
                { to: '/settings', label: 'Settings', icon: 'settings', device: true },
            ];
            const platform = [
                { to: '/api-keys', label: 'API Keys', icon: 'keys', highlight: !this.appState.authProfile },
                { to: '/developer', label: 'Developer', icon: 'developer' },
                { to: '/admin', label: 'Admin', icon: 'admin', admin: true },
            ];
            return [
                { label: 'Platform', items: platform },
                { label: 'Workspace', items: device },
            ];
        },
        isAdmin() {
            return this.appState.authProfile?.key_type === 'global';
        },
    },
    methods: {
        icon(name) {
            return ICONS[name] || '';
        },
        visible(item) {
            if (item.admin && !this.isAdmin) return false;
            return true;
        },
        isActive(path) {
            return this.$route.path === path;
        },
        navigate(path) {
            this.$router.push(path);
            this.$emit('close');
        },
    },
    template: `
    <aside class="gowa-sidebar" :class="{ open }">
        <div class="gowa-sidebar-brand">
            <img :src="appState.logoPath" alt="GoWA">
            <div>
                <span>GoWA Console</span>
                <small>{{ appState.appVersion }}</small>
            </div>
        </div>
        <nav class="gowa-nav">
            <div v-for="section in navSections" :key="section.label" class="gowa-nav-section">
                <div class="gowa-nav-label">{{ section.label }}</div>
                <a v-for="item in section.items"
                   v-show="visible(item)"
                   :key="item.to"
                   href="#"
                   class="gowa-nav-link"
                   :class="{ active: isActive(item.to), 'gowa-nav-link-highlight': item.highlight }"
                   @click.prevent="navigate(item.to)">
                    <span v-html="icon(item.icon)"></span>
                    {{ item.label }}
                </a>
            </div>
        </nav>
    </aside>
    `,
};
