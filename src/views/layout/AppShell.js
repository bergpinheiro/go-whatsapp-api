import AppSidebar from './AppSidebar.js';
import AppTopbar from './AppTopbar.js';
import AppToast from './AppToast.js';

export default {
    name: 'AppShell',
    components: { AppSidebar, AppTopbar, AppToast },
    inject: ['bootConfig'],
    provide() {
        return { appState: this };
    },
    data() {
        return {
            sidebarOpen: false,
            app_ws: null,
            connected_devices: null,
            deviceList: [],
            selectedDeviceId: '',
            authProfile: null,
            accounts: [],
            deviceManagerRef: null,
            isDark: false,
            wsErrorNotified: false,
        };
    },
    computed: {
        selectedDevice() {
            if (!this.selectedDeviceId) return null;
            return this.deviceList.find(d => (d.id || d.device) === this.selectedDeviceId) || null;
        },
        isSelectedDeviceLoggedIn() {
            return this.selectedDevice?.state === 'logged_in';
        },
        appVersion() {
            return this.bootConfig.appVersion;
        },
        wsBasePath() {
            return this.bootConfig.appBasePath;
        },
        logoPath() {
            return `${this.bootConfig.appBasePath}/assets/gowa.svg`;
        },
        docsPath() {
            return `${this.bootConfig.appBasePath}/docs`;
        },
        maxFileSize() {
            return this.bootConfig.maxFileSize;
        },
        maxVideoSize() {
            return this.bootConfig.maxVideoSize;
        },
        wsExample() {
            const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
            const base = this.bootConfig.appBasePath || '';
            const device = this.selectedDeviceId || '<device_id>';
            return `${protocol}//${location.host}${base}/ws?device_id=${device}&api_key=<your_api_key>`;
        },
    },
    methods: {
        registerDeviceManager(ref) {
            this.deviceManagerRef = ref;
        },
        toggleSidebar() {
            this.sidebarOpen = !this.sidebarOpen;
        },
        closeSidebar() {
            this.sidebarOpen = false;
        },
        loadTheme() {
            const stored = localStorage.getItem('gowa_theme');
            this.isDark = stored === 'dark' || (!stored && window.matchMedia('(prefers-color-scheme: dark)').matches);
            document.documentElement.classList.toggle('dark', this.isDark);
        },
        toggleTheme() {
            this.isDark = !this.isDark;
            document.documentElement.classList.toggle('dark', this.isDark);
            localStorage.setItem('gowa_theme', this.isDark ? 'dark' : 'light');
        },
        applyDeviceHeader(id) {
            const header = window.DEVICE_ID_HEADER || 'X-Device-Id';
            if (id) {
                window.http.defaults.headers.common[header] = id;
            } else {
                delete window.http.defaults.headers.common[header];
                if (this.app_ws) {
                    this.app_ws.close();
                    this.app_ws = null;
                }
            }
        },
        constructWebSocketURL() {
            if (!this.selectedDeviceId) return '';
            const protocol = location.protocol === 'https:' ? 'wss://' : 'ws://';
            const basePath = this.bootConfig.appBasePath || '';
            const params = new URLSearchParams();
            params.set('device_id', this.selectedDeviceId);
            const apiKey = localStorage.getItem(window.API_KEY_STORAGE || 'gowa_api_key') || '';
            if (apiKey) {
                params.set('api_key', apiKey);
            }
            return `${protocol}${location.host}${basePath}/ws?${params.toString()}`;
        },
        closeWebSocket() {
            if (this.app_ws) {
                this.app_ws.close();
                this.app_ws = null;
            }
        },
        async fetchDevicesBootstrap() {
            if (!this.authProfile) {
                this.deviceList = [];
                this.connected_devices = [];
                return;
            }
            try {
                const res = await window.http.get('/devices');
                this.handleDevicesUpdated(res.data?.results || []);
                if (!this.selectedDeviceId && this.deviceList.length > 0) {
                    const first = this.deviceList[0].id || this.deviceList[0].device;
                    this.handleDeviceSelected(first);
                }
            } catch (err) {
                console.error(err);
            }
        },
        handleAuthUpdated(profile) {
            this.authProfile = profile;
            this.deviceManagerRef?.refresh?.();
            this.fetchDevicesBootstrap();
            if (profile?.key_type === 'session' && profile.device_id) {
                this.handleDeviceSelected(profile.device_id);
            }
        },
        handleAccountsUpdated(accounts) {
            this.accounts = accounts || [];
        },
        handleReloadDevice() {
            this.deviceManagerRef?.refresh?.();
            if (this.app_ws?.readyState === WebSocket.OPEN) {
                this.app_ws.send(JSON.stringify({ code: 'FETCH_DEVICES' }));
            }
        },
        handleDeviceSelected(id) {
            this.selectedDeviceId = id;
            this.applyDeviceHeader(id);
            if (id && this.isSelectedDeviceLoggedIn) {
                this.connectWebSocket();
            } else {
                this.closeWebSocket();
            }
        },
        handleDevicesUpdated(devices) {
            this.deviceList = devices;
            this.connected_devices = devices;
            if (this.selectedDeviceId && this.isSelectedDeviceLoggedIn) {
                this.connectWebSocket();
            } else {
                this.closeWebSocket();
            }
        },
        connectWebSocket() {
            if (!this.selectedDeviceId || !this.isSelectedDeviceLoggedIn) {
                this.closeWebSocket();
                return;
            }
            const wsURL = this.constructWebSocketURL();
            if (!wsURL) return;

            if (this.app_ws && this.app_ws.url === wsURL &&
                (this.app_ws.readyState === WebSocket.OPEN || this.app_ws.readyState === WebSocket.CONNECTING)) {
                return;
            }

            this.closeWebSocket();
            this.app_ws = new WebSocket(wsURL);
            this.wsErrorNotified = false;
            this.app_ws.onopen = () => {
                this.wsErrorNotified = false;
                this.handleReloadDevice();
            };
            this.app_ws.onerror = () => {
                if (this.isSelectedDeviceLoggedIn && !this.wsErrorNotified) {
                    this.wsErrorNotified = true;
                    console.warn('WebSocket connection failed');
                }
            };
            this.app_ws.onmessage = (evt) => {
                const message = JSON.parse(evt.data);
                switch (message.code) {
                    case 'LOGIN_SUCCESS':
                        window.showSuccessInfo(message.message);
                        this.handleReloadDevice();
                        break;
                    case 'LIST_DEVICES':
                        this.connected_devices = message.result;
                        break;
                    case 'LOGOUT_COMPLETE':
                        window.showSuccessInfo(message.message || 'Logout complete');
                        this.handleReloadDevice();
                        break;
                    case 'DEVICE_REMOVED': {
                        const removedId = message.result?.device_id;
                        const devices = message.result?.devices;
                        window.showSuccessInfo(message.message || 'Device removed');
                        if (Array.isArray(devices)) {
                            this.deviceList = devices;
                            this.connected_devices = devices;
                            if (removedId && this.selectedDeviceId === removedId) {
                                this.selectedDeviceId = '';
                                this.applyDeviceHeader('');
                            }
                            if (!this.selectedDeviceId && this.deviceList.length > 0) {
                                const first = this.deviceList[0].id || this.deviceList[0].device;
                                this.handleDeviceSelected(first);
                            }
                        } else {
                            this.handleReloadDevice();
                        }
                        break;
                    }
                    default:
                        console.log(message);
                }
            };
        },
    },
    mounted() {
        this.loadTheme();
        if (localStorage.getItem(window.API_KEY_STORAGE || 'gowa_api_key')) {
            window.http.get('/me').then((res) => {
                this.authProfile = res.data?.results || null;
                this.fetchDevicesBootstrap();
            }).catch(() => {});
        }
        setTimeout(() => {
            document.getElementById('app').style.display = 'block';
            document.getElementById('splash-screen')?.classList.add('fade-out');
        }, 500);
    },
    template: `
    <div class="gowa-shell">
        <div class="gowa-sidebar-backdrop" :class="{ open: sidebarOpen }" @click="closeSidebar"></div>
        <app-sidebar :open="sidebarOpen" @close="closeSidebar"></app-sidebar>
        <div class="gowa-main">
            <app-topbar @toggle-sidebar="toggleSidebar"></app-topbar>
            <main class="gowa-content">
                <router-view></router-view>
            </main>
        </div>
        <app-toast></app-toast>
    </div>
    `,
};
