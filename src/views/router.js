import DashboardPage from '../pages/DashboardPage.js';
import DevicesPage from '../pages/DevicesPage.js';
import MessagesPage from '../pages/MessagesPage.js';
import MessageToolsPage from '../pages/MessageToolsPage.js';
import ChatsPage from '../pages/ChatsPage.js';
import GroupsPage from '../pages/GroupsPage.js';
import AccountPage from '../pages/AccountPage.js';
import NewsletterPage from '../pages/NewsletterPage.js';
import SettingsPage from '../pages/SettingsPage.js';
import ApiKeysPage from '../pages/ApiKeysPage.js';
import AdminPage from '../pages/AdminPage.js';
import DeveloperPage from '../pages/DeveloperPage.js';

export function createAppRouter(basePath) {
    const routes = [
        { path: '/', redirect: '/dashboard' },
        { path: '/dashboard', component: DashboardPage, meta: { title: 'Dashboard' } },
        { path: '/devices', component: DevicesPage, meta: { title: 'Devices' } },
        { path: '/messages', component: MessagesPage, meta: { title: 'Messages' } },
        { path: '/message-tools', component: MessageToolsPage, meta: { title: 'Message tools' } },
        { path: '/chats', component: ChatsPage, meta: { title: 'Chats' } },
        { path: '/groups', component: GroupsPage, meta: { title: 'Groups' } },
        { path: '/account', component: AccountPage, meta: { title: 'Account' } },
        { path: '/newsletter', component: NewsletterPage, meta: { title: 'Newsletter' } },
        { path: '/settings', component: SettingsPage, meta: { title: 'Settings' } },
        { path: '/api-keys', component: ApiKeysPage, meta: { title: 'API Keys' } },
        { path: '/admin', component: AdminPage, meta: { title: 'Admin' } },
        { path: '/developer', component: DeveloperPage, meta: { title: 'Developer' } },
    ];

    return VueRouter.createRouter({
        history: VueRouter.createWebHashHistory(basePath),
        routes,
    });
}
