import AppShell from './layout/AppShell.js';
import { createAppRouter } from './router.js';
import { installLegacyModalBridge } from './layout/legacy-modal.js';

import ApiKeyConnect from './components/ApiKeyConnect.js';
import AppLogin from './components/AppLogin.js';
import AppLoginWithCode from './components/AppLoginWithCode.js';
import AppLogout from './components/AppLogout.js';
import AppReconnect from './components/AppReconnect.js';
import SendMessage from './components/SendMessage.js';
import SendImage from './components/SendImage.js';
import SendFile from './components/SendFile.js';
import SendVideo from './components/SendVideo.js';
import SendSticker from './components/SendSticker.js';
import SendLink from './components/SendLink.js';
import SendContact from './components/SendContact.js';
import SendLocation from './components/SendLocation.js';
import SendAudio from './components/SendAudio.js';
import SendPoll from './components/SendPoll.js';
import SendPollVote from './components/SendPollVote.js';
import SendPtv from './components/SendPtv.js';
import SendButtons from './components/SendButtons.js';
import SendList from './components/SendList.js';
import SendPresence from './components/SendPresence.js';
import SendChatPresence from './components/SendChatPresence.js';
import MessageDelete from './components/MessageDelete.js';
import MessageUpdate from './components/MessageUpdate.js';
import MessageReact from './components/MessageReact.js';
import MessageRevoke from './components/MessageRevoke.js';
import MessageRead from './components/MessageRead.js';
import GroupList from './components/GroupList.js';
import GroupCreate from './components/GroupCreate.js';
import GroupJoinWithLink from './components/GroupJoinWithLink.js';
import GroupInfoFromLink from './components/GroupInfoFromLink.js';
import GroupAddParticipants from './components/GroupManageParticipants.js';
import GroupSetPhoto from './components/GroupSetPhoto.js';
import GroupSetName from './components/GroupSetName.js';
import GroupSetLocked from './components/GroupSetLocked.js';
import GroupSetAnnounce from './components/GroupSetAnnounce.js';
import GroupSetTopic from './components/GroupSetTopic.js';
import GroupGetInviteLink from './components/GroupGetInviteLink.js';
import GroupInfo from './components/GroupInfo.js';
import NewsletterList from './components/NewsletterList.js';
import AccountAvatar from './components/AccountAvatar.js';
import AccountChangeAvatar from './components/AccountChangeAvatar.js';
import AccountChangePushName from './components/AccountChangePushName.js';
import AccountUserInfo from './components/AccountUserInfo.js';
import AccountPrivacy from './components/AccountPrivacy.js';
import AccountContact from './components/AccountContact.js';
import AccountUserCheck from './components/AccountUserCheck.js';
import AccountBusinessProfile from './components/AccountBusinessProfile.js';
import ChatPinManager from './components/ChatPinManager.js';
import ChatDisappearingManager from './components/ChatDisappearingManager.js';
import ChatList from './components/ChatList.js';
import ChatMessages from './components/ChatMessages.js';
import DeviceManager from './components/DeviceManager.js';
import AuthPanel from './components/AuthPanel.js';
import DeviceSettings from './components/DeviceSettings.js';
import SessionKeyManager from './components/SessionKeyManager.js';

const GLOBAL_COMPONENTS = [
    AppShell,
    ApiKeyConnect,
    AppLogin, AppLoginWithCode, AppLogout, AppReconnect,
    SendMessage, SendImage, SendFile, SendVideo, SendSticker, SendLink, SendContact, SendLocation, SendAudio,
    SendPoll, SendPollVote, SendPtv, SendButtons, SendList, SendPresence, SendChatPresence,
    MessageDelete, MessageUpdate, MessageReact, MessageRevoke, MessageRead,
    GroupList, GroupCreate, GroupJoinWithLink, GroupInfoFromLink, GroupAddParticipants,
    GroupSetPhoto, GroupSetName, GroupSetLocked, GroupSetAnnounce, GroupSetTopic, GroupGetInviteLink, GroupInfo,
    NewsletterList,
    AccountAvatar, AccountUserInfo, AccountPrivacy, AccountChangeAvatar, AccountContact,
    AccountChangePushName, AccountUserCheck, AccountBusinessProfile,
    ChatPinManager, ChatDisappearingManager, ChatList, ChatMessages,
    DeviceManager, AuthPanel, DeviceSettings, SessionKeyManager,
];

function registerGlobalComponents(app, components) {
    for (const component of components) {
        if (component?.name) {
            app.component(component.name, component);
        }
    }
}

export function mountConsoleApp(bootConfig) {
    installLegacyModalBridge();

    const router = createAppRouter(bootConfig.appBasePath || '');

    const app = Vue.createApp({
        provide() {
            return { bootConfig };
        },
        template: '<app-shell></app-shell>',
    });

    registerGlobalComponents(app, GLOBAL_COMPONENTS);
    app.use(router);
    app.mount('#app');
}
