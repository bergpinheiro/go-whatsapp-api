export default {
    name: 'GowaModal',
    props: {
        modelValue: { type: Boolean, default: false },
        title: { type: String, default: '' },
        size: { type: String, default: 'md' },
    },
    emits: ['update:modelValue', 'close'],
    watch: {
        modelValue(open) {
            document.body.style.overflow = open ? 'hidden' : '';
        },
    },
    beforeUnmount() {
        document.body.style.overflow = '';
    },
    methods: {
        close() {
            this.$emit('update:modelValue', false);
            this.$emit('close');
        },
    },
    template: `
    <Teleport to="body">
        <div v-if="modelValue" class="gowa-modal-backdrop" @click.self="close">
            <div class="gowa-modal" :class="'gowa-modal-' + size" role="dialog" aria-modal="true">
                <header class="gowa-modal-header">
                    <h3>{{ title }}</h3>
                    <button type="button" class="gowa-btn gowa-btn-icon" aria-label="Close" @click="close">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
                    </button>
                </header>
                <div class="gowa-modal-body"><slot></slot></div>
                <footer v-if="$slots.footer" class="gowa-modal-footer"><slot name="footer"></slot></footer>
            </div>
        </div>
    </Teleport>
    `,
};
