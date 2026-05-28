import FormRecipient from './generic/FormRecipient.js';

export default {
    name: 'SendButtons',
    components: { FormRecipient },
    data() {
        return {
            phone: '',
            type: window.TYPEUSER,
            text: '',
            footer: '',
            header: '',
            buttons: [{ id: 'btn_1', text: 'Option 1' }],
            loading: false,
        };
    },
    computed: {
        phone_id() {
            return this.phone + this.type;
        },
    },
    methods: {
        openModal() {
            $('#modalSendButtons').modal({ onApprove: () => false }).modal('show');
        },
        isValidForm() {
            if (!this.phone.trim() || !this.text.trim()) return false;
            return this.buttons.length > 0 && this.buttons.every(b => b.id.trim() && b.text.trim());
        },
        addButton() {
            if (this.buttons.length >= 3) return;
            this.buttons.push({ id: `btn_${this.buttons.length + 1}`, text: '' });
        },
        async handleSubmit() {
            if (!this.isValidForm() || this.loading) return;
            try {
                const response = await this.submitApi();
                window.showSuccessInfo(response);
                $('#modalSendButtons').modal('hide');
            } catch (err) {
                window.showErrorInfo(err);
            }
        },
        async submitApi() {
            this.loading = true;
            try {
                const payload = {
                    phone: this.phone_id,
                    text: this.text.trim(),
                    buttons: this.buttons,
                };
                if (this.footer.trim()) payload.footer = this.footer.trim();
                if (this.header.trim()) payload.header = this.header.trim();
                const response = await window.http.post('/send/buttons', payload);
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
            this.text = '';
            this.footer = '';
            this.header = '';
            this.buttons = [{ id: 'btn_1', text: 'Option 1' }];
        },
    },
    template: `
    <div class="ui card" @click="openModal()" style="cursor:pointer">
        <div class="content">
            <div class="header">Send buttons</div>
            <div class="description">Interactive reply buttons (Business accounts)</div>
        </div>
    </div>
    <div class="ui small modal" id="modalSendButtons">
        <i class="close icon"></i>
        <div class="header">Send buttons</div>
        <div class="content">
            <form class="ui form">
                <FormRecipient v-model:type="type" v-model:phone="phone"/>
                <div class="field"><label>Text</label><textarea v-model="text"></textarea></div>
                <div class="field"><label>Header</label><input v-model="header" type="text"></div>
                <div class="field"><label>Footer</label><input v-model="footer" type="text"></div>
                <div class="field" v-for="(btn, i) in buttons" :key="i">
                    <label>Button {{ i + 1 }}</label>
                    <div class="two fields">
                        <div class="field"><input v-model="btn.id" placeholder="ID"></div>
                        <div class="field"><input v-model="btn.text" placeholder="Label"></div>
                    </div>
                </div>
                <button type="button" class="ui button" @click="addButton" :disabled="buttons.length >= 3">Add button</button>
            </form>
        </div>
        <div class="actions">
            <button class="ui approve positive button" :class="{loading, disabled: !isValidForm() || loading}" @click.prevent="handleSubmit">Send</button>
        </div>
    </div>
    `,
};
