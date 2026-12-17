import { absoluteEndpoint, api } from '../core/api.js';
import { copyToClipboard, esc } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { formatBytes } from '../core/widgets.js';

const TELEMETRY_CACHE_KEY = 'super_sub_telemetry_v1';
const TELEMETRY_TTL_MS = 5 * 60 * 1000;

function loadTelemetryCache() {
    try {
        const raw = localStorage.getItem(TELEMETRY_CACHE_KEY);
        return raw ? JSON.parse(raw) : {};
    }
    catch {
        return {};
    }
}

function saveTelemetryCache(cache) {
    try {
        localStorage.setItem(TELEMETRY_CACHE_KEY, JSON.stringify(cache));
    }
    catch {
        // Ignore storage quota or private-mode errors.
    }
}

function extractShortVersion(verStr) {
    if (!verStr)
        return '—';
    const match = String(verStr).match(/v?\d+\.\d+\.\d+(?:[-.\w]+)?/);
    if (!match)
        return '—';
    return match[0].startsWith('v') ? match[0] : `v${match[0]}`;
}

function formatDateYMD(unixSec) {
    const d = new Date(unixSec * 1000);
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
}

export function mountOverviewPage(container, ctx) {
    const status = ctx.getStatus();
    const isFull = status.online && status.mode === 'full';
    let subs = [];
    let cols = [];
    let scripts = [];
    let shares = [];
    let loading = isFull;
    const telemetryCache = loadTelemetryCache();
    const fetchingIds = new Set();

    const formatShareExpiry = (exp) => {
        if (!exp)
            return { label: '永久有效', color: 'var(--status-success)' };
        const diffDays = Math.ceil((new Date(exp).getTime() - Date.now()) / 86400000);
        if (diffDays <= 0)
            return { label: '已过期', color: 'var(--status-danger)' };
        if (diffDays <= 2)
            return { label: `剩余 ${diffDays} 天`, color: 'var(--status-danger)' };
        if (diffDays <= 7)
            return { label: `剩余 ${diffDays} 天`, color: 'var(--status-warning)' };
        return { label: `剩余 ${diffDays} 天`, color: 'var(--status-success)' };
    };

    const formatSubExpiryBadge = (info) => {
        if (!info?.expire || info.expire <= 0) {
            return {
                label: '长期有效',
                title: '长期有效',
                diffDays: Number.POSITIVE_INFINITY,
                bg: 'var(--status-success-soft)',
                color: 'var(--status-success)',
            };
        }
        const dateStr = formatDateYMD(info.expire);
        const diffDays = Math.ceil((info.expire * 1000 - Date.now()) / 86400000);
        if (diffDays <= 0) {
            return {
                label: '已到期',
                title: `已到期 (${dateStr})`,
                diffDays,
                bg: 'var(--status-danger-soft)',
                color: 'var(--status-danger)',
            };
        }
        if (diffDays <= 3) {
            return {
                label: `剩余 ${diffDays} 天`,
                title: `到期 ${dateStr}`,
                diffDays,
                bg: 'var(--status-danger-soft)',
                color: 'var(--status-danger)',
            };
        }
        if (diffDays <= 7) {
            return {
                label: `剩余 ${diffDays} 天`,
                title: `到期 ${dateStr}`,
                diffDays,
                bg: 'var(--status-warning-soft)',
                color: 'var(--status-warning)',
            };
        }
        return {
            label: `剩余 ${diffDays} 天`,
            title: `到期 ${dateStr}`,
            diffDays,
            bg: 'var(--status-success-soft)',
            color: 'var(--status-success)',
        };
    };

    const fetchTelemetry = async (sub) => {
        if (!sub || sub.source_type !== 'remote')
            return;
        const cached = telemetryCache[sub.id];
        if (cached && Date.now() - cached.fetched_at < TELEMETRY_TTL_MS)
            return;
        if (fetchingIds.has(sub.id))
            return;
        fetchingIds.add(sub.id);
        render();
        try {
            const data = await api.previewSubscription(sub.id);
            if (ctx.isAlive && !ctx.isAlive())
                return;
            telemetryCache[sub.id] = {
                sub_info: data.sub_info || null,
                processed_count: data.processed_count,
                raw_count: data.raw_count,
                fetched_at: Date.now(),
            };
            saveTelemetryCache(telemetryCache);
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            if (!cached?.sub_info?.has_data) {
                telemetryCache[sub.id] = {
                    sub_info: null,
                    fetched_at: Date.now(),
                    error: err instanceof Error ? err.message : '获取失败',
                };
            }
        }
        finally {
            fetchingIds.delete(sub.id);
            if (!ctx.isAlive || ctx.isAlive())
                render();
        }
    };

    const fetchRemoteTelemetry = async () => {
        const remotes = subs.filter((s) => s.source_type === 'remote');
        for (let i = 0; i < remotes.length; i += 3) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            await Promise.all(remotes.slice(i, i + 3).map((s) => fetchTelemetry(s)));
        }
    };

    const render = () => {
        const modeLabel = status.mode === 'full' ? '完整模式' : status.mode === 'stateless' ? '无状态模式' : '未知模式';
        const shortVer = extractShortVersion(status.version);
        const remoteSubs = subs.filter((s) => s.source_type === 'remote');

        const sortedRemotes = [...remoteSubs].sort((a, b) => {
            const infoA = telemetryCache[a.id]?.sub_info;
            const infoB = telemetryCache[b.id]?.sub_info;
            const expA = infoA?.has_data ? formatSubExpiryBadge(infoA).diffDays : Number.POSITIVE_INFINITY;
            const expB = infoB?.has_data ? formatSubExpiryBadge(infoB).diffDays : Number.POSITIVE_INFINITY;
            if (expA !== expB)
                return expA - expB;
            const pctA = infoA?.total > 0 ? ((infoA.upload || 0) + (infoA.download || 0)) / infoA.total : -1;
            const pctB = infoB?.total > 0 ? ((infoB.upload || 0) + (infoB.download || 0)) / infoB.total : -1;
            return pctB - pctA;
        });

        const monitorRowsHtml = remoteSubs.length === 0
            ? `<p class="py-8 text-center text-xs" style="color: var(--text-muted);">暂无远程订阅，点击上方「添加订阅」即可开始监控流量与到期状态。</p>`
            : `<div class="space-y-2.5">
            ${sortedRemotes
                .slice(0, 5)
                .map((sub) => {
                const meta = telemetryCache[sub.id];
                const info = meta?.sub_info;
                const isFetching = fetchingIds.has(sub.id);
                if (!info?.has_data) {
                    return `
                  <div class="overview-row p-4">
                    <div class="flex items-center justify-between gap-2">
                      <span class="truncate text-sm font-semibold">${esc(sub.name)}</span>
                      <span class="rounded-md px-2 py-0.5 text-[11px] font-medium" style="background-color: var(--bg-elevated); color: var(--text-secondary);">
                        ${isFetching ? '检测中' : '暂无遥测'}
                      </span>
                    </div>
                    <div class="mt-2 text-xs" style="color: var(--text-muted);">
                      ${isFetching ? '正在获取上游流量与到期信息...' : meta?.error ? '上游遥测获取失败' : '上游未返回流量与到期信息'}
                    </div>
                  </div>`;
                }
                const badge = formatSubExpiryBadge(info);
                const used = (info.upload || 0) + (info.download || 0);
                const total = info.total || 0;
                const pct = total > 0 ? Math.min(100, Math.round((used / total) * 100)) : 0;
                let barColor = 'var(--status-success)';
                let pctColor = 'var(--status-success)';
                if (pct >= 90) {
                    barColor = 'var(--status-danger-solid)';
                    pctColor = 'var(--status-danger)';
                }
                else if (pct >= 70) {
                    barColor = 'var(--status-warning)';
                    pctColor = 'var(--status-warning)';
                }
                const usageLeft = total > 0
                    ? `${formatBytes(used)} / ${formatBytes(total)}`
                    : used > 0
                        ? `已用 ${formatBytes(used)}`
                        : '未上报流量';
                return `
                  <div class="overview-row space-y-2.5 p-4">
                    <div class="flex items-center justify-between gap-2">
                      <span class="truncate text-sm font-semibold">${esc(sub.name)}</span>
                      <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-medium tabular-nums" title="${esc(badge.title)}" style="background-color: ${badge.bg}; color: ${badge.color};">${esc(badge.label)}</span>
                    </div>
                    ${total > 0 ? `<div class="h-1.5 w-full overflow-hidden rounded-full" style="background-color: var(--border-subtle);">
                      <div class="h-full rounded-full transition-all duration-300" style="width: ${pct}%; background-color: ${barColor};"></div>
                    </div>` : ''}
                    <div class="flex items-center justify-between text-xs tabular-nums">
                      <span style="color: var(--text-secondary);">${esc(usageLeft)}</span>
                      <span class="font-medium" style="color: ${total > 0 ? pctColor : 'var(--text-secondary)'};">${total > 0 ? `${pct}%` : esc(badge.title)}</span>
                    </div>
                  </div>`;
            })
                .join('')}
          </div>`;

        const shareRowsHtml = shares.length === 0
            ? `<p class="py-8 text-center text-xs" style="color: var(--text-muted);">暂无分享链接。订阅/组合与规则方案在「分享链接」中装配生成。</p>`
            : `<div class="space-y-2.5">
            ${shares
                .slice(0, 5)
                .map((sh) => {
                const exp = formatShareExpiry(sh.expires_at);
                const url = absoluteEndpoint(`/s/${sh.token}`);
                return `
                  <div class="overview-row flex items-center justify-between gap-3 px-4 py-3.5">
                    <div class="min-w-0">
                      <div class="truncate text-sm font-semibold">${esc(sh.name || sh.token)}</div>
                      <div class="mt-1 text-xs font-medium tabular-nums" style="color: ${exp.color};">${esc(exp.label)}</div>
                    </div>
                    <button type="button" data-copy-icon="${esc(url)}" title="复制分享链接" aria-label="复制分享链接" class="icon-btn focus-ring shrink-0">
                      ${icon('copy', 'h-3.5 w-3.5')}
                    </button>
                  </div>`;
            })
                .join('')}
          </div>`;

        container.innerHTML = `
      <div class="space-y-6">
        <div class="kpi-grid-5">
          <div class="card-surface min-w-0 p-5">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">运行模式</span>
              <span class="rounded-md px-2 py-0.5 text-[11px] font-medium tabular-nums" style="background-color: var(--bg-elevated); color: var(--accent-cyan);">${esc(shortVer)}</span>
            </div>
            <div class="mt-3 flex items-center gap-2.5">
              <span class="status-dot ${status.online ? 'status-dot-online' : 'status-dot-offline'}" title="${status.online ? '服务在线' : '服务未连接'}" aria-label="${status.online ? '服务在线' : '服务未连接'}"></span>
              <span class="truncate font-semibold tracking-tight" style="font-size: 20px; line-height: 32px;">${status.online ? modeLabel : '服务离线'}</span>
            </div>
          </div>

          <button type="button" data-kpi-nav="subscriptions" class="card-interactive focus-ring min-w-0 p-5 text-left">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">托管订阅</span>
              <span style="color: var(--text-secondary);">${icon('database', 'h-4 w-4')}</span>
            </div>
            <div class="mt-3 text-[26px] font-semibold tracking-tight tabular-nums" style="line-height: 32px;">${isFull ? (loading ? '—' : subs.length) : 'N/A'}</div>
          </button>

          <button type="button" data-kpi-nav="collections" class="card-interactive focus-ring min-w-0 p-5 text-left">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">组合订阅</span>
              <span style="color: var(--text-secondary);">${icon('layers', 'h-4 w-4')}</span>
            </div>
            <div class="mt-3 text-[26px] font-semibold tracking-tight tabular-nums" style="line-height: 32px;">${isFull ? (loading ? '—' : cols.length) : 'N/A'}</div>
          </button>

          <button type="button" data-kpi-nav="scripts" class="card-interactive focus-ring min-w-0 p-5 text-left">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">脚本管理</span>
              <span style="color: var(--text-secondary);">${icon('code', 'h-4 w-4')}</span>
            </div>
            <div class="mt-3 text-[26px] font-semibold tracking-tight tabular-nums" style="line-height: 32px;">${isFull ? (loading ? '—' : scripts.length) : 'N/A'}</div>
          </button>

          <button type="button" data-kpi-nav="shares" class="card-interactive focus-ring min-w-0 p-5 text-left">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">活跃分享</span>
              <span style="color: var(--text-secondary);">${icon('share', 'h-4 w-4')}</span>
            </div>
            <div class="mt-3 text-[26px] font-semibold tracking-tight tabular-nums" style="line-height: 32px;">${isFull ? (loading ? '—' : shares.length) : 'N/A'}</div>
          </button>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <button type="button" data-quick-conv class="btn-primary focus-ring inline-flex h-9 items-center gap-2 px-4 text-xs font-medium">${icon('convert', 'h-3.5 w-3.5')}<span>快速转换</span></button>
          <button type="button" data-quick-sub class="btn-secondary focus-ring inline-flex h-9 items-center gap-2 px-4 text-xs font-medium">${icon('plus', 'h-3.5 w-3.5')}<span>添加订阅</span></button>
          <button type="button" data-quick-share class="btn-secondary focus-ring inline-flex h-9 items-center gap-2 px-4 text-xs font-medium">${icon('share', 'h-3.5 w-3.5')}<span>新建分享</span></button>
          <button type="button" data-quick-acl class="btn-secondary focus-ring inline-flex h-9 items-center gap-2 px-4 text-xs font-medium">${icon('upload', 'h-3.5 w-3.5')}<span>导入方案</span></button>
        </div>

        ${isFull
            ? `<div class="grid gap-6 lg:grid-cols-2">
                <div class="card-surface p-5">
                  <div class="mb-4 flex items-center justify-between">
                    <h2 class="text-[15px] font-semibold">订阅流量与到期预警</h2>
                    <button type="button" data-go-subs class="text-xs tabular-nums hover:underline" style="color: var(--text-secondary);">${remoteSubs.length} 项监控</button>
                  </div>
                  ${monitorRowsHtml}
                </div>
                <div class="card-surface p-5">
                  <div class="mb-4 flex items-center justify-between">
                    <h2 class="text-[15px] font-semibold">近期分享链接状态</h2>
                    <button type="button" data-go-shares class="text-xs tabular-nums hover:underline" style="color: var(--text-secondary);">${shares.length} 个活跃</button>
                  </div>
                  ${shareRowsHtml}
                </div>
              </div>`
            : `<div class="card-surface p-5">
                <div class="flex items-start gap-3">
                  <span class="mt-0.5 shrink-0" style="color: var(--accent-cyan);">${icon('code', 'h-5 w-5')}</span>
                  <div class="space-y-1">
                    <div class="text-sm font-semibold">当前处于无状态 / 离线视角</div>
                    <p class="text-xs leading-relaxed" style="color: var(--text-secondary);">
                      你可以直接使用「快速转换」「规则与模板」和「帮助文档（含 OpenAPI）」。若需使用订阅托管、组合订阅、脚本管理、规则方案与脱敏分享，请确保后端以
                      <code class="rounded px-1.5 py-0.5" style="background-color: var(--bg-elevated);">-mode full</code> 运行。
                    </p>
                  </div>
                </div>
              </div>`}
      </div>
    `;

        container.querySelectorAll('[data-kpi-nav]').forEach((el) => {
            el.addEventListener('click', () => ctx.navigate(el.dataset.kpiNav));
        });
        container.querySelector('[data-quick-conv]')?.addEventListener('click', () => ctx.navigate('converter'));
        container.querySelector('[data-quick-sub]')?.addEventListener('click', () => ctx.navigate('subscriptions', { type: 'create-subscription' }));
        container.querySelector('[data-quick-share]')?.addEventListener('click', () => ctx.navigate('shares', { type: 'create-share' }));
        container.querySelector('[data-quick-acl]')?.addEventListener('click', () => ctx.navigate('profiles', { type: 'import-profile' }));
        container.querySelector('[data-go-subs]')?.addEventListener('click', () => ctx.navigate('subscriptions'));
        container.querySelector('[data-go-shares]')?.addEventListener('click', () => ctx.navigate('shares'));

        container.querySelectorAll('[data-copy-icon]').forEach((btn) => {
            btn.addEventListener('click', async () => {
                const url = btn.dataset.copyIcon || '';
                if (!url)
                    return;
                await copyToClipboard(url);
                btn.style.borderColor = 'var(--status-success)';
                btn.style.color = 'var(--status-success)';
                btn.style.backgroundColor = 'var(--status-success-soft)';
                btn.innerHTML = icon('check', 'h-3.5 w-3.5');
                ctx.toast('分享链接已复制');
                setTimeout(() => {
                    btn.style.borderColor = '';
                    btn.style.color = '';
                    btn.style.backgroundColor = '';
                    btn.innerHTML = icon('copy', 'h-3.5 w-3.5');
                }, 1500);
            });
        });
    };

    render();
    if (isFull) {
        Promise.all([
            api.listSubscriptions(),
            api.listCollections(),
            api.listOperators(),
            api.listShares(),
        ])
            .then(([su, co, sc, sh]) => {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            subs = su;
            cols = co;
            scripts = sc;
            shares = sh;
            loading = false;
            render();
            fetchRemoteTelemetry();
        })
            .catch((err) => {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            loading = false;
            ctx.toast(err instanceof Error ? err.message : '概览数据加载失败', true);
            render();
        });
    }
}
