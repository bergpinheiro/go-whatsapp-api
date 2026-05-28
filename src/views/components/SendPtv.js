import FormRecipient from './generic/FormRecipient.js';

export default {
    name: 'SendPtv',
    props: { maxVideoSize: { type: String, default: '' } },
    components: { FormRecipient },
    data() {
        return {
            phone: '',
            type: window.TYPEUSER,
            caption: '',
            video_url: '',
            loading: false,
            duration: 0,
        };
    },
    computed: {
        phone_id() {
            return this.phone + this.type;
        },
    },
    methods: {
        openModal() {
            $('#modalSendPtv').modal({ onApprove: () => false }).modal('show');
        },
        isValidForm() {
            return !!this.phone.trim();
        },
        async handleSubmit() {
            if (!this.isValidForm() || this.loading) return;
            try {
                const response = await this.submitApi();
                window.showSuccessInfo(response);
                $('#modalSendPtv').modal('hide');
            } catch (err) {
                window.showErrorInfo(err);
            }
        },
        async submitApi() {
            this.loading = true;
            try {
                const form = new FormData();
                form.append('phone', this.phone_id);
                if (this.caption.trim()) form.append('caption', this.caption.trim());
                if (this.duration > 0) form.append('duration', String(this.duration));
                const fileInput = document.getElementById('ptvVideoInput');
                if (fileInput?.files?.[0]) {
                    form.append('video', fileInput.files[0]);
                } else if (this.video_url.trim()) {
                    form.append('video_url', this.video_url.trim());
                } else {
                    throw new Error('Provide a video file or video URL');
                }
                const response = await window.http.post('/send/ptv', form);
                this.handleReset();
                return response.data.message;
            } catch (error) {
                throw new Error(error.response?.data?.message || error.message);
            } finally {
                this.loading = false;
            }
        },
        handleReset() {
            this.phone = '';
            this.caption = '';
            this.video_url = '';
            this.duration = 0;
            const fileInput = document.getElementById('ptvVideoInput');
            if (fileInput) fileInput.value = '';
        },
    },
    template: `
    <div class="ui card" @click="openModal()" style="cursor:pointer">
        <div class="content">
            <div class="header">Send PTV</div>
            <div class="description">Send a round video note</div>
        </div>
    </div>
    <div class="ui small modal" id="modalSendPtv">
        <i class="close icon"></i>
        <div class="header">Send PTV</div>
        <div class="content">
            <form class="ui form">
                <FormRecipient v-model:type="type" v-model:phone="phone"/>
                <div class="field"><label>Caption</label><input v-model="caption" type="text"></div>
                <div class="field"><label>Video file</label><input id="ptvVideoInput" type="file" accept="video/*"></div>
                <div class="field"><label>Or video URL</label><input v-model="video_url" type="url" placeholder="https://..."></div>
                <div class="ui message" v-if="maxVideoSize">Max video size: {{ maxVideoSize }}</div>
            </form>
        </div>
        <div class="actions">
            <button class="ui approve positive button" :class="{loading, disabled: !isValidForm() || loading}" @click.prevent="handleSubmit">Send</button>
        </div>
    </div>
    `,
};
