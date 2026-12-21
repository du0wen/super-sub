import { api } from '../core/api.js';
import { esc } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openConfirm, openDrawer, openModal } from '../core/overlays.js';
import { renderEmptyState, renderSkeletonGrid, renderStatelessGuard } from '../core/widgets.js';

const RULESET_PREVIEW_CACHE_KEY = 'super_sub_ruleset_preview_v1';
const RULESET_PREVIEW_TTL_MS = 5 * 60 * 1000;

function loadPreviewCache() {
    try {
        const raw = localStorage.getItem(RULESET_PREVIEW_CACHE_KEY);
        return raw ? JSON.parse(raw) : {};
    }
    catch {
        return {};
    }
}

function savePreviewCache(cache) {
    try {
        localStorage.setItem(RULESET_PREVIEW_CACHE_KEY, JSON.stringify(cache));
    }
    catch {
        // Ignore storage quota or private-mode errors.
    }
}

function formatRemotePreviewText(data) {
    const rules = Array.isArray(data?.rules) ? data.rules : [];
    if (rules.length === 0)
        return '// 暂无规则条目';
    const lines = rules.slice(0, 4).map((r) => `${r.type},${r.value}`);
    if (data.count > 4 || rules.length > 4)
        lines.push('...');
    return lines.join('\n');
}

function buildRulesPreview(content) {
    const lines = String(content || '')
        .split('\n')
        .map((l) => l.trim())
        .filter((l) => l && !l.startsWith('#'));
    if (lines.length === 0)
        return { text: '// 暂无规则条目', count: 0 };
    const slice = lines.slice(0, 4);
    if (lines.length > 4)
        slice.push('...');
    return { text: slice.join('\n'), count: lines.length };
}

