import FormRecipient from './generic/FormRecipient.js';

export default {
    name: 'SendList',
    components: { FormRecipient },
    data() {
        return {
            phone: '',
            type: window.TYPEUSER,
            title: '',
            description: '',
            footer: '',
            button_text: 'View options',
            sections: [{
                title: 'Section 1',
                rows: [{ id: 'row_1', title: 'Item 1', description: '' }],
            }],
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
            $('#modalSendList').modal({ onApprove: () => false }).modal('show');
        },
        isValidForm() {
            if (!this.phone.trim() || !this.title.trim() || !this.button_text.trim()) return false;
            return this.sections.some(s => s.rows.some(r => r.id.trim() && r.title.trim()));
        },
        addRow(sectionIndex) {
            this.sections[sectionIndex].rows.push({ id: '', title: '', description: '' });
        },
        async handleSubmit() {
            if (!this.isValidForm() || this.loading) return;
            try {
                const response = await this.submitApi();
                window.showSuccessInfo(response);
                $('#modalSendList').modal('hide');
            } catch (err) {
                window.showErrorInfo(err);
            }
        },
        async submitApi() {
            this.loading = true;
            try {
                const payload = {
                    phone: this.phone_id,
                    title: this.title.trim(),
                    button_text: this.button_text.trim(),
                    sections: this.sections,
                };
                if (this.description.trim()) payload.description = this.description.trim();
                if (this.footer.trim()) payload.footer = this.footer.trim();
                const response = await window.http.post('/send/list', payload);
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
            this.title = '';
            this.description = '';
            this.footer = '';
            this.button_text = 'View options';
            this.sections = [{ title: 'Section 1', rows: [{ id: 'row_1', title: 'Item 1', description: '' }] }];
        },
    },
    template: `
    <div class="ui card" @click="openModal()" style="cursor:pointer">
        <div class="content">
            <div class="header">Send list</div>
            <div class="description">Interactive list picker (Business accounts)</div>
        </div>
    </div>
    <div class="ui small modal" id="modalSendList">
        <i class="close icon"></i>
        <div class="header">Send list</div>
        <div class="content">
            <form class="ui form">
                <FormRecipient v-model:type="type" v-model:phone="phone"/>
                <div class="field"><label>Title</label><input v-model="title" type="text"></div>
                <div class="field"><label>Description</label><input v-model="description" type="text"></div>
                <div class="field"><label>Button text</label><input v-model="button_text" type="text"></div>
                <div class="field"><label>Footer</label><input v-model="footer" type="text"></div>
                <div class="field" v-for="(section, si) in sections" :key="si">
                    <label>Section {{ si + 1 }}</label>
                    <input v-model="section.title" type="text" placeholder="Section title" style="margin-bottom:0.5rem;">
                    <div v-for="(row, ri) in section.rows" :key="ri" class="three fields" style="margin-bottom:0.5rem;">
                        <div class="field"><input v-model="row.id" placeholder="Row ID"></div>
                        <div class="field"><input v-model="row.title" placeholder="Title"></div>
                        <div class="field"><input v-model="row.description" placeholder="Description"></div>
                    </div>
                    <button type="button" class="ui button" @click="addRow(si)">Add row</button>
                </div>
            </form>
        </div>
        <div class="actions">
            <button class="ui approve positive button" :class="{loading, disabled: !isValidForm() || loading}" @click.prevent="handleSubmit">Send</button>
        </div>
    </div>
    `,
};
