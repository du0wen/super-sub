import { api } from '../core/api.js';
import { copyToClipboard, esc } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openConfirm, openDrawer } from '../core/overlays.js';
import { renderEmptyState, renderSkeletonGrid, renderStatelessGuard, } from '../core/widgets.js';
const SCRIPT_TEMPLATES = {
    js_operator: `function operator(proxies, args) {\n  return proxies.map(function(p) {\n    p.name = p.name + " [VIP]";\n    return p;\n  });\n}`,
    js_filter: `function operator(proxies, args) {\n  return proxies.filter(function(p) {\n    return p.type !== "ss";\n  });\n}`,
    custom: `function operator(proxies, args) {\n  // 自定义脚本：自由组合过滤、改写与排序逻辑\n  return proxies;\n}`,
};
const KIND_LABELS = {
    js_operator: { label: '节点改写', bg: 'rgba(6, 182, 212, 0.14)', color: 'var(--accent-cyan)' },
    js_filter: { label: '节点过滤', bg: 'var(--status-warning-soft)', color: 'var(--status-warning)' },
    custom: { label: '自定义', bg: 'var(--accent-tint)', color: 'var(--accent-primary)' },
    builtin: { label: '通用预设', bg: 'var(--bg-elevated)', color: 'var(--text-secondary)' },
};
function buildCodePreview(scriptText) {
    const raw = (scriptText || '').trimEnd();
    if (!raw)
        return { text: '// 暂无脚本内容', lineCount: 0 };
    const lines = raw.split('\n');
    const previewLines = lines.slice(0, 4);
    if (lines.length > 4)
        previewLines.push('...');
    return { text: previewLines.join('\n'), lineCount: lines.length };
}
export function mountScriptsPage(container, ctx) {
    const status = ctx.getStatus();
    if (status.online && status.mode === 'stateless') {
        container.innerHTML = renderStatelessGuard('脚本管理');
        container.querySelector('[data-go-converter]')?.addEventListener('click', () => ctx.navigate('converter'));
        return;
    }
    let items = [];
    let loading = true;
    let query = '';
    let kindFilter = 'all';
    const openEditor = (item) => {
        const editingId = item ? item.id : null;
        let name = item?.name || '';
        let purpose = item?.kind === 'js_filter' || item?.kind === 'custom' ? item.kind : 'js_operator';
        let description = item?.description || '';
        let scriptBody = item?.spec?.script || SCRIPT_TEMPLATES[purpose];
        openDrawer({
            title: editingId ? '编辑脚本' : '新建脚本',
            subtitle: '支持在订阅管理与组合订阅的「节点处理」中一键引入',
            footerHtml: `
        <button type="button" data-d-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
        <button type="button" data-d-save class="btn-primary h-9 px-4 text-xs font-medium">保存脚本</button>
      `,
            onMount: (body, footer, close) => {
                const renderForm = () => {
                    body.innerHTML = `
            <div class="space-y-4">
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">脚本名称 *</label>
                <input type="text" data-sc-name placeholder="例如: 节点倍率标注与清洗" value="${esc(name)}" class="input-base h-9 w-full px-3 text-xs" />
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">用途类型（仅用于分类展示与筛选）</label>
                <div class="grid grid-cols-3 gap-1 rounded-[10px] border p-1" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                  ${[
                        { id: 'js_operator', label: '节点改写脚本' },
                        { id: 'js_filter', label: '节点过滤脚本' },
                        { id: 'custom', label: '自定义脚本' },
                    ]
                        .map((t) => `<button type="button" data-sc-purpose="${t.id}" class="h-8 rounded-lg text-xs font-medium transition"
                        style="${purpose === t.id ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">${t.label}</button>`)
                        .join('')}
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">备注说明</label>
                <input type="text" data-sc-desc placeholder="简述脚本用途与预期效果（可选）" value="${esc(description)}" class="input-base h-9 w-full px-3 text-xs" />
              </div>

              <div class="flex items-start gap-2 rounded-[10px] border px-3 py-2.5 text-xs" style="background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);">
                <span class="mt-0.5 shrink-0" style="color: var(--accent-cyan);">${icon('info', 'h-3.5 w-3.5')}</span>
                <div class="space-y-0.5 leading-relaxed">
                  <div>入口函数：<code class="mono mx-1" style="color: var(--text-primary);">function operator(proxies, args)</code></div>
                  <div style="color: var(--text-muted);">可用节点字段：<code>p.name</code>、<code>p.type</code>、<code>p.server</code>、<code>p.port</code>、<code>p.udp</code>、<code>p.tfo</code></div>
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">JavaScript 脚本代码 *</label>
                <textarea rows="13" data-sc-code class="input-base mono w-full px-3 py-2.5 text-[12.5px] leading-relaxed">${esc(scriptBody)}</textarea>
              </div>
            </div>
          `;
                    body.querySelector('[data-sc-name]')?.addEventListener('input', (e) => {
                        name = e.target.value;
                    });
                    body.querySelector('[data-sc-desc]')?.addEventListener('input', (e) => {
                        description = e.target.value;
                    });
                    body.querySelector('[data-sc-code]')?.addEventListener('input', (e) => {
                        scriptBody = e.target.value;
                    });
                    body.querySelectorAll('[data-sc-purpose]').forEach((b) => {
                        b.addEventListener('click', () => {
                            const next = b.dataset.scPurpose;
                            const prevTpl = SCRIPT_TEMPLATES[purpose];
                            purpose = next;
                            if (!scriptBody.trim() || scriptBody.trim() === prevTpl.trim()) {
                                scriptBody = SCRIPT_TEMPLATES[next];
                            }
                            renderForm();
                        });
                    });
                };
                renderForm();
                footer.querySelector('[data-d-cancel]')?.addEventListener('click', close);
                const saveBtn = footer.querySelector('[data-d-save]');
                saveBtn.addEventListener('click', async () => {
                    if (!name.trim())
                        return ctx.toast('请填写脚本名称', true);
                    if (!scriptBody.trim())
                        return ctx.toast('请填写脚本代码内容', true);
                    saveBtn.disabled = true;
                    saveBtn.textContent = '保存中...';
                    const payload = {
                        name: name.trim(),
                        kind: purpose,
                        description: description.trim() || undefined,
                        spec: { type: purpose, script: scriptBody, enabled: true },
                    };
                    try {
                        if (editingId) {
                            await api.updateOperator(editingId, payload);
                            ctx.toast('脚本已更新');
                        }
                        else {
                            await api.createOperator(payload);
                            ctx.toast('脚本已保存');
                        }
                        close();
                        load();
                    }
                    catch (err) {
                        ctx.toast(err instanceof Error ? err.message : '保存脚本失败', true);
                        saveBtn.disabled = false;
                        saveBtn.textContent = '保存脚本';
                    }
                });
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
              <input type="text" data-q-input placeholder="搜索脚本名称或说明..." value="${esc(query)}" class="input-base h-9 w-56 pl-8 pr-3 text-xs sm:w-64" />
            </div>
            <div class="flex flex-wrap items-center rounded-[10px] border p-1" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
              ${[
            { id: 'all', label: '全部' },
            { id: 'js_operator', label: '节点改写脚本' },
            { id: 'js_filter', label: '节点过滤脚本' },
            { id: 'custom', label: '自定义脚本' },
        ]
            .map((f) => `<button type="button" data-kf="${f.id}" class="h-7 rounded-lg px-2.5 text-xs font-medium transition"
                    style="${kindFilter === f.id ? 'background-color: var(--accent-tint); color: var(--accent-primary);' : 'color: var(--text-secondary);'}">${f.label}</button>`)
            .join('')}
            </div>
          </div>
          <button type="button" data-new-sc class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
            ${icon('plus', 'h-3.5 w-3.5')}<span>新建脚本</span>
          </button>
        </div>
        <div data-list-region></div>
      </div>
    `;
        container.querySelector('[data-q-input]')?.addEventListener('input', (e) => {
            query = e.target.value;
            renderList();
        });
        container.querySelectorAll('[data-kf]').forEach((b) => {
            b.addEventListener('click', () => {
                kindFilter = b.dataset.kf;
                container.querySelectorAll('[data-kf]').forEach((pill) => {
                    const active = pill.dataset.kf === kindFilter;
                    pill.style.backgroundColor = active ? 'var(--accent-tint)' : '';
                    pill.style.color = active ? 'var(--accent-primary)' : 'var(--text-secondary)';
                });
                renderList();
            });
        });
        container.querySelector('[data-new-sc]')?.addEventListener('click', () => openEditor());
    };
    const renderList = () => {
        renderShell();
        const region = container.querySelector('[data-list-region]');
        if (!region)
            return;
        const q = query.trim().toLowerCase();
        const filtered = items.filter((it) => {
            if (kindFilter !== 'all' && it.kind !== kindFilter)
                return false;
            if (q && !it.name.toLowerCase().includes(q) && !(it.description || '').toLowerCase().includes(q))
                return false;
            return true;
        });
        region.innerHTML = loading
            ? renderSkeletonGrid(4)
            : filtered.length === 0
                ? renderEmptyState({
                    iconHtml: icon('code', 'h-5 w-5'),
                    title: items.length === 0 ? '脚本库为空' : '没有匹配的脚本',
                    description: '在这里编写可复用的节点改写、节点过滤或自定义脚本，随后可在「订阅管理」与「组合订阅」的节点处理中一键引入。',
                    actionsHtml: items.length === 0
                        ? `<button type="button" data-empty-new class="btn-primary h-9 px-4 text-xs font-medium">+ 新建第一个脚本</button>`
                        : '',
                })
                : `<div class="grid gap-4 md:grid-cols-2">${filtered
                    .map((item) => {
                    const badge = KIND_LABELS[item.kind] || KIND_LABELS.custom;
                    const scriptText = item.spec?.script || '';
                    const preview = buildCodePreview(scriptText);
                    const desc = (item.description || '').trim();
                    return `
                <div class="card-interactive flex flex-col justify-between p-5">
                  <div>
                    <div class="flex items-start justify-between gap-3">
                      <div class="min-w-0">
                        <div class="flex items-center gap-2">
                          <h2 class="truncate text-[15px] font-semibold">${esc(item.name)}</h2>
                          <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-semibold" style="background-color: ${badge.bg}; color: ${badge.color};">${badge.label}</span>
                        </div>
                        ${desc ? `<p class="mt-1 line-clamp-2 text-xs" style="color: var(--text-secondary);">${esc(desc)}</p>` : ''}
                      </div>
                      <div class="flex shrink-0 items-center gap-1">
                        <button type="button" data-sc-copy="${esc(item.id)}" title="复制代码" aria-label="复制代码" class="icon-btn focus-ring">${icon('copy', 'h-3.5 w-3.5')}</button>
                        <button type="button" data-sc-edit="${esc(item.id)}" title="编辑" aria-label="编辑" class="icon-btn focus-ring">${icon('edit', 'h-3.5 w-3.5')}</button>
                        <button type="button" data-sc-del="${esc(item.id)}" title="删除" aria-label="删除" class="icon-btn icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                      </div>
                    </div>
                    <pre class="mono mt-3 overflow-hidden rounded-[10px] border px-3 py-2.5 text-[11px] leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle); color: var(--text-secondary); white-space: pre; text-overflow: ellipsis;">${esc(preview.text)}</pre>
                  </div>
                  <div class="mt-3 flex items-center justify-between text-[11px] tabular-nums" style="color: var(--text-muted);">
                    <span>${preview.lineCount} 行 · ${scriptText.length} 字符</span>
                    <span>${item.updated_at ? `更新于 ${new Date(item.updated_at).toLocaleString()}` : '已保存脚本'}</span>
                  </div>
                </div>`;
                })
                    .join('')}</div>`;
        region.querySelector('[data-empty-new]')?.addEventListener('click', () => openEditor());
        region.querySelectorAll('[data-sc-copy]').forEach((b) => {
            b.addEventListener('click', async () => {
                const it = items.find((x) => x.id === b.dataset.scCopy);
                const code = it?.spec?.script || '';
                if (!code)
                    return;
                await copyToClipboard(code);
                b.style.borderColor = 'var(--status-success)';
                b.style.color = 'var(--status-success)';
                b.style.backgroundColor = 'var(--status-success-soft)';
                b.innerHTML = icon('check', 'h-3.5 w-3.5');
                ctx.toast('脚本代码已复制');
                setTimeout(() => {
                    b.style.borderColor = '';
                    b.style.color = '';
                    b.style.backgroundColor = '';
                    b.innerHTML = icon('copy', 'h-3.5 w-3.5');
                }, 1500);
            });
        });
        region.querySelectorAll('[data-sc-edit]').forEach((b) => {
            b.addEventListener('click', () => {
                const it = items.find((x) => x.id === b.dataset.scEdit);
                if (it)
                    openEditor(it);
            });
        });
        region.querySelectorAll('[data-sc-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const it = items.find((x) => x.id === b.dataset.scDel);
                if (!it)
                    return;
                openConfirm({
                    title: '删除脚本',
                    description: `确认删除脚本「${it.name}」？已引入该脚本的订阅步骤副本不受影响，但后续无法从脚本库继续引入。`,
                    onConfirm: async () => {
                        await api.deleteOperator(it.id);
                        ctx.toast('脚本已删除');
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
            const res = await api.listOperators();
            if (ctx.isAlive && !ctx.isAlive()) return;
            items = res;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive()) return;
            ctx.toast(err instanceof Error ? err.message : '加载脚本库失败', true);
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive()) return;
            loading = false;
            render();
        }
    };
    load();
}
