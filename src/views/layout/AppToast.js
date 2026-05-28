export default {
    name: 'AppToast',
    data() {
        return { toasts: [] };
    },
    mounted() {
        window.__toastHost = this;
    },
    beforeUnmount() {
        if (window.__toastHost === this) {
            window.__toastHost = null;
        }
    },
    methods: {
        push(type, title, message) {
            const id = Date.now() + Math.random();
            this.toasts.push({ id, type, title, message });
            setTimeout(() => this.remove(id), 4500);
        },
        remove(id) {
            this.toasts = this.toasts.filter(t => t.id !== id);
        },
    },
    template: `
    <div class="gowa-toast-host" aria-live="polite">
        <div v-for="t in toasts" :key="t.id" class="gowa-toast" :class="t.type">
            <div class="gowa-toast-title">{{ t.title }}</div>
            <div>{{ t.message }}</div>
        </div>
    </div>
    `,
};
