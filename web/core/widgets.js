import { renderQrSvg } from './qr.js';
import { esc } from './dom.js';
import { icon } from './icons.js';
const PROTOCOL_STYLE = {
    vless: { bg: 'rgba(99, 102, 241, 0.16)', color: '#818cf8' },
    vmess: { bg: 'rgba(6, 182, 212, 0.16)', color: '#22d3ee' },
    trojan: { bg: 'rgba(244, 63, 94, 0.16)', color: '#fb7185' },
    hy2: { bg: 'rgba(245, 158, 11, 0.16)', color: '#fbbf24' },
    hysteria2: { bg: 'rgba(245, 158, 11, 0.16)', color: '#fbbf24' },
    hysteria: { bg: 'rgba(245, 158, 11, 0.16)', color: '#fbbf24' },
    tuic: { bg: 'rgba(168, 85, 247, 0.16)', color: '#c084fc' },
    ss: { bg: 'rgba(16, 185, 129, 0.16)', color: '#34d399' },
    ssr: { bg: 'rgba(16, 185, 129, 0.16)', color: '#34d399' },
    wireguard: { bg: 'rgba(59, 130, 246, 0.16)', color: '#60a5fa' },
    snell: { bg: 'rgba(59, 130, 246, 0.16)', color: '#60a5fa' },
    anytls: { bg: 'rgba(59, 130, 246, 0.16)', color: '#60a5fa' },
};
export function renderProtocolBadge(type) {
    const key = (type || 'unknown').toLowerCase();
    const style = PROTOCOL_STYLE[key] || {
        bg: 'var(--bg-elevated)',
        color: 'var(--text-secondary)',
    };
    return `<span class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-semibold uppercase tracking-wider" style="background-color: ${style.bg}; color: ${style.color};">${esc(type || 'unknown')}</span>`;
}
export function formatBytes(bytes) {
    if (!bytes || bytes <= 0)
        return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
    return `${(bytes / Math.pow(1024, i)).toFixed(i >= 2 ? 2 : 0)} ${units[i]}`;
}
export function parseSubInfoHeader(header) {
    if (!header)
        return null;
    const out = { upload: 0, download: 0, total: 0, expire: 0, has_data: false };
    for (const part of header.split(';')) {
        const [k, v] = part.split('=').map((s) => s.trim());
        const num = Number(v);
        if (!k || Number.isNaN(num))
            continue;
        if (k === 'upload') {
            out.upload = num;
            out.has_data = true;
        }
        else if (k === 'download') {
            out.download = num;
            out.has_data = true;
        }
        else if (k === 'total') {
            out.total = num;
            out.has_data = true;
        }
        else if (k === 'expire') {
            out.expire = num;
            out.has_data = true;
        }
    }
    return out.has_data ? out : null;
}
function formatExpireDate(unixSec) {
    const d = new Date(unixSec * 1000);
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
}
export function renderTrafficBar(info) {
    if (!info || !info.has_data)
        return '';
    const used = (info.upload || 0) + (info.download || 0);
    const total = info.total || 0;
    const pct = total > 0 ? Math.min(100, Math.round((used / total) * 100)) : 0;
    let barColor = 'var(--status-success)';
    if (pct >= 90)
        barColor = 'var(--status-danger-solid)';
    else if (pct >= 70)
        barColor = 'var(--status-warning)';
    let expireLabel = '长期有效';
    let expireColor = 'var(--text-secondary)';
    if (info.expire && info.expire > 0) {
        const dateStr = formatExpireDate(info.expire);
        const diffDays = Math.ceil((info.expire * 1000 - Date.now()) / 86400000);
        if (diffDays <= 0) {
            expireLabel = `已到期 (${dateStr})`;
            expireColor = 'var(--status-danger)';
        }
        else if (diffDays <= 7) {
            expireLabel = `到期 ${dateStr} · 剩余 ${diffDays} 天`;
            expireColor = 'var(--status-warning)';
        }
        else {
            expireLabel = `到期 ${dateStr} · 剩余 ${diffDays} 天`;
        }
    }
    const usageText = total > 0
        ? `${formatBytes(used)} / ${formatBytes(total)} (${pct}%)`
        : used > 0
            ? `已用 ${formatBytes(used)}`
            : '未上报流量';
    return `
    <div class="space-y-1.5">
      <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-xs tabular-nums" style="color: var(--text-secondary);">
        <span>${esc(usageText)}</span>
        <span style="color: ${expireColor};">${esc(expireLabel)}</span>
      </div>
      ${total > 0 ? `<div class="h-1.5 w-full overflow-hidden rounded-full" style="background-color: var(--border-subtle);">
        <div class="h-full rounded-full transition-all duration-300" style="width: ${pct}%; background-color: ${barColor};"></div>
      </div>` : ''}
    </div>
  `;
}
export function renderEmptyState(opts) {
    return `
    <div class="flex flex-col items-center justify-center rounded-[14px] border border-dashed px-6 py-12 text-center"
      style="border-color: var(--border-strong); background-color: var(--bg-surface);">
      <div class="mb-3 flex h-10 w-10 items-center justify-center rounded-xl"
        style="background-color: var(--bg-elevated); color: var(--text-secondary);">${opts.iconHtml}</div>
      <div class="text-sm font-semibold" style="color: var(--text-primary);">${esc(opts.title)}</div>
      <p class="mt-1 max-w-md text-xs leading-relaxed" style="color: var(--text-secondary);">${esc(opts.description)}</p>
      ${opts.actionsHtml ? `<div class="mt-4 flex flex-wrap gap-2">${opts.actionsHtml}</div>` : ''}
    </div>
  `;
}
export function renderSkeletonGrid(count = 4) {
    const cards = Array.from({ length: count })
        .map(() => `
      <div class="card-surface animate-pulse space-y-3 p-5">
        <div class="flex items-center justify-between">
          <div class="h-4 w-36 rounded" style="background-color: var(--bg-elevated);"></div>
          <div class="h-5 w-16 rounded-md" style="background-color: var(--bg-elevated);"></div>
        </div>
        <div class="h-3 w-3/4 rounded" style="background-color: var(--bg-elevated);"></div>
        <div class="h-2 w-full rounded" style="background-color: var(--bg-elevated);"></div>
      </div>`)
        .join('');
    return `<div class="grid gap-4 md:grid-cols-2">${cards}</div>`;
}
export function renderStatelessGuard(moduleName) {
    return `
    <div class="card-surface mx-auto max-w-2xl p-6 sm:p-8" style="border-color: var(--border-strong);">
      <div class="flex items-start gap-4">
        <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl"
          style="background-color: var(--status-warning-soft); color: var(--status-warning);">
          ${icon('lock', 'h-5 w-5')}
        </div>
        <div class="min-w-0 flex-1 space-y-3">
          <div>
            <h2 class="text-[15px] font-semibold" style="color: var(--text-primary);">
              「${esc(moduleName)}」仅在完整模式（full）下可用
            </h2>
            <p class="mt-1 text-xs leading-relaxed" style="color: var(--text-secondary);">
              当前后端运行在无状态模式（stateless），不提供持久化存储与管理接口。请使用
              <code class="rounded px-1.5 py-0.5 text-[11px]" style="background-color: var(--bg-elevated);">-mode full</code>
              启动服务端以解锁持久化管理，或直接使用无状态「快速转换」。
            </p>
          </div>
          <button type="button" data-go-converter class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
            ${icon('convert', 'h-3.5 w-3.5')}
            <span>前往快速转换</span>
          </button>
        </div>
      </div>
    </div>
  `;
}
export async function renderQrCodeInto(container, value, size = 180, caption) {
    if (!value) {
        container.innerHTML = '';
        return;
    }
    try {
        const svg = renderQrSvg(value, size);
        if (!svg) {
            container.innerHTML = '';
            return;
        }
        container.innerHTML = `
      <div class="flex flex-col items-center gap-2">
        <div class="rounded-xl border border-slate-200 bg-white p-3" style="width: ${size + 24}px; height: ${size + 24}px;">
          ${svg}
        </div>
        ${caption ? `<span class="text-xs" style="color: var(--text-secondary);">${esc(caption)}</span>` : ''}
      </div>
    `;
    }
    catch {
        container.innerHTML = '';
    }
}
