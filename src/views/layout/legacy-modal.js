let backdropEl = null;
let openCount = 0;

function ensureBackdrop() {
    if (backdropEl) return backdropEl;
    backdropEl = document.createElement('div');
    backdropEl.id = 'gowa-legacy-modal-backdrop';
    backdropEl.className = 'gowa-modal-backdrop gowa-legacy-modal-backdrop';
    backdropEl.addEventListener('click', (event) => {
        if (event.target === backdropEl) {
            hideTopModal();
        }
    });
    document.body.appendChild(backdropEl);
    return backdropEl;
}

function hideTopModal() {
    const modals = document.querySelectorAll('.ui.modal.gowa-legacy-modal-open');
    if (!modals.length) {
        if (backdropEl) backdropEl.style.display = 'none';
        openCount = 0;
        document.body.style.overflow = '';
        return;
    }
    const modal = modals[modals.length - 1];
    modal.classList.remove('gowa-legacy-modal-open', 'gowa-legacy-modal', 'visible', 'active');
    modal.style.display = 'none';
    openCount = Math.max(0, openCount - 1);
    if (openCount === 0) {
        if (backdropEl) backdropEl.style.display = 'none';
        document.body.style.overflow = '';
    }
}

function showLegacyModal(modalEl, settings = {}) {
    if (!modalEl) return;
    const backdrop = ensureBackdrop();
    backdrop.appendChild(modalEl);
    modalEl.classList.add('gowa-legacy-modal-open', 'gowa-legacy-modal', 'visible', 'active');
    modalEl.style.display = 'flex';
    backdrop.style.display = 'flex';
    document.body.style.overflow = 'hidden';
    openCount += 1;

    modalEl.querySelectorAll('.close.icon, .cancel.button, .ui.cancel.button').forEach((btn) => {
        btn.onclick = (e) => {
            e.preventDefault();
            hideLegacyModal(modalEl);
            settings.onDeny?.call(modalEl);
            settings.onHidden?.call(modalEl);
        };
    });

    const approveBtn = modalEl.querySelector('.ui.approve.button, .approve.button');
    if (approveBtn && settings.onApprove) {
        approveBtn.onclick = (e) => {
            e.preventDefault();
            const result = settings.onApprove.call(modalEl);
            if (result !== false) {
                hideLegacyModal(modalEl);
            }
        };
    }

    settings.onShow?.call(modalEl);
}

function hideLegacyModal(modalEl) {
    if (!modalEl) return;
    modalEl.classList.remove('gowa-legacy-modal-open', 'gowa-legacy-modal', 'visible', 'active');
    modalEl.style.display = 'none';
    openCount = Math.max(0, openCount - 1);
    if (openCount === 0) {
        if (backdropEl) backdropEl.style.display = 'none';
        document.body.style.overflow = '';
    }
}

export function installLegacyModalBridge() {
    if (!window.$ || window.__GOWA_LEGACY_MODAL__) return;
    window.__GOWA_LEGACY_MODAL__ = true;

    const $ = window.$;
    const original = $.fn.modal;

    $.fn.modal = function modalBridge(arg, ...rest) {
        if (typeof arg === 'object' && arg !== null) {
            this.data('gowaModalSettings', arg);
            return this;
        }

        if (arg === 'show') {
            return this.each(function showEach() {
                showLegacyModal(this, $(this).data('gowaModalSettings') || {});
            });
        }

        if (arg === 'hide') {
            return this.each(function hideEach() {
                const settings = $(this).data('gowaModalSettings') || {};
                hideLegacyModal(this);
                settings.onHidden?.call(this);
            });
        }

        if (arg === 'setting' || arg === 'destroy' || arg === 'refresh') {
            return original.call(this, arg, ...rest);
        }

        if (arg === undefined) {
            return original.call(this);
        }

        return original.call(this, arg, ...rest);
    };
}
