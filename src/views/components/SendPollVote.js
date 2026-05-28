import FormRecipient from './generic/FormRecipient.js';

export default {
    name: 'SendPollVote',
    components: { FormRecipient },
    data() {
        return {
            phone: '',
            type: window.TYPEUSER,
            loading: false,
            poll_message_id: '',
            options: [''],
            poll_from_me: true,
            poll_sender: '',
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
            $('#modalSendPollVote').modal({ onApprove: () => false }).modal('show');
        },
        isValidForm() {
            if (!this.phone.trim() || !this.poll_message_id.trim()) return false;
            return this.options.some(o => o.trim());
        },
        async handleSubmit() {
            if (!this.isValidForm() || this.loading) return;
            try {
                const response = await this.submitApi();
                window.showSuccessInfo(response);
                $('#modalSendPollVote').modal('hide');
            } catch (err) {
                window.showErrorInfo(err);
            }
        },
        async submitApi() {
            this.loading = true;
            try {
                const payload = {
                    phone: this.phone_id,
                    poll_message_id: this.poll_message_id.trim(),
                    options: this.options.filter(o => o.trim()),
                    poll_from_me: this.poll_from_me,
                };
                if (this.poll_sender.trim()) payload.poll_sender = this.poll_sender.trim();
                if (this.duration > 0) payload.duration = this.duration;
                const response = await window.http.post('/send/poll-vote', payload);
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
            this.poll_message_id = '';
            this.options = [''];
            this.poll_from_me = true;
            this.poll_sender = '';
            this.duration = 0;
        },
    },
    template: `
    <div class="ui card" @click="openModal()" style="cursor:pointer">
        <div class="content">
            <div class="header">Vote in poll</div>
            <div class="description">Submit a vote for an existing poll message</div>
        </div>
    </div>
    <div class="ui small modal" id="modalSendPollVote">
        <i class="close icon"></i>
        <div class="header">Vote in poll</div>
        <div class="content">
            <form class="ui form">
                <FormRecipient v-model:type="type" v-model:phone="phone"/>
                <div class="field"><label>Poll message ID</label><input v-model="poll_message_id" type="text"></div>
                <div class="field"><label>Selected options</label>
                    <div v-for="(opt, i) in options" :key="i" class="ui action input" style="margin-bottom:0.5rem;">
                        <input v-model="options[i]" type="text" placeholder="Option name">
                    </div>
                    <button type="button" class="ui button" @click="options.push('')">Add option</button>
                </div>
                <div class="field"><label>Poll from me</label>
                    <div class="ui checkbox"><input type="checkbox" v-model="poll_from_me"><label>Vote in a poll sent by this device</label></div>
                </div>
                <div class="field"><label>Poll sender (optional)</label><input v-model="poll_sender" type="text" placeholder="Phone or JID"></div>
            </form>
        </div>
        <div class="actions">
            <button class="ui approve positive button" :class="{loading, disabled: !isValidForm() || loading}" @click.prevent="handleSubmit">Submit vote</button>
        </div>
    </div>
    `,
};
