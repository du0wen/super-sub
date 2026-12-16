import { esc } from './dom.js';
import { icon } from './icons.js';
let toastTimer = null;
export function showToast(msg, isErr = false) {
    let el = document.getElementById('app-toast');
    if (!el) {
        el = document.createElement('div');
        el.id = 'app-toast';
        document.body.appendChild(el);
    }
    el.className = 'fixed bottom-5 right-5 z-[70] inline-flex items-center gap-2 rounded-[18px] border px-4 py-2.5 text-xs font-medium';
    el.style.boxShadow = 'var(--shadow-overlay)';
    el.style.backdropFilter = 'blur(8px)';
    el.style.backgroundColor = isErr
        ? 'var(--status-danger-soft)'
        : 'var(--status-success-soft)';
    el.style.borderColor = isErr
        ? 'rgba(244, 63, 94, 0.35)'
        : 'rgba(16, 185, 129, 0.35)';
    el.style.color = isErr ? 'var(--status-danger)' : 'var(--status-success)';
    el.innerHTML = `${icon(isErr ? 'alert' : 'check', 'h-4 w-4')}<span>${esc(msg)}</span>`;
    el.style.display = 'inline-flex';
    el.onclick = isErr ? () => { el.style.display = 'none'; } : null;
    el.style.cursor = isErr ? 'pointer' : '';
    if (toastTimer)
        clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
        if (el)
            el.style.display = 'none';
    }, isErr ? 5000 : 3000);
}
export function openDrawer(opts) {
    const backdrop = document.createElement('div');
    backdrop.className = 'fixed inset-0 z-50 flex justify-end';
    backdrop.style.backgroundColor = 'rgba(9, 13, 22, 0.60)';
    backdrop.setAttribute('role', 'dialog');
    backdrop.setAttribute('aria-modal', 'true');
    const widthClass = opts.widthClass || 'max-w-[640px]';
    backdrop.innerHTML = `
    <div class="drawer-enter flex h-full w-full flex-col border-l ${widthClass}"
      style="background-color: var(--bg-surface); border-color: var(--border-subtle); box-shadow: var(--shadow-overlay);">
      <div class="flex h-14 shrink-0 items-center justify-between border-b px-5 sm:px-6" style="border-color: var(--border-subtle);">
        <div class="min-w-0">
          <h2 class="truncate text-[15px] font-semibold" style="color: var(--text-primary);">${esc(opts.title)}</h2>
          ${opts.subtitle ? `<p class="truncate text-xs" style="color: var(--text-secondary);">${esc(opts.subtitle)}</p>` : ''}
        </div>
        <button type="button" data-close-overlay aria-label="关闭抽屉" class="icon-btn focus-ring">
          ${icon('x', 'h-4 w-4')}
        </button>
      </div>
      <div data-drawer-body class="flex-1 overflow-y-auto p-5 sm:p-6">${opts.bodyHtml || ''}</div>
      <div data-drawer-footer class="flex shrink-0 items-center justify-end gap-2.5 border-t px-5 py-3.5 sm:px-6 ${opts.footerHtml ? '' : 'hidden'}"
        style="background-color: var(--bg-surface); border-color: var(--border-subtle);">${opts.footerHtml || ''}</div>
    </div>
  `;
    const close = () => {
        window.removeEventListener('keydown', onKey);
        backdrop.remove();
    };
    const onKey = (e) => {
        if (e.key === 'Escape')
            close();
    };
    window.addEventListener('keydown', onKey);
    backdrop.addEventListener('click', (e) => {
        if (e.target === backdrop)
            close();
    });
    const panel = backdrop.firstElementChild;
    panel.addEventListener('click', (e) => e.stopPropagation());
    panel.querySelector('[data-close-overlay]')?.addEventListener('click', close);
    document.body.appendChild(backdrop);
    const bodyEl = panel.querySelector('[data-drawer-body]');
    const footerEl = panel.querySelector('[data-drawer-footer]');
    if (opts.onMount) {
        if (!opts.footerHtml)
            footerEl.classList.remove('hidden');
        opts.onMount(bodyEl, footerEl, close);
    }
    return close;
}
export function openModal(opts) {
    const backdrop = document.createElement('div');
    backdrop.className = 'fixed inset-0 z-50 flex items-start justify-center px-4';
    backdrop.style.backgroundColor = 'rgba(9, 13, 22, 0.65)';
    backdrop.style.paddingTop = 'min(10vh, 80px)';
    backdrop.style.paddingBottom = '24px';
    backdrop.setAttribute('role', 'dialog');
    backdrop.setAttribute('aria-modal', 'true');
    const maxWidth = opts.maxWidth || 'max-w-2xl';
    backdrop.innerHTML = `
    <div class="modal-enter flex w-full flex-col rounded-[18px] border ${maxWidth}"
      style="background-color: var(--bg-surface); border-color: var(--border-subtle); box-shadow: var(--shadow-overlay); max-height: calc(100vh - min(10vh, 80px) - 24px);">
      <div class="flex items-center justify-between border-b px-5 py-3.5" style="border-color: var(--border-subtle);">
        <h3 class="text-[15px] font-semibold" style="color: var(--text-primary);">${esc(opts.title)}</h3>
        <button type="button" data-close-overlay aria-label="关闭弹窗" class="icon-btn focus-ring">
          ${icon('x', 'h-4 w-4')}
        </button>
      </div>
      <div data-modal-body class="overflow-y-auto p-5">${opts.bodyHtml || ''}</div>
    </div>
  `;
    const close = () => {
        window.removeEventListener('keydown', onKey);
        backdrop.remove();
    };
    const onKey = (e) => {
        if (e.key === 'Escape')
            close();
    };
    window.addEventListener('keydown', onKey);
    backdrop.addEventListener('click', (e) => {
        if (e.target === backdrop)
            close();
    });
    const panel = backdrop.firstElementChild;
    panel.addEventListener('click', (e) => e.stopPropagation());
    panel.querySelector('[data-close-overlay]')?.addEventListener('click', close);
    document.body.appendChild(backdrop);
    const bodyEl = panel.querySelector('[data-modal-body]');
    opts.onMount?.(bodyEl, close);
    return close;
}
export function openConfirm(opts) {
    openModal({
        title: opts.title,
        maxWidth: 'max-w-md',
        bodyHtml: `
      <div class="space-y-4">
        <div class="flex items-start gap-3 rounded-xl border p-3.5 text-sm"
          style="background-color: var(--status-danger-soft); border-color: rgba(244, 63, 94, 0.28); color: var(--text-primary);">
          <span style="color: var(--status-danger);" class="mt-0.5 shrink-0">${icon('alert', 'h-4 w-4')}</span>
          <p class="leading-relaxed">${esc(opts.description)}</p>
        </div>
        <div class="flex justify-end gap-2.5 pt-1">
          <button type="button" data-confirm-cancel class="btn-secondary focus-ring h-9 px-4 text-xs font-medium">取消</button>
          <button type="button" data-confirm-ok class="focus-ring h-9 rounded-[10px] px-4 text-xs font-medium text-white transition disabled:opacity-60"
            style="background-color: var(--status-danger-solid);">${esc(opts.confirmText || '确认删除')}</button>
        </div>
      </div>
    `,
        onMount: (body, close) => {
            const cancelBtn = body.querySelector('[data-confirm-cancel]');
            const okBtn = body.querySelector('[data-confirm-ok]');
            cancelBtn.focus();
            cancelBtn.addEventListener('click', close);
            okBtn.addEventListener('click', async () => {
                okBtn.disabled = true;
                okBtn.textContent = '处理中...';
                try {
                    await opts.onConfirm();
                    close();
                }
                catch {
                    okBtn.disabled = false;
                    okBtn.textContent = opts.confirmText || '确认删除';
                }
            });
        },
    });
}