export function mountRulesetsPage(container, ctx) {
    const status = ctx.getStatus();
    if (status.online && status.mode === 'stateless') {
        container.innerHTML = renderStatelessGuard('规则集管理');
        container.querySelector('[data-go-converter]')?.addEventListener('click', () => ctx.navigate('converter'));
        return;
    }

    let items = [];
    let loading = true;
    let query = '';
    let typeFilter = 'all';
    const previewCache = loadPreviewCache();
    const fetchingIds = new Set();

    const fetchRemotePreview = async (rs, force = false) => {
        if (!rs || rs.source_type !== 'remote')
            return;
        const cached = previewCache[rs.id];
        if (!force && cached && Date.now() - cached.fetched_at < RULESET_PREVIEW_TTL_MS)
            return;
        if (fetchingIds.has(rs.id))
            return;
        fetchingIds.add(rs.id);
        renderList();
        try {
            const data = await api.previewRuleset(rs.id, force);
            if (ctx.isAlive && !ctx.isAlive())
                return;
            previewCache[rs.id] = {
                count: data.count || 0,
                previewText: formatRemotePreviewText(data),
                fetched_at: Date.now(),
            };
            savePreviewCache(previewCache);
            if (force) {
                ctx.toast(`已刷新「${rs.name}」，共 ${data.count || 0} 条规则`);
            }
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            const errMsg = err instanceof Error ? err.message : '网络请求失败';
            if (force) {
                ctx.toast(`刷新「${rs.name}」失败：${errMsg}`, true);
            }
            if (!cached?.previewText) {
                previewCache[rs.id] = {
                    count: 0,
                    previewText: '',
                    fetched_at: Date.now(),
                    error: errMsg,
                };
            }
        }
        finally {
            fetchingIds.delete(rs.id);
            if (!ctx.isAlive || ctx.isAlive())
                renderList();
        }
    };

    const fetchAllRemotePreviews = async () => {
        const remotes = items.filter((rs) => rs.source_type === 'remote');
        for (let i = 0; i < remotes.length; i += 3) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            await Promise.all(remotes.slice(i, i + 3).map((rs) => fetchRemotePreview(rs, false)));
        }
    };

    const openEditor = (saved) => {
        const editingId = saved ? saved.id : null;
        let name = saved?.name || '';
        let description = saved?.description || '';
        let sourceType = saved?.source_type === 'remote' ? 'remote' : 'custom';
        let url = saved?.url || '';
        let format = saved?.format || '';
        let content = saved?.content || 'DOMAIN-SUFFIX,example.com\nIP-CIDR,10.0.0.0/8,no-resolve';
        let extraText = Array.isArray(saved?.extra_rules) ? saved.extra_rules.join('\n') : '';

        openDrawer({
            title: editingId ? '编辑规则集' : '添加规则集',
            subtitle: '支持自定义规则条目或托管外部规则集，可在「规则方案」中直接引用',
            footerHtml: `
        <button type="button" data-d-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
        <button type="button" data-d-save class="btn-primary h-9 px-4 text-xs font-medium">保存规则集</button>
      `,
            onMount: (body, footer, close) => {
                const renderForm = () => {
                    const lineCount = content.split('\n').map((s) => s.trim()).filter((s) => s && !s.startsWith('#')).length;
                    body.innerHTML = `
            <div class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div>
                  <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">规则集名称 *</label>
                  <input type="text" data-rs-name placeholder="例如: 公司内网直连" value="${esc(name)}" class="input-base h-9 w-full px-3 text-xs" />
                </div>
                <div>
                  <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">来源类型</label>
                  <div class="grid grid-cols-2 rounded-lg border p-1" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                    <button type="button" data-rs-st="custom" class="h-7 rounded-lg text-xs font-medium transition" style="${sourceType === 'custom' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">自定义规则集</button>
                    <button type="button" data-rs-st="remote" class="h-7 rounded-lg text-xs font-medium transition" style="${sourceType === 'remote' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">远程规则集</button>
                  </div>
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">备注说明（可选）</label>
                <input type="text" data-rs-desc placeholder="简述规则集用途" value="${esc(description)}" class="input-base h-9 w-full px-3 text-xs" />
              </div>

              ${sourceType === 'custom'
                        ? `<div>
                      <div class="mb-1.5 flex items-center justify-between">
                        <label class="text-xs font-medium" style="color: var(--text-secondary);">规则内容（每行一条，支持 Clash / Surge 规则语法）*</label>
                        <span data-rs-lines class="text-[11px] tabular-nums" style="color: var(--text-secondary);">${lineCount} 条规则</span>
                      </div>
                      <textarea rows="11" data-rs-content placeholder="DOMAIN-SUFFIX,internal.corp&#10;IP-CIDR,192.168.0.0/16,no-resolve" class="input-base mono w-full px-3 py-2.5 text-[12.5px] leading-relaxed">${esc(content)}</textarea>
                    </div>`
                        : `<div class="space-y-4">
                      <div class="grid gap-3 sm:grid-cols-2">
                        <div>
                          <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">远程规则集 URL *</label>
                          <input type="text" data-rs-url placeholder="https://raw.githubusercontent.com/.../Rule.list" value="${esc(url)}" class="input-base mono h-9 w-full px-3 text-xs" />
                        </div>
                        <div>
                          <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">源格式</label>
                          <select data-rs-fmt class="input-base h-9 w-full px-2.5 text-xs">
                            <option value="" ${!format ? 'selected' : ''}>自动识别 (auto)</option>
                            ${['surge', 'clash-domain', 'clash-ipcidr', 'clash-classic', 'quanx']
                            .map((f) => `<option value="${f}" ${format === f ? 'selected' : ''}>${f}</option>`)
                            .join('')}
                          </select>
                        </div>
                      </div>
                      <div>
                        <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">合并额外规则（可选，每行一条，优先于远程规则集生效）</label>
                        <textarea rows="5" data-rs-extra placeholder="DOMAIN-SUFFIX,extra.example.com&#10;IP-CIDR,10.10.0.0/16" class="input-base mono w-full px-3 py-2 text-xs">${esc(extraText)}</textarea>
                      </div>
                    </div>`}
            </div>
          `;

                    body.querySelector('[data-rs-name]')?.addEventListener('input', (e) => {
                        name = e.target.value;
                    });
                    body.querySelector('[data-rs-desc]')?.addEventListener('input', (e) => {
                        description = e.target.value;
                    });
                    body.querySelectorAll('[data-rs-st]').forEach((b) => {
                        b.addEventListener('click', () => {
                            sourceType = b.dataset.rsSt;
                            renderForm();
                        });
                    });
                    body.querySelector('[data-rs-content]')?.addEventListener('input', (e) => {
                        content = e.target.value;
                        const cnt = content.split('\n').map((s) => s.trim()).filter((s) => s && !s.startsWith('#')).length;
                        const el = body.querySelector('[data-rs-lines]');
                        if (el)
                            el.textContent = `${cnt} 条规则`;
                    });
                    body.querySelector('[data-rs-url]')?.addEventListener('input', (e) => {
                        url = e.target.value;
                    });
                    body.querySelector('[data-rs-fmt]')?.addEventListener('change', (e) => {
                        format = e.target.value;
                    });
                    body.querySelector('[data-rs-extra]')?.addEventListener('input', (e) => {
                        extraText = e.target.value;
                    });
                };
                renderForm();

                footer.querySelector('[data-d-cancel]')?.addEventListener('click', close);
                const saveBtn = footer.querySelector('[data-d-save]');
                saveBtn.addEventListener('click', async () => {
                    if (!name.trim())
                        return ctx.toast('请填写规则集名称', true);
                    if (sourceType === 'custom' && !content.trim())
                        return ctx.toast('请填写自定义规则内容', true);
                    if (sourceType === 'remote' && !url.trim())
                        return ctx.toast('请填写远程规则集地址', true);

                    const extraRules = extraText.split('\n').map((s) => s.trim()).filter(Boolean);
                    const payload = {
                        name: name.trim(),
                        description: description.trim() || undefined,
                        source_type: sourceType,
                        url: sourceType === 'remote' ? url.trim() : undefined,
                        format: sourceType === 'remote' && format ? format : undefined,
                        content: sourceType === 'custom' ? content : undefined,
                        extra_rules: sourceType === 'remote' && extraRules.length > 0 ? extraRules : undefined,
                    };

                    saveBtn.disabled = true;
                    saveBtn.textContent = '保存中...';
                    try {
                        if (editingId) {
                            await api.updateRuleset(editingId, payload);
                            delete previewCache[editingId];
                            savePreviewCache(previewCache);
                            ctx.toast('规则集已更新');
                        }
                        else {
                            await api.createRuleset(payload);
                            ctx.toast('规则集已创建');
                        }
                        close();
                        load();
                    }
                    catch (err) {
                        ctx.toast(err instanceof Error ? err.message : '保存失败', true);
                        saveBtn.disabled = false;
                        saveBtn.textContent = '保存规则集';
                    }
                });
            },
        });
    };

    const openPreview = (rs) => {
        openModal({
            title: `规则集预览：${rs.name}`,
            maxWidth: 'max-w-3xl',
            bodyHtml: `<div class="py-12 text-center text-xs" style="color: var(--text-secondary);">正在解析规则条目...</div>`,
            onMount: async (body, close) => {
                try {
                    const data = await api.previewRuleset(rs.id);
                    if (rs.source_type === 'remote') {
                        previewCache[rs.id] = {
                            count: data.count || 0,
                            previewText: formatRemotePreviewText(data),
                            fetched_at: Date.now(),
                        };
                        savePreviewCache(previewCache);
                        if (!ctx.isAlive || ctx.isAlive())
                            renderList();
                    }
                    let filter = '';
                    const renderRows = () => {
                        const q = filter.trim().toLowerCase();
                        const all = data.rules || [];
                        const rows = all.filter((r) => !q ||
                            (r.type || '').toLowerCase().includes(q) ||
                            (r.value || '').toLowerCase().includes(q));
                        const countEl = body.querySelector('[data-rp-count]');
                        if (countEl)
                            countEl.textContent = `显示 ${rows.length} / ${all.length}`;
                        const tbody = body.querySelector('[data-rp-tbody]');
                        if (!tbody)
                            return;
                        tbody.innerHTML = rows.length === 0
                            ? `<tr><td colspan="3" class="py-10 text-center text-xs" style="color: var(--text-muted);">没有匹配的规则</td></tr>`
                            : rows
                                .slice(0, 500)
                                .map((r) => `<tr>
                            <td><span class="rounded-md px-2 py-0.5 text-[11px] font-semibold" style="background-color: var(--accent-tint); color: var(--accent-primary);">${esc(r.type)}</span></td>
                            <td class="mono" style="color: var(--text-primary);">${esc(r.value)}</td>
                            <td class="text-right text-xs" style="color: var(--text-secondary);">${r.no_resolve ? 'no-resolve' : '—'}</td>
                          </tr>`)
                                .join('');
                    };
                    body.innerHTML = `
              <div class="space-y-4">
                <div class="flex items-center gap-3">
                  <div class="relative min-w-0 flex-1">
                    <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
                    <input type="text" data-rp-filter placeholder="按规则类型或匹配值筛选..." value="${esc(filter)}" class="input-base h-9 w-full pl-8 pr-3 text-xs" />
                  </div>
                  <span data-rp-count class="shrink-0 text-xs font-medium tabular-nums" style="color: var(--text-secondary);"></span>
                </div>
                <div class="max-h-[380px] overflow-auto rounded-lg border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th>规则类型</th>
                        <th>匹配值</th>
                        <th class="text-right">参数</th>
                      </tr>
                    </thead>
                    <tbody data-rp-tbody></tbody>
                  </table>
                </div>
              </div>
            `;
                    renderRows();
                    body.querySelector('[data-rp-filter]')?.addEventListener('input', (e) => {
                        filter = e.target.value;
                        renderRows();
                    });
                }
                catch (err) {
                    ctx.toast(err instanceof Error ? err.message : '规则预览失败', true);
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
              <input type="text" data-q-input placeholder="搜索规则集名称或地址..." value="${esc(query)}" class="input-base h-9 w-56 pl-8 pr-3 text-xs sm:w-64" />
            </div>
            <div class="flex items-center rounded-lg border p-1" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
              ${['all', 'custom', 'remote']
            .map((f) => {
            const lbl = f === 'all' ? '全部' : f === 'custom' ? '自定义' : '远程';
            return `<button type="button" data-rf="${f}" class="h-7 rounded-lg px-2.5 text-xs font-medium transition" style="${typeFilter === f ? 'background-color: var(--accent-tint); color: var(--accent-primary);' : 'color: var(--text-secondary);'}">${lbl}</button>`;
        })
            .join('')}
            </div>
          </div>
          <button type="button" data-new-rs class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
            ${icon('plus', 'h-3.5 w-3.5')}<span>添加规则集</span>
          </button>
        </div>
        <div data-list-region></div>
      </div>
    `;
        container.querySelector('[data-q-input]')?.addEventListener('input', (e) => {
            query = e.target.value;
            renderList();
        });
        container.querySelectorAll('[data-rf]').forEach((b) => {
            b.addEventListener('click', () => {
                typeFilter = b.dataset.rf;
                container.querySelectorAll('[data-rf]').forEach((pill) => {
                    const active = pill.dataset.rf === typeFilter;
                    pill.style.backgroundColor = active ? 'var(--accent-tint)' : '';
                    pill.style.color = active ? 'var(--accent-primary)' : 'var(--text-secondary)';
                });
                renderList();
            });
        });
        container.querySelector('[data-new-rs]')?.addEventListener('click', () => openEditor());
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
                    iconHtml: icon('list', 'h-5 w-5'),
                    title: items.length === 0 ? '尚未创建任何规则集' : '没有匹配的规则集',
                    description: '可维护自定义规则集或远程规则集（支持额外规则合并），并在「规则方案」中直接引入复用。',
                    actionsHtml: items.length === 0
                        ? `<button type="button" data-empty-new class="btn-primary h-9 px-4 text-xs font-medium">+ 添加第一个规则集</button>`
                        : '',
                })
                : `<div class="grid gap-4 md:grid-cols-2">${filtered
                    .map((rs) => {
                    const isRemote = rs.source_type === 'remote';
                    const isFetching = fetchingIds.has(rs.id);
                    const meta = isRemote ? previewCache[rs.id] : null;
                    const preview = isRemote ? null : buildRulesPreview(rs.content);
                    const extraCount = Array.isArray(rs.extra_rules) ? rs.extra_rules.length : 0;
                    const desc = (rs.description || '').trim();
                    const rightMetaHtml = isRemote
                        ? (meta && !meta.error
                            ? `<span class="font-semibold tabular-nums" style="color: var(--accent-cyan);">${meta.count} 条规则</span>${extraCount > 0 ? `<span class="mx-1" style="color: var(--text-muted);">·</span><span>已合并 ${extraCount} 条</span>` : ''}`
                            : `<span>${esc(extraCount > 0 ? `已合并 ${extraCount} 条` : (rs.format || 'auto'))}</span>`)
                        : `<span>${preview.count} 条规则</span>`;
                    const previewBoxText = isRemote
                        ? (isFetching && !meta?.previewText
                            ? '// 正在拉取远程规则预览...'
                            : meta?.previewText
                                ? meta.previewText
                                : meta?.error
                                    ? '// 拉取失败，点击右下角刷新重试'
                                    : '// 等待拉取远程规则预览...')
                        : preview.text;
                    return `
              <div class="card-interactive flex flex-col justify-between p-5">
                <div>
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                      <div class="flex items-center gap-2">
                        <h2 class="truncate text-[15px] font-semibold">${esc(rs.name)}</h2>
                        <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-medium"
                          style="${isRemote ? 'background-color: rgba(6, 182, 212, 0.14); color: var(--accent-cyan);' : 'background-color: var(--accent-tint); color: var(--accent-primary);'}">
                          ${isRemote ? '远程' : '自定义'}
                        </span>
                      </div>
                      ${desc ? `<p class="mt-1 line-clamp-2 text-xs" style="color: var(--text-secondary);">${esc(desc)}</p>` : ''}
                      ${isRemote ? `<p class="mono mt-1 truncate text-xs" style="color: var(--text-secondary);">${esc(rs.url)}</p>` : ''}
                    </div>
                    <div class="shrink-0 text-xs tabular-nums" style="color: var(--text-secondary);">${rightMetaHtml}</div>
                  </div>
                  <pre class="mono mt-3 overflow-hidden rounded-lg border px-3 py-2.5 text-[11px] leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle); color: var(--text-secondary); white-space: pre; text-overflow: ellipsis;">${esc(previewBoxText)}</pre>
                </div>
                <div class="mt-4 flex items-center justify-between border-t pt-3" style="border-color: var(--border-subtle);">
                  <button type="button" data-rs-prev="${esc(rs.id)}" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">${icon('eye', 'h-3.5 w-3.5')}<span>预览规则</span></button>
                  <div class="flex items-center gap-1">
                    ${isRemote ? `<button type="button" data-rs-refresh="${esc(rs.id)}" title="刷新远程规则预览" aria-label="刷新远程规则预览" class="icon-btn focus-ring" ${isFetching ? 'disabled' : ''}>${icon('refresh', `h-3.5 w-3.5 ${isFetching ? 'animate-spin' : ''}`)}</button>` : ''}
                    <button type="button" data-rs-edit="${esc(rs.id)}" title="编辑" aria-label="编辑" class="icon-btn focus-ring">${icon('edit', 'h-3.5 w-3.5')}</button>
                    <button type="button" data-rs-del="${esc(rs.id)}" title="删除" aria-label="删除" class="icon-btn icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                  </div>
                </div>
              </div>`;
                })
                    .join('')}</div>`;

        region.querySelector('[data-empty-new]')?.addEventListener('click', () => openEditor());
        region.querySelectorAll('[data-rs-prev]').forEach((b) => {
            b.addEventListener('click', () => {
                const rs = items.find((x) => x.id === b.dataset.rsPrev);
                if (rs)
                    openPreview(rs);
            });
        });
        region.querySelectorAll('[data-rs-refresh]').forEach((b) => {
            b.addEventListener('click', () => {
                const rs = items.find((x) => x.id === b.dataset.rsRefresh);
                if (rs)
                    fetchRemotePreview(rs, true);
            });
        });
        region.querySelectorAll('[data-rs-edit]').forEach((b) => {
            b.addEventListener('click', () => {
                const rs = items.find((x) => x.id === b.dataset.rsEdit);
                if (rs)
                    openEditor(rs);
            });
        });
        region.querySelectorAll('[data-rs-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const rs = items.find((x) => x.id === b.dataset.rsDel);
                if (!rs)
                    return;
                openConfirm({
                    title: '删除规则集',
                    description: `确认删除规则集「${rs.name}」？若已被规则方案引用，删除后对应规则方案将无法解析该规则集。`,
                    onConfirm: async () => {
                        await api.deleteRuleset(rs.id);
                        delete previewCache[rs.id];
                        savePreviewCache(previewCache);
                        ctx.toast('规则集已删除');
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
            const res = await api.listRulesets();
            if (ctx.isAlive && !ctx.isAlive())
                return;
            items = res;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            ctx.toast(err instanceof Error ? err.message : '加载规则集失败', true);
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            loading = false;
            render();
            fetchAllRemotePreviews();
        }
    };

    load();
}
