import { api } from '../core/api.js';
import { mountProcessingStepsEditor } from '../core/steps.js';
import { esc } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openConfirm, openDrawer, openModal } from '../core/overlays.js';
import { renderEmptyState, renderProtocolBadge, renderSkeletonGrid, renderStatelessGuard, renderTrafficBar, } from '../core/widgets.js';
export function mountCollectionsPage(container, ctx) {
    const status = ctx.getStatus();
    if (status.online && status.mode === 'stateless') {
        container.innerHTML = renderStatelessGuard('组合订阅');
        container.querySelector('[data-go-converter]')?.addEventListener('click', () => ctx.navigate('converter'));
        return;
    }
    let cols = [];
    let subs = [];
    let savedScripts = [];
    let loading = true;
    let query = '';
    const subName = (id) => subs.find((s) => s.id === id)?.name || id;
    const openEditor = (col) => {
        const editingId = col ? col.id : null;
        let name = col?.name || '';
        let subIDs = col ? [...(col.subscription_ids || [])] : [];
        let steps = col?.operators
            ? col.operators.map((s) => ({ ...s }))
            : [{ type: 'dedup', enabled: true }];
        openDrawer({
            title: editingId ? '编辑组合订阅' : '新建组合订阅',
            subtitle: '组合订阅只负责多源聚合与组合级节点处理，不绑定规则方案',
            footerHtml: `
        <button type="button" data-d-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
        <button type="button" data-d-save class="btn-primary h-9 px-4 text-xs font-medium">保存组合</button>
      `,
            onMount: (body, footer, close) => {
                const renderForm = () => {
                    const selectedRows = subIDs.map((id, idx) => ({
                        id,
                        idx,
                        selected: true,
                        label: subName(id),
                    }));
                    const unselectedRows = subs
                        .filter((s) => !subIDs.includes(s.id))
                        .map((s) => ({
                        id: s.id,
                        idx: -1,
                        selected: false,
                        label: s.name,
                    }));
                    const allRowsHtml = [...selectedRows, ...unselectedRows]
                        .map((row, rowIdx) => `
              <div class="flex items-center justify-between gap-2 px-3.5 py-2.5 text-xs ${rowIdx > 0 ? 'border-t' : ''}"
                style="border-color: var(--border-subtle); ${row.selected ? 'background-color: var(--bg-elevated);' : ''}">
                <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2.5">
                  <input type="checkbox" data-toggle-sub="${esc(row.id)}" ${row.selected ? 'checked' : ''} class="accent-indigo-600" />
                  ${row.selected
                        ? `<span class="shrink-0 rounded-md px-1.5 py-0.5 text-[11px] font-semibold tabular-nums" style="background-color: var(--accent-tint); color: var(--accent-primary);">#${row.idx + 1}</span>`
                        : ''}
                  <span class="truncate ${row.selected ? 'font-medium' : ''}" style="color: ${row.selected ? 'var(--text-primary)' : 'var(--text-secondary)'};">${esc(row.label)}</span>
                </label>
                ${row.selected
                        ? `<div class="flex shrink-0 items-center gap-1">
                        <button type="button" data-mv-up="${row.idx}" ${row.idx === 0 ? 'disabled' : ''} title="上移" aria-label="上移" class="icon-btn-sm focus-ring">${icon('arrowUp', 'h-3.5 w-3.5')}</button>
                        <button type="button" data-mv-dn="${row.idx}" ${row.idx === subIDs.length - 1 ? 'disabled' : ''} title="下移" aria-label="下移" class="icon-btn-sm focus-ring">${icon('arrowDown', 'h-3.5 w-3.5')}</button>
                      </div>`
                        : ''}
              </div>`)
                        .join('');
                    body.innerHTML = `
            <div class="space-y-5">
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">组合名称 *</label>
                <input type="text" data-c-name placeholder="例如: 主力全节点聚合" value="${esc(name)}" class="input-base h-9 w-full px-3 text-xs" />
              </div>

              <div class="space-y-2.5">
                <div class="flex items-center justify-between gap-2">
                  <label class="text-xs font-medium" style="color: var(--text-secondary);">上游订阅编排 *</label>
                  <span class="text-xs tabular-nums" style="color: var(--text-secondary);">已选 ${subIDs.length} / ${subs.length} (按合并顺序)</span>
                </div>
                ${subs.length === 0
                        ? `<div class="rounded-[10px] border border-dashed p-4 text-center text-xs" style="border-color: var(--border-strong); color: var(--text-muted);">暂无可用订阅，请先在「订阅管理」中创建订阅。</div>`
                        : `<div class="overflow-hidden rounded-[10px] border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${allRowsHtml}</div>`}
              </div>

              <div class="border-t pt-4" style="border-color: var(--border-subtle);" data-c-steps></div>
            </div>
          `;
                    body.querySelector('[data-c-name]')?.addEventListener('input', (e) => {
                        name = e.target.value;
                    });
                    body.querySelectorAll('[data-toggle-sub]').forEach((cb) => {
                        cb.addEventListener('change', () => {
                            const id = cb.dataset.toggleSub || '';
                            subIDs = subIDs.includes(id)
                                ? subIDs.filter((x) => x !== id)
                                : [...subIDs, id];
                            renderForm();
                        });
                    });
                    body.querySelectorAll('[data-mv-up]').forEach((b) => {
                        b.addEventListener('click', () => {
                            const idx = Number(b.dataset.mvUp);
                            if (idx <= 0)
                                return;
                            const [item] = subIDs.splice(idx, 1);
                            subIDs.splice(idx - 1, 0, item);
                            renderForm();
                        });
                    });
                    body.querySelectorAll('[data-mv-dn]').forEach((b) => {
                        b.addEventListener('click', () => {
                            const idx = Number(b.dataset.mvDn);
                            if (idx >= subIDs.length - 1)
                                return;
                            const [item] = subIDs.splice(idx, 1);
                            subIDs.splice(idx + 1, 0, item);
                            renderForm();
                        });
                    });
                    const stepsMount = body.querySelector('[data-c-steps]');
                    mountProcessingStepsEditor(stepsMount, steps, savedScripts, (next) => {
                        steps = next;
                    });
                };
                renderForm();
                footer.querySelector('[data-d-cancel]')?.addEventListener('click', close);
                const saveBtn = footer.querySelector('[data-d-save]');
                saveBtn.addEventListener('click', async () => {
                    if (!name.trim())
                        return ctx.toast('请填写组合名称', true);
                    if (subIDs.length === 0)
                        return ctx.toast('请至少选择一个上游订阅', true);
                    saveBtn.disabled = true;
                    saveBtn.textContent = '保存中...';
                    const payload = {
                        name: name.trim(),
                        subscription_ids: subIDs,
                        operators: steps,
                    };
                    try {
                        if (editingId) {
                            await api.updateCollection(editingId, payload);
                            ctx.toast('组合订阅已更新');
                        }
                        else {
                            await api.createCollection(payload);
                            ctx.toast('组合订阅已创建');
                        }
                        close();
                        load();
                    }
                    catch (err) {
                        ctx.toast(err instanceof Error ? err.message : '保存失败', true);
                        saveBtn.disabled = false;
                        saveBtn.textContent = '保存组合';
                    }
                });
            },
        });
    };
    const openPreview = (col) => {
        openModal({
            title: `组合订阅节点预览：${col.name}`,
            maxWidth: 'max-w-3xl',
            bodyHtml: `<div class="py-12 text-center text-xs" style="color: var(--text-secondary);">正在聚合上游订阅并执行组合级节点处理...</div>`,
            onMount: async (body, close) => {
                try {
                    const data = await api.previewCollection(col.id);
                    let filter = '';
                    const renderRows = () => {
                        const q = filter.trim().toLowerCase();
                        const all = data.proxies || [];
                        const nodes = all.filter((n) => !q ||
                            n.name.toLowerCase().includes(q) ||
                            n.type.toLowerCase().includes(q) ||
                            (n.source || '').toLowerCase().includes(q) ||
                            n.server.toLowerCase().includes(q));
                        const countEl = body.querySelector('[data-p-count]');
                        if (countEl) {
                            countEl.textContent = `显示 ${nodes.length} / ${all.length}`;
                        }
                        const tbody = body.querySelector('[data-p-tbody]');
                        if (!tbody)
                            return;
                        tbody.innerHTML = nodes.length === 0
                            ? `<tr><td colspan="5" class="py-10 text-center text-xs" style="color: var(--text-muted);">没有匹配的节点</td></tr>`
                            : nodes
                                .map((n) => `<tr>
                            <td>${renderProtocolBadge(n.type)}</td>
                            <td class="font-medium" style="color: var(--text-primary);">${esc(n.name)}</td>
                            <td class="text-xs" style="color: var(--text-secondary);">${esc(n.source || '-')}</td>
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
                      聚合 ${data.raw_count} → 输出 <span style="color: var(--accent-cyan);">${data.processed_count}</span>
                    </div>
                  </div>
                  <div class="rounded-xl border p-3.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <div class="mb-1 text-xs" style="color: var(--text-secondary);">汇总流量与有效期</div>
                    ${data.sub_info?.has_data ? renderTrafficBar(data.sub_info) : `<div class="text-xs" style="color: var(--text-muted);">上游未返回 Subscription-Userinfo</div>`}
                  </div>
                </div>
                <div class="flex items-center gap-3">
                  <div class="relative min-w-0 flex-1">
                    <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
                    <input type="text" data-p-filter placeholder="按节点名称、协议、来源或服务器地址筛选..." value="${esc(filter)}" class="input-base h-9 w-full pl-8 pr-3 text-xs" />
                  </div>
                  <span data-p-count class="shrink-0 text-xs font-medium tabular-nums" style="color: var(--text-secondary);"></span>
                </div>
                <div class="max-h-[380px] overflow-auto rounded-[10px] border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th>协议</th>
                        <th>节点名称</th>
                        <th>来源</th>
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
          <div class="relative">
            <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
            <input type="text" data-q-input placeholder="搜索组合订阅名称..." value="${esc(query)}" class="input-base h-9 w-56 pl-8 pr-3 text-xs sm:w-64" />
          </div>
          <button type="button" data-new-col class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
            ${icon('plus', 'h-3.5 w-3.5')}<span>新建组合</span>
          </button>
        </div>
        <div data-list-region></div>
      </div>
    `;
        container.querySelector('[data-q-input]')?.addEventListener('input', (e) => {
            query = e.target.value;
            renderList();
        });
        container.querySelector('[data-new-col]')?.addEventListener('click', () => openEditor());
    };
    const renderList = () => {
        renderShell();
        const region = container.querySelector('[data-list-region]');
        if (!region)
            return;
        const q = query.trim().toLowerCase();
        const filtered = q ? cols.filter((c) => c.name.toLowerCase().includes(q)) : cols;
        region.innerHTML = loading
            ? renderSkeletonGrid(4)
            : filtered.length === 0
                ? renderEmptyState({
                    iconHtml: icon('layers', 'h-5 w-5'),
                    title: cols.length === 0 ? '尚未创建任何组合订阅' : '没有匹配的组合订阅',
                    description: '将多个单源订阅按序聚合，并配置跨源去重、排序等组合级节点处理；规则方案绑定统一在「分享链接」完成。',
                    actionsHtml: cols.length === 0
                        ? `<button type="button" data-empty-new class="btn-primary h-9 px-4 text-xs font-medium">+ 新建组合订阅</button>`
                        : '',
                })
                : `<div class="grid gap-4 md:grid-cols-2">${filtered
                    .map((col) => `
            <div class="card-interactive flex flex-col justify-between p-5">
              <div class="space-y-3">
                <div class="flex items-start justify-between gap-3">
                  <h2 class="truncate text-[15px] font-semibold">${esc(col.name)}</h2>
                  <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-medium tabular-nums"
                    style="background-color: var(--bg-elevated); color: var(--text-secondary);">
                    ${col.operators?.length || 0} 步处理
                  </span>
                </div>
                <div class="flex flex-wrap gap-1.5">
                  ${col.subscription_ids
                    .map((id, idx) => `<span class="rounded-md border px-2 py-0.5 text-xs tabular-nums" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">#${idx + 1} ${esc(subName(id))}</span>`)
                    .join('')}
                </div>
              </div>
              <div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t pt-3" style="border-color: var(--border-subtle);">
                <div class="flex items-center gap-1.5">
                  <button type="button" data-col-prev="${esc(col.id)}" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">${icon('eye', 'h-3.5 w-3.5')}<span>预览节点</span></button>
                  <button type="button" data-col-share="${esc(col.id)}" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">${icon('share', 'h-3.5 w-3.5')}<span>生成分享</span></button>
                </div>
                <div class="flex items-center gap-1">
                  <button type="button" data-col-edit="${esc(col.id)}" title="编辑" aria-label="编辑" class="icon-btn focus-ring">${icon('edit', 'h-3.5 w-3.5')}</button>
                  <button type="button" data-col-del="${esc(col.id)}" title="删除" aria-label="删除" class="icon-btn icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                </div>
              </div>
            </div>`)
                    .join('')}</div>`;
        region.querySelector('[data-empty-new]')?.addEventListener('click', () => openEditor());
        region.querySelectorAll('[data-col-prev]').forEach((b) => {
            b.addEventListener('click', () => {
                const c = cols.find((x) => x.id === b.dataset.colPrev);
                if (c)
                    openPreview(c);
            });
        });
        region.querySelectorAll('[data-col-share]').forEach((b) => {
            b.addEventListener('click', () => ctx.navigate('shares', { type: 'create-share', resourceType: 'collection', resourceId: b.dataset.colShare }));
        });
        region.querySelectorAll('[data-col-edit]').forEach((b) => {
            b.addEventListener('click', () => {
                const c = cols.find((x) => x.id === b.dataset.colEdit);
                if (c)
                    openEditor(c);
            });
        });
        region.querySelectorAll('[data-col-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const c = cols.find((x) => x.id === b.dataset.colDel);
                if (!c)
                    return;
                openConfirm({
                    title: '删除组合订阅',
                    description: `确认删除组合订阅「${c.name}」？已绑定该组合的分享链接将随之失效。`,
                    onConfirm: async () => {
                        await api.deleteCollection(c.id);
                        ctx.toast('组合订阅已删除');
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
            const [c, s, ops] = await Promise.all([
                api.listCollections(),
                api.listSubscriptions(),
                api.listOperators().catch(() => []),
            ]);
            if (ctx.isAlive && !ctx.isAlive()) return;
            cols = c;
            subs = s;
            savedScripts = ops;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive()) return;
            ctx.toast(err instanceof Error ? err.message : '加载组合订阅失败', true);
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive()) return;
            loading = false;
            render();
        }
    };
    load();
}
