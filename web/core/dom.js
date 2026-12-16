import { icon } from './icons.js';
export function esc(val) {
    return String(val ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}
export async function copyToClipboard(text) {
    if (!text)
        return false;
    try {
        await navigator.clipboard.writeText(text);
        return true;
    }
    catch {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        const ok = document.execCommand('copy');
        document.body.removeChild(ta);
        return ok;
    }
}
export function renderCopyButton(text, label = '复制', extraCls = '') {
    const disabled = !text ? 'disabled' : '';
    return `<button type="button" data-copy-text="${esc(text)}" data-copy-label="${esc(label)}" ${disabled} class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium ${extraCls}">${icon('copy', 'h-3.5 w-3.5')}<span>${esc(label)}</span></button>`;
}
export function bindCopyButtons(root) {
    root.querySelectorAll('[data-copy-text]').forEach((btn) => {
        if (btn.dataset.copyBound)
            return;
        btn.dataset.copyBound = '1';
        btn.addEventListener('click', async () => {
            const text = btn.dataset.copyText || '';
            if (!text)
                return;
            await copyToClipboard(text);
            const origLabel = btn.dataset.copyLabel || '复制';
            btn.style.borderColor = 'var(--status-success)';
            btn.style.color = 'var(--status-success)';
            btn.style.backgroundColor = 'var(--status-success-soft)';
            btn.innerHTML = `${icon('check', 'h-3.5 w-3.5')}<span>已复制</span>`;
            setTimeout(() => {
                btn.style.borderColor = '';
                btn.style.color = '';
                btn.style.backgroundColor = '';
                btn.innerHTML = `${icon('copy', 'h-3.5 w-3.5')}<span>${esc(origLabel)}</span>`;
            }, 1500);
        });
    });
}
export function utf8ToBase64(str) {
    const bytes = new TextEncoder().encode(String(str ?? ''));
    let bin = '';
    for (const b of bytes) {
        bin += String.fromCharCode(b);
    }
    return btoa(bin);
}
export function downloadText(filename, content, mime = 'text/plain;charset=utf-8') {
    const blob = new Blob([content], { type: mime });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
}
