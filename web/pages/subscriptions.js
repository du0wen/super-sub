import { api } from '../core/api.js';
import { mountProcessingStepsEditor } from '../core/steps.js';
import { esc } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openConfirm, openDrawer, openModal } from '../core/overlays.js';
import { renderEmptyState, renderProtocolBadge, renderSkeletonGrid, renderStatelessGuard, renderTrafficBar, } from '../core/widgets.js';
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
export function mountSubscriptionsPage(container, ctx, autoOpenCreate = false) {
    const status = ctx.getStatus();
    if (status.online && status.mode === 'stateless') {
        container.innerHTML = renderStatelessGuard('订阅管理');
        container.querySelector('[data-go-converter]')?.addEventListener('click', () => ctx.navigate('converter'));
        return;
    }
    let items = [];
    let savedScripts = [];
    let loading = true;
    let query = '';
    let typeFilter = 'all';
    const telemetryCache = loadTelemetryCache();
    const fetchingIds = new Set();
    const fetchTelemetry = async (sub, force = false) => {
        if (!sub || sub.source_type !== 'remote')
            return;
        const cached = telemetryCache[sub.id];
        if (!force && cached && Date.now() - cached.fetched_at < TELEMETRY_TTL_MS)
            return;
        if (fetchingIds.has(sub.id))
            return;
        fetchingIds.add(sub.id);
        renderList();
        try {
            const data = await api.previewSubscription(sub.id, force);
            if (ctx.isAlive && !ctx.isAlive())
                return;
            telemetryCache[sub.id] = {
                sub_info: data.sub_info || null,
                processed_count: data.processed_count,
                raw_count: data.raw_count,
                fetched_at: Date.now(),
            };
            saveTelemetryCache(telemetryCache);
            if (force) {
                ctx.toast(`已刷新「${sub.name}」，共 ${data.processed_count ?? 0} 个节点`);
            }
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            const errMsg = err instanceof Error ? err.message : '网络请求失败';
            if (force) {
                ctx.toast(`刷新「${sub.name}」失败：${errMsg}`, true);
            }
            if (!cached?.sub_info?.has_data) {
                telemetryCache[sub.id] = {
                    sub_info: null,
                    fetched_at: Date.now(),
                    error: errMsg,
                };
            }
        }
        finally {
            fetchingIds.delete(sub.id);
            if (!ctx.isAlive || ctx.isAlive())
                renderList();
        }
    };
    const fetchAllRemoteTelemetry = async () => {
        const remotes = items.filter((sub) => sub.source_type === 'remote');
        for (let i = 0; i < remotes.length; i += 3) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            await Promise.all(remotes.slice(i, i + 3).map((sub) => fetchTelemetry(sub, false)));
        }
    };
    const openEditor = (sub, duplicate = false) => {
        const editingId = sub && !duplicate ? sub.id : null;
        let name = sub ? (duplicate ? `${sub.name} (副本)` : sub.name) : '';
        let sourceType = sub?.source_type || 'remote';
        let url = sub?.url || '';
        let content = sub?.content || '';
        let userAgent = sub?.user_agent || '';
        let steps = sub?.operators
            ? sub.operators.map((s) => ({ ...s }))
            : [
                { type: 'useless', enabled: true },
                { type: 'emoji', config: { add: true }, enabled: true },
            ];
        openDrawer({
            title: editingId ? '编辑订阅' : '添加订阅',
            subtitle: '订阅仅管理上游节点源与节点处理步骤，规则方案在「分享链接」中装配',
            footerHtml: `
        <button type="button" data-d-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
        <button type="button" data-d-save class="btn-primary h-9 px-4 text-xs font-medium">保存订阅</button>
      `,
            onMount: (body, footer, close) => {
                const renderForm = () => {
                    body.innerHTML = `
            <div class="space-y-5">
              <div class="grid gap-4 sm:grid-cols-2">
                <div>
                  <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">订阅名称 *</label>
                  <input type="text" data-s-name placeholder="例如: HK-BGP-专线" value="${esc(name)}" class="input-base h-9 w-full px-3 text-xs" />
                </div>
                <div>
                  <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">来源类型</label>
                  <div class="grid grid-cols-2 rounded-lg border p-1" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                    <button type="button" data-st="remote" class="h-7 rounded-lg text-xs font-medium transition" style="${sourceType === 'remote' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">远程订阅</button>
                    <button type="button" data-st="local" class="h-7 rounded-lg text-xs font-medium transition" style="${sourceType === 'local' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">本地节点</button>
                  </div>
                </div>
              </div>

              ${sourceType === 'remote'
                        ? `<div class="grid gap-4 sm:grid-cols-2">
                      <div>
                        <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">订阅地址 URL *</label>
                        <input type="text" data-s-url placeholder="https://example.com/sub?token=..." value="${esc(url)}" class="input-base mono h-9 w-full px-3 text-xs" />
                      </div>
                      <div>
                        <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">自定义 User-Agent（可选）</label>
                        <input type="text" data-s-ua placeholder="留空则使用默认 UA" value="${esc(userAgent)}" class="input-base mono h-9 w-full px-3 text-xs" />
                      </div>
                    </div>`
                        : `<div>
                      <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">本地节点内容（URI 列表 / Clash YAML / Base64）*</label>
                      <textarea rows="5" data-s-content placeholder="ss://...&#10;vless://..." class="input-base mono w-full px-3 py-2 text-xs">${esc(content)}</textarea>
                    </div>`}

              <div class="border-t pt-4" style="border-color: var(--border-subtle);" data-steps-mount></div>
            </div>
          `;
                    body.querySelector('[data-s-name]')?.addEventListener('input', (e) => {
                        name = e.target.value;
                    });
                    body.querySelectorAll('[data-st]').forEach((b) => {
                        b.addEventListener('click', () => {
                            sourceType = b.dataset.st;
                            renderForm();
                        });
                    });
                    body.querySelector('[data-s-url]')?.addEventListener('input', (e) => {
                        url = e.target.value;
                    });
                    body.querySelector('[data-s-ua]')?.addEventListener('input', (e) => {
                        userAgent = e.target.value;
                    });
                    body.querySelector('[data-s-content]')?.addEventListener('input', (e) => {
                        content = e.target.value;
                    });
                    const stepsMount = body.querySelector('[data-steps-mount]');
                    mountProcessingStepsEditor(stepsMount, steps, savedScripts, (next) => {
                        steps = next;
                    });
                };
                renderForm();
                footer.querySelector('[data-d-cancel]')?.addEventListener('click', close);
                const saveBtn = footer.querySelector('[data-d-save]');
                saveBtn.addEventListener('click', async () => {
                    if (!name.trim())
                        return ctx.toast('请填写订阅名称', true);
                    if (sourceType === 'remote' && !url.trim())
                        return ctx.toast('请填写远程订阅地址', true);
                    if (sourceType === 'local' && !content.trim())
                        return ctx.toast('请填写本地节点内容', true);
                    saveBtn.disabled = true;
                    saveBtn.textContent = '保存中...';
                    const payload = {
                        name: name.trim(),
                        source_type: sourceType,
                        url: sourceType === 'remote' ? url.trim() : undefined,
                        content: sourceType === 'local' ? content : undefined,
                        user_agent: userAgent.trim() || undefined,
                        operators: steps,
                    };
                    try {
                        if (editingId) {
                            await api.updateSubscription(editingId, payload);
                            delete telemetryCache[editingId];
                            saveTelemetryCache(telemetryCache);
                            ctx.toast('订阅已更新');
                        }
                        else {
                            await api.createSubscription(payload);
                            ctx.toast('订阅已创建');
                        }
                        close();
                        load();
                    }
                    catch (err) {
                        ctx.toast(err instanceof Error ? err.message : '保存失败', true);
                        saveBtn.disabled = false;
                        saveBtn.textContent = '保存订阅';
                    }
                });
            },
        });
    };
    const openPreview = (sub) => {
        openModal({
            title: `订阅节点实时预览：${sub.name}`,
            maxWidth: 'max-w-3xl',
            bodyHtml: `<div class="py-12 text-center text-xs" style="color: var(--text-secondary);">正在抓取上游订阅并执行节点处理...</div>`,
            onMount: async (body, close) => {
                try {
                    const data = await api.previewSubscription(sub.id);
                    if (sub.source_type === 'remote') {
                        telemetryCache[sub.id] = {
                            sub_info: data.sub_info || null,
                            processed_count: data.processed_count,
                            raw_count: data.raw_count,
                            fetched_at: Date.now(),
                        };
                        saveTelemetryCache(telemetryCache);
                        if (!ctx.isAlive || ctx.isAlive())
                            renderList();
                    }
                    let filter = '';
                    const renderRows = () => {
                        const q = filter.trim().toLowerCase();
                        const all = data.proxies || [];
                        const nodes = all.filter((n) => !q ||
                            n.name.toLowerCase().includes(q) ||
                            n.type.toLowerCase().includes(q) ||
                            n.server.toLowerCase().includes(q));
                        const countEl = body.querySelector('[data-p-count]');
                        if (countEl) {
                            countEl.textContent = `显示 ${nodes.length} / ${all.length}`;
                        }
                        const tbody = body.querySelector('[data-p-tbody]');
                        if (!tbody) return;
                        tbody.innerHTML = nodes.length === 0
                            ? `<tr><td colspan="4" class="py-10 text-center text-xs" style="color: var(--text-muted);">没有匹配的节点</td></tr>`
                            : nodes
                                .map((n) => `<tr>
                            <td>${renderProtocolBadge(n.type)}</td>
                            <td class="font-medium" style="color: var(--text-primary);">${esc(n.name)}</td>
                            <td class="mono" style="color: var(--text-secondary);">${esc(n.server)}</td>
                            <td class="mono text-right tabular-nums" style="color: var(--text-secondary);">${n.port}</td>
                          </tr>`)
                                .join('');
                    };
                    body.innerHTML = `
              <div class="space-y-4">
                <div class="grid gap-3 sm:grid-cols-2">
                  <div class="rounded-xl border p-3.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <div class="text-xs" style="color: var(--text-secondary);">节点处理统计</div>
                    <div class="mt-1 text-base font-semibold tabular-nums">
                      原始 ${data.raw_count} → 输出 <span style="color: var(--accent-cyan);">${data.processed_count}</span>
                    </div>
                  </div>
                  <div class="rounded-xl border p-3.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <div class="mb-1 text-xs" style="color: var(--text-secondary);">上游流量与有效期</div>
                    ${data.sub_info?.has_data ? renderTrafficBar(data.sub_info) : `<div class="text-xs" style="color: var(--text-muted);">上游未返回 Subscription-Userinfo</div>`}
                  </div>
                </div>
                <div class="flex items-center gap-3">
                  <div class="relative min-w-0 flex-1">
                    <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
                    <input type="text" data-p-filter placeholder="按节点名称、协议或服务器地址筛选..." value="${esc(filter)}" class="input-base h-9 w-full pl-8 pr-3 text-xs" />
                  </div>
                  <span data-p-count class="shrink-0 text-xs font-medium tabular-nums" style="color: var(--text-secondary);"></span>
                </div>
                <div class="max-h-[380px] overflow-auto rounded-lg border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th>协议</th>
                        <th>节点名称</th>
                        <th>服务器</th>
                        <th class="text-right">端口</th>
                      </tr>
                    </thead>
                    <tbody data-p-tbody></tbody>
                  </table>
                </div>
              </div>
            `;
                    renderRows();
                    body.querySelector('[data-p-filter]')?.addEventListener('input', (e) => {
                        filter = e.target.value;
                        renderRows();
                    });
                }
                catch (err) {
                    ctx.toast(err instanceof Error ? err.message : '节点预览失败', true);
                    close();
                }
            },
        });
    };
    let shellMounted = false;
    const renderShell = () => {
        if (shellMounted)
            return;
        shellMounted = true;
        container.innerHTML = `
      <div class="space-y-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2.5">
            <div class="relative">
              <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
              <input type="text" data-q-input placeholder="搜索订阅名称或地址..." value="${esc(query)}" class="input-base h-9 w-56 pl-8 pr-3 text-xs sm:w-64" />
            </div>
            <div class="flex items-center rounded-lg border p-1" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
              ${['all', 'remote', 'local']
            .map((f) => {
            const lbl = f === 'all' ? '全部' : f === 'remote' ? '远程订阅' : '本地节点';
            return `<button type="button" data-tf="${f}" class="h-7 rounded-lg px-2.5 text-xs font-medium transition" style="${typeFilter === f ? 'background-color: var(--accent-tint); color: var(--accent-primary);' : 'color: var(--text-secondary);'}">${lbl}</button>`;
        })
            .join('')}
            </div>
          </div>
          <button type="button" data-new-sub class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
            ${icon('plus', 'h-3.5 w-3.5')}<span>添加订阅</span>
          </button>
        </div>
        <div data-list-region></div>
      </div>
    `;
        container.querySelector('[data-q-input]')?.addEventListener('input', (e) => {
            query = e.target.value;
            renderList();
        });
        container.querySelectorAll('[data-tf]').forEach((b) => {
            b.addEventListener('click', () => {
                typeFilter = b.dataset.tf;
                container.querySelectorAll('[data-tf]').forEach((pill) => {
                    const active = pill.dataset.tf === typeFilter;
                    pill.style.backgroundColor = active ? 'var(--accent-tint)' : '';
                    pill.style.color = active ? 'var(--accent-primary)' : 'var(--text-secondary)';
                });
                renderList();
            });
        });
        container.querySelector('[data-new-sub]')?.addEventListener('click', () => openEditor());
    };
    const renderList = () => {
        renderShell();
        const region = container.querySelector('[data-list-region]');
        if (!region)
            return;
        const q = query.trim().toLowerCase();
        const filtered = items.filter((it) => {
            if (typeFilter !== 'all' && it.source_type !== typeFilter)
                return false;
            if (q && !it.name.toLowerCase().includes(q) && !(it.url || '').toLowerCase().includes(q))
                return false;
            return true;
        });
        region.innerHTML = loading
            ? renderSkeletonGrid(4)
            : filtered.length === 0
                ? renderEmptyState({
                    iconHtml: icon('database', 'h-5 w-5'),
                    title: items.length === 0 ? '尚未创建任何订阅' : '没有匹配的订阅',
                    description: '订阅只负责管理上游节点源与节点处理步骤；需要绑定规则方案时，可在「分享链接」中统一装配。',
                    actionsHtml: items.length === 0
                        ? `<button type="button" data-empty-new class="btn-primary h-9 px-4 text-xs font-medium">+ 添加第一个订阅</button>`
                        : '',
                })
                : `<div class="grid gap-4 md:grid-cols-2">${filtered
                    .map((sub) => {
                    const meta = telemetryCache[sub.id];
                    const isFetching = fetchingIds.has(sub.id);
                    const telemetryHtml = sub.source_type === 'remote'
                        ? `<div class="mt-3" data-sub-telemetry="${esc(sub.id)}">
                            ${isFetching && !meta?.sub_info?.has_data
                            ? `<div class="flex items-center gap-2 text-xs" style="color: var(--text-muted);">
                                  <span class="h-1.5 w-1.5 animate-pulse rounded-full" style="background-color: var(--accent-cyan);"></span>
                                  <span>正在获取远程到期与流量信息...</span>
                                </div>`
                            : meta?.sub_info?.has_data
                                ? renderTrafficBar(meta.sub_info)
                                : meta?.error
                                    ? `<div class="text-xs" style="color: var(--text-muted);">获取远程信息失败（可点击右下角刷新重试）</div>`
                                    : meta
                                        ? `<div class="text-xs" style="color: var(--text-muted);">上游未返回到期/流量信息</div>`
                                        : `<div class="text-xs" style="color: var(--text-muted);">等待获取远程到期与流量信息...</div>`}
                          </div>`
                        : '';
                    return `
            <div class="card-interactive flex flex-col justify-between p-5">
              <div>
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <div class="flex items-center gap-2">
                      <h2 class="truncate text-[15px] font-semibold">${esc(sub.name)}</h2>
                      <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-medium"
                        style="${sub.source_type === 'remote' ? 'background-color: rgba(6, 182, 212, 0.14); color: var(--accent-cyan);' : 'background-color: var(--accent-tint); color: var(--accent-primary);'}">
                        ${sub.source_type === 'remote' ? '远程' : '本地'}
                      </span>
                    </div>
                    <p class="mono mt-1 truncate text-xs" style="color: var(--text-secondary);">
                      ${sub.source_type === 'remote' ? esc(sub.url) : `${(sub.content || '').split('\n').filter(Boolean).length} 行本地配置`}
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-1.5">
                    ${meta && typeof meta.processed_count === 'number' ? `<span class="text-xs font-semibold tabular-nums" style="color: var(--accent-cyan);">${meta.processed_count} 节点</span><span class="text-xs" style="color: var(--text-muted);">·</span>` : ''}
                    <span class="text-xs tabular-nums" style="color: var(--text-secondary);">${sub.operators?.length || 0} 步处理</span>
                  </div>
                </div>
                ${telemetryHtml}
              </div>

              <div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t pt-3" style="border-color: var(--border-subtle);">
                <div class="flex items-center gap-1.5">
                  <button type="button" data-sub-prev="${esc(sub.id)}" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">${icon('eye', 'h-3.5 w-3.5')}<span>预览节点</span></button>
                  <button type="button" data-sub-share="${esc(sub.id)}" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">${icon('share', 'h-3.5 w-3.5')}<span>分享</span></button>
                </div>
                <div class="flex items-center gap-1">
                  ${sub.source_type === 'remote' ? `<button type="button" data-sub-refresh="${esc(sub.id)}" title="刷新流量与到期时间" aria-label="刷新流量与到期时间" class="icon-btn focus-ring" ${isFetching ? 'disabled' : ''}>${icon('refresh', `h-3.5 w-3.5 ${isFetching ? 'animate-spin' : ''}`)}</button>` : ''}
                  <button type="button" data-sub-dup="${esc(sub.id)}" title="复制为新订阅" aria-label="复制为新订阅" class="icon-btn focus-ring">${icon('copy', 'h-3.5 w-3.5')}</button>
                  <button type="button" data-sub-edit="${esc(sub.id)}" title="编辑" aria-label="编辑" class="icon-btn focus-ring">${icon('edit', 'h-3.5 w-3.5')}</button>
                  <button type="button" data-sub-del="${esc(sub.id)}" title="删除" aria-label="删除" class="icon-btn icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                </div>
              </div>
            </div>`;
                })
                    .join('')}</div>`;
        region.querySelector('[data-empty-new]')?.addEventListener('click', () => openEditor());
        region.querySelectorAll('[data-sub-prev]').forEach((b) => {
            b.addEventListener('click', () => {
                const sub = items.find((x) => x.id === b.dataset.subPrev);
                if (sub)
                    openPreview(sub);
            });
        });
        region.querySelectorAll('[data-sub-share]').forEach((b) => {
            b.addEventListener('click', () => {
                ctx.navigate('shares', {
                    type: 'create-share',
                    resourceType: 'subscription',
                    resourceId: b.dataset.subShare,
                });
            });
        });
        region.querySelectorAll('[data-sub-refresh]').forEach((b) => {
            b.addEventListener('click', () => {
                const sub = items.find((x) => x.id === b.dataset.subRefresh);
                if (sub)
                    fetchTelemetry(sub, true);
            });
        });
        region.querySelectorAll('[data-sub-dup]').forEach((b) => {
            b.addEventListener('click', () => {
                const sub = items.find((x) => x.id === b.dataset.subDup);
                if (sub)
                    openEditor(sub, true);
            });
        });
        region.querySelectorAll('[data-sub-edit]').forEach((b) => {
            b.addEventListener('click', () => {
                const sub = items.find((x) => x.id === b.dataset.subEdit);
                if (sub)
                    openEditor(sub);
            });
        });
        region.querySelectorAll('[data-sub-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const sub = items.find((x) => x.id === b.dataset.subDel);
                if (!sub)
                    return;
                openConfirm({
                    title: '删除订阅',
                    description: `确认删除订阅「${sub.name}」？若该订阅已被组合订阅或分享链接引用，删除后相关分发将无法获取其节点。`,
                    onConfirm: async () => {
                        await api.deleteSubscription(sub.id);
                        delete telemetryCache[sub.id];
                        saveTelemetryCache(telemetryCache);
                        ctx.toast('订阅已删除');
                        load();
                    },
                });
            });
        });
    };
    const render = renderList;
    const load = async () => {
        loading = true;
        render();
        try {
            const [subs, ops] = await Promise.all([
                api.listSubscriptions(),
                api.listOperators().catch(() => []),
            ]);
            if (ctx.isAlive && !ctx.isAlive()) return;
            items = subs;
            savedScripts = ops;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive()) return;
            ctx.toast(err instanceof Error ? err.message : '加载订阅列表失败', true);
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive()) return;
            loading = false;
            render();
            fetchAllRemoteTelemetry();
        }
    };
    load();
    if (autoOpenCreate)
        openEditor();
}
