import { api } from '../core/api.js';
import { bindCopyButtons, esc, renderCopyButton } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openConfirm, openModal } from '../core/overlays.js';
import { applyCommonTemplateConfig, extractCommonTemplateConfig } from '../core/template_sync.js';
import { renderEmptyState, renderSkeletonGrid, renderStatelessGuard } from '../core/widgets.js';

const DEFAULT_PROFILE = {
    name: '新规则方案',
    groups: [
        { name: '节点选择', type: 'select', proxies: ['自动选择', 'DIRECT'] },
        {
            name: '自动选择',
            type: 'url-test',
            url: 'http://www.gstatic.com/generate_204',
            interval: 300,
            tolerance: 50,
        },
    ],
    rulesets: [{ group: 'DIRECT', source: 'GEOIP,CN', format: 'inline' }],
    base_templates: {},
};
const TEMPLATE_CLIENTS = ['mihomo', 'singbox', 'surge', 'quanx'];
function getRefRulesetIDs(r) {
    const out = [];
    if (r?.ruleset_id)
        out.push(r.ruleset_id);
    if (Array.isArray(r?.ruleset_ids)) {
        for (const id of r.ruleset_ids) {
            if (id && !out.includes(id))
                out.push(id);
        }
    }
    return out;
}
function isLibraryRef(r) {
    return Boolean(r?.ruleset_id) || Array.isArray(r?.ruleset_ids);
}
function bindDragReorder(containerEl, itemSelector, list, onReordered) {
    if (!containerEl || !Array.isArray(list) || list.length < 2)
        return;
    const cards = Array.from(containerEl.querySelectorAll(itemSelector));
    let dragIdx = -1;

    const clearIndicators = () => {
        cards.forEach((c) => c.classList.remove('drag-item-dragging', 'drag-over-top', 'drag-over-bottom'));
    };

    cards.forEach((card, idx) => {
        const handle = card.querySelector('[data-drag-handle]');
        if (handle) {
            handle.addEventListener('mousedown', () => {
                card.draggable = true;
            });
            handle.addEventListener('mouseup', () => {
                card.draggable = false;
            });
        }
        card.addEventListener('dragstart', (e) => {
            dragIdx = idx;
            card.classList.add('drag-item-dragging');
            if (e.dataTransfer) {
                e.dataTransfer.effectAllowed = 'move';
                e.dataTransfer.setData('text/plain', String(idx));
            }
        });
        card.addEventListener('dragover', (e) => {
            if (dragIdx < 0 || dragIdx === idx)
                return;
            e.preventDefault();
            if (e.dataTransfer)
                e.dataTransfer.dropEffect = 'move';
            const rect = card.getBoundingClientRect();
            const isTop = e.clientY - rect.top < rect.height / 2;
            cards.forEach((c) => c.classList.remove('drag-over-top', 'drag-over-bottom'));
            card.classList.add(isTop ? 'drag-over-top' : 'drag-over-bottom');
        });
        card.addEventListener('dragleave', (e) => {
            if (!card.contains(e.relatedTarget)) {
                card.classList.remove('drag-over-top', 'drag-over-bottom');
            }
        });
        card.addEventListener('drop', (e) => {
            e.preventDefault();
            if (dragIdx < 0 || dragIdx === idx) {
                clearIndicators();
                return;
            }
            const rect = card.getBoundingClientRect();
            const insertBefore = e.clientY - rect.top < rect.height / 2;
            let targetIdx = insertBefore ? idx : idx + 1;
            const [moved] = list.splice(dragIdx, 1);
            if (dragIdx < targetIdx)
                targetIdx -= 1;
            list.splice(targetIdx, 0, moved);
            dragIdx = -1;
            clearIndicators();
            onReordered();
        });
        card.addEventListener('dragend', () => {
            card.draggable = false;
            dragIdx = -1;
            clearIndicators();
        });
    });
}
const BASE_TEMPLATE_PRESETS = {
    mihomo: `mixed-port: 7890
allow-lan: true
mode: rule
log-level: info
ipv6: false
unified-delay: true
tcp-concurrent: true
dns:
  enable: true
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  nameserver:
    - https://dns.alidns.com/dns-query
    - https://doh.pub/dns-query
tun:
  enable: false
  stack: system
  auto-route: true`,
    singbox: `{
  "log": {
    "level": "info",
    "timestamp": true
  },
  "dns": {
    "servers": [
      { "tag": "local", "address": "223.5.5.5", "detour": "direct" },
      { "tag": "remote", "address": "https://1.1.1.1/dns-query" }
    ]
  },
  "inbounds": [
    {
      "type": "mixed",
      "tag": "mixed-in",
      "listen": "127.0.0.1",
      "listen_port": 2080
    }
  ],
  "route": {
    "auto_detect_interface": true
  }
}`,
    surge: `[General]
loglevel = notify
dns-server = system, 223.5.5.5, 119.29.29.29
skip-proxy = 127.0.0.1, 192.168.0.0/16, 10.0.0.0/8, 172.16.0.0/12, localhost, *.local
ipv6 = false`,
    quanx: `[general]
server_check_url=http://www.gstatic.com/generate_204
geo_location_checker=http://ip-api.com/json/?lang=zh-CN
network_check_url=http://www.baidu.com/

[dns]
server=223.5.5.5
server=119.29.29.29
server=8.8.8.8
server=1.1.1.1`,
};
function fillDefaultBaseTemplates(base) {
    const out = { ...(base || {}) };
    for (const c of TEMPLATE_CLIENTS) {
        if (!String(out[c] || '').trim()) {
            out[c] = BASE_TEMPLATE_PRESETS[c] || '';
        }
    }
    return out;
}

export function mountProfilesPage(container, ctx, autoOpenImport = false) {
    const status = ctx.getStatus();
    if (status.online && status.mode === 'stateless') {
        container.innerHTML = renderStatelessGuard('规则方案');
        container.querySelector('[data-go-converter]')?.addEventListener('click', () => ctx.navigate('converter'));
        return;
    }

    let items = [];
    let savedRulesets = [];
    let savedSubs = [];
    let savedCols = [];
    let loading = true;
    let query = '';
    let expandedId = null;
    let draft = null;

    const openInlineEditor = (saved) => {
        if (saved && expandedId === saved.id) {
            expandedId = null;
            draft = null;
            renderList();
            return;
        }
        const profileObj = JSON.parse(JSON.stringify(saved
            ? {
                name: saved.profile?.name || saved.name,
                groups: saved.profile?.groups || [],
                rulesets: saved.profile?.rulesets || [],
                base_templates: fillDefaultBaseTemplates(saved.profile?.base_templates),
            }
            : {
                ...DEFAULT_PROFILE,
                base_templates: fillDefaultBaseTemplates(DEFAULT_PROFILE.base_templates),
            }));
        expandedId = saved ? saved.id : '__new__';
        draft = {
            editingId: saved ? saved.id : null,
            name: saved?.name || DEFAULT_PROFILE.name,
            profile: profileObj,
            activeTab: 'groups',
            selectedClient: 'mihomo',
            previewTarget: 'mihomo',
            previewSource: '',
            previewExpand: true,
            previewLoading: false,
            previewError: '',
            previewResult: null,
        };
        renderList();
    };

    const openCloneEditor = (saved) => {
        if (!saved)
            return;
        const cloneName = `${saved.name || saved.profile?.name || '方案'} - 副本`;
        const profileObj = JSON.parse(JSON.stringify({
            name: cloneName,
            groups: saved.profile?.groups || [],
            rulesets: saved.profile?.rulesets || [],
            base_templates: fillDefaultBaseTemplates(saved.profile?.base_templates),
        }));
        expandedId = '__new__';
        draft = {
            editingId: null,
            name: cloneName,
            profile: profileObj,
            activeTab: 'groups',
            selectedClient: 'mihomo',
            previewTarget: 'mihomo',
            previewSource: '',
            previewExpand: true,
            previewLoading: false,
            previewError: '',
            previewResult: null,
        };
        renderList();
        ctx.toast(`已复制「${saved.name}」为新建草稿，修改后点击保存即可`);
    };

    const mountInlineEditor = (hostEl) => {
        if (!hostEl || !draft)
            return;
        const renderEditor = () => {
            if (!draft)
                return;
            const profile = draft.profile;
            const groups = profile.groups || [];
            const rulesets = profile.rulesets || [];
            const baseTemplates = profile.base_templates || {};
            const groupNames = groups.map((g) => g.name).filter(Boolean);
            let tabBody = '';

            if (draft.activeTab === 'groups') {
                tabBody = `
              <div class="space-y-3">
                ${groups
                    .map((g, idx) => `
                  <div data-g-card="${idx}" class="space-y-3 rounded-lg border p-3.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <div class="flex items-center gap-2">
                      <span data-drag-handle title="拖动排序" class="drag-handle">${icon('grip', 'h-3.5 w-3.5')}</span>
                      <input type="text" data-g-name="${idx}" placeholder="策略组名称" value="${esc(g.name)}" class="input-base h-8 min-w-0 flex-1 px-2.5 text-xs font-medium" />
                      <select data-g-type="${idx}" class="input-base h-8 w-36 shrink-0 px-2 text-xs">
                        ${['select', 'url-test', 'fallback', 'load-balance', 'relay']
                            .map((t) => `<option value="${t}" ${g.type === t ? 'selected' : ''}>${t}</option>`)
                            .join('')}
                      </select>
                      <button type="button" data-g-up="${idx}" ${idx === 0 ? 'disabled' : ''} title="上移" aria-label="上移" class="icon-btn-sm focus-ring">${icon('arrowUp', 'h-3.5 w-3.5')}</button>
                      <button type="button" data-g-dn="${idx}" ${idx === groups.length - 1 ? 'disabled' : ''} title="下移" aria-label="下移" class="icon-btn-sm focus-ring">${icon('arrowDown', 'h-3.5 w-3.5')}</button>
                      <button type="button" data-g-del="${idx}" title="删除策略组" aria-label="删除策略组" class="icon-btn-sm icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                    </div>
                    <div class="grid gap-2.5 sm:grid-cols-2">
                      <div>
                        <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">引用成员（逗号分隔）</label>
                        <input type="text" data-g-proxies="${idx}" value="${esc((g.proxies || []).join(', '))}" class="input-base mono h-8 w-full px-2.5 text-xs" />
                      </div>
                      <div>
                        <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">节点正则过滤 (filter)</label>
                        <input type="text" data-g-filter="${idx}" placeholder="例如: 香港|HK" value="${esc(g.filter || '')}" class="input-base mono h-8 w-full px-2.5 text-xs" />
                      </div>
                    </div>
                    ${g.type !== 'select'
                        ? `<div class="grid gap-2.5 sm:grid-cols-3">
                            <div>
                              <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">测速 URL</label>
                              <input type="text" data-g-url="${idx}" value="${esc(g.url || '')}" class="input-base mono h-8 w-full px-2.5 text-xs" />
                            </div>
                            <div>
                              <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">间隔 (s)</label>
                              <input type="number" data-g-int="${idx}" value="${g.interval || ''}" class="input-base h-8 w-full px-2.5 text-xs tabular-nums" />
                            </div>
                            <div>
                              <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">容差 (ms)</label>
                              <input type="number" data-g-tol="${idx}" value="${g.tolerance || ''}" class="input-base h-8 w-full px-2.5 text-xs tabular-nums" />
                            </div>
                          </div>`
                        : ''}
                  </div>`)
                    .join('')}
                <button type="button" data-g-add class="btn-dashed focus-ring">${icon('plus', 'h-3.5 w-3.5')}<span>添加策略组</span></button>
              </div>
            `;
            }
            else if (draft.activeTab === 'rulesets') {
                const allTargets = [...new Set([...groupNames, 'DIRECT', 'REJECT'])];
                tabBody = `
              <div class="space-y-3">
                ${rulesets
                    .map((r, idx) => {
                    const opts = [...new Set([...allTargets, r.group].filter(Boolean))];
                    const extraList = Array.isArray(r.extra_rules) ? r.extra_rules : [];
                    const libIDs = getRefRulesetIDs(r);
                    const libMode = isLibraryRef(r);
                    const availableToAdd = savedRulesets.filter((rs) => !libIDs.includes(rs.id));
                    return `
                      <div data-r-card="${idx}" class="space-y-2.5 rounded-lg border p-3.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                        <div class="flex items-center justify-between">
                          <div class="flex items-center gap-2">
                            <span data-drag-handle title="拖动排序" class="drag-handle">${icon('grip', 'h-3.5 w-3.5')}</span>
                            <span class="text-xs font-semibold tabular-nums">规则集 #${idx + 1}</span>
                            ${libMode ? `<span class="rounded-md px-2 py-0.5 text-[11px] font-medium tabular-nums" style="background-color: rgba(6, 182, 212, 0.14); color: var(--accent-cyan);">已关联 ${libIDs.length} 个规则集</span>` : ''}
                            ${extraList.length > 0 ? `<span class="rounded-md px-2 py-0.5 text-[11px] font-medium tabular-nums" style="background-color: var(--accent-tint); color: var(--accent-primary);">已合并 ${extraList.length} 条</span>` : ''}
                          </div>
                          <div class="flex shrink-0 items-center gap-1">
                            <button type="button" data-r-up="${idx}" ${idx === 0 ? 'disabled' : ''} title="上移" aria-label="上移" class="icon-btn-sm focus-ring">${icon('arrowUp', 'h-3.5 w-3.5')}</button>
                            <button type="button" data-r-dn="${idx}" ${idx === rulesets.length - 1 ? 'disabled' : ''} title="下移" aria-label="下移" class="icon-btn-sm focus-ring">${icon('arrowDown', 'h-3.5 w-3.5')}</button>
                            <button type="button" data-r-del="${idx}" title="删除规则集" aria-label="删除规则集" class="icon-btn-sm icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                          </div>
                        </div>
                        ${libMode
                        ? `<div class="space-y-2 rounded-lg border p-3" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                            ${libIDs.length > 0
                            ? `<div class="flex flex-wrap gap-1.5">
                                ${libIDs
                                    .map((rsId) => {
                                    const found = savedRulesets.find((x) => x.id === rsId);
                                    const label = found ? found.name : rsId;
                                    const subHint = found ? (found.source_type === 'remote' ? '远程' : '自定义') : '';
                                    return `<span class="inline-flex items-center gap-1.5 rounded-md border px-2 py-1 text-xs" style="background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-primary);">
                                        <span>${esc(label)}${subHint ? ` <span style="color: var(--text-muted);">(${subHint})</span>` : ''}</span>
                                        <button type="button" data-r-rm-rs="${idx}:${esc(rsId)}" title="移除该规则集" aria-label="移除该规则集" class="inline-flex h-4 w-4 items-center justify-center rounded text-xs transition hover:opacity-80" style="color: var(--text-muted);">×</button>
                                      </span>`;
                                })
                                    .join('')}
                              </div>`
                            : `<div class="text-xs" style="color: var(--text-muted);">暂未选择规则集，请从下方追加</div>`}
                            ${availableToAdd.length > 0
                            ? `<select data-r-add-rs="${idx}" class="input-base h-8 w-full px-2.5 text-xs">
                                <option value="">+ 追加规则集到此分组...</option>
                                ${availableToAdd.map((rs) => `<option value="${esc(rs.id)}">${esc(rs.name)} (${rs.source_type === 'remote' ? '远程' : '自定义'})</option>`).join('')}
                              </select>`
                            : `<div class="text-[11px]" style="color: var(--text-muted);">规则集库中的所有规则集均已关联</div>`}
                          </div>`
                        : `<div>
                            <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">规则源 (URL 或内联规则如 GEOIP,CN)</label>
                            <input type="text" data-r-src="${idx}" value="${esc(r.source || '')}" class="input-base mono h-8 w-full px-2.5 text-xs" />
                          </div>`}
                        <div class="grid gap-2.5 sm:grid-cols-3">
                          <div>
                            <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">绑定策略组</label>
                            <select data-r-grp="${idx}" class="input-base h-8 w-full px-2 text-xs">
                              ${opts.map((gn) => `<option value="${esc(gn)}" ${r.group === gn ? 'selected' : ''}>${esc(gn)}</option>`).join('')}
                            </select>
                          </div>
                          ${libMode ? '' : `<div>
                            <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">源格式</label>
                            <select data-r-fmt="${idx}" class="input-base h-8 w-full px-2 text-xs">
                              <option value="" ${!r.format ? 'selected' : ''}>自动 / 内联</option>
                              ${['surge', 'clash-domain', 'clash-ipcidr', 'clash-classic', 'quanx']
                                .map((f) => `<option value="${f}" ${r.format === f ? 'selected' : ''}>${f}</option>`)
                                .join('')}
                            </select>
                          </div>`}
                          <div>
                            <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">模式</label>
                            <select data-r-mode="${idx}" class="input-base h-8 w-full px-2 text-xs">
                              <option value="inline" ${(r.mode || 'inline') === 'inline' ? 'selected' : ''}>inline (内联展开)</option>
                              <option value="provider" ${r.mode === 'provider' ? 'selected' : ''}>provider (远程引用)</option>
                            </select>
                          </div>
                        </div>
                        <div class="flex items-center justify-between pt-1">
                          <span class="text-xs" style="color: var(--text-secondary);">跳过 DNS 解析 (no-resolve)</span>
                          <button type="button" role="switch" aria-checked="${r.no_resolve ? 'true' : 'false'}" data-r-nr="${idx}" data-checked="${r.no_resolve ? 'true' : 'false'}" class="toggle-switch focus-ring"></button>
                        </div>
                        <div>
                          <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">合并额外规则（可选，每行一条，优先于远程规则集生效）</label>
                          <textarea rows="3" data-r-extra="${idx}" placeholder="例如:&#10;DOMAIN-SUFFIX,example.com&#10;IP-CIDR,10.10.0.0/16" class="input-base mono w-full px-2.5 py-2 text-xs">${esc(extraList.join('\n'))}</textarea>
                        </div>
                      </div>`;
                })
                    .join('')}
                <div class="flex flex-wrap items-center gap-2">
                  <div class="min-w-0 flex-1">
                    <button type="button" data-r-add class="btn-dashed focus-ring">${icon('plus', 'h-3.5 w-3.5')}<span>添加外部 / 内联规则</span></button>
                  </div>
                  ${savedRulesets.length > 0
                    ? `<select data-r-import class="btn-secondary focus-ring h-9 w-56 shrink-0 px-3 text-xs font-medium">
                        <option value="">+ 引入规则集库...</option>
                        ${savedRulesets.map((rs) => `<option value="${esc(rs.id)}">${esc(rs.name)} (${rs.source_type === 'remote' ? '远程' : '自定义'})</option>`).join('')}
                      </select>`
                    : ''}
                </div>
              </div>
            `;
            }
            else if (draft.activeTab === 'templates') {
                const curTpl = baseTemplates[draft.selectedClient] || '';
                const placeholderMap = {
                    mihomo: '留空则使用系统默认 Mihomo YAML 骨架；可点击右上角「填充参考模板」快速开始...',
                    singbox: '留空则使用系统默认 sing-box JSON 骨架；可点击右上角「填充参考模板」快速开始...',
                    surge: '留空则使用系统默认 Surge [General] 骨架；可点击右上角「填充参考模板」快速开始...',
                    quanx: '留空则使用系统默认 Quantumult X [general] 骨架；可点击右上角「填充参考模板」快速开始...',
                };
                tabBody = `
              <div class="space-y-3">
                <div class="flex items-start gap-2.5 rounded-lg border px-3.5 py-2.5 text-xs" style="background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);">
                  <span class="mt-0.5 shrink-0" style="color: var(--accent-cyan);">${icon('info', 'h-3.5 w-3.5')}</span>
                  <div class="space-y-1 leading-relaxed">
                    <div><strong style="color: var(--text-primary);">用途</strong>：自定义客户端的全局基础骨架（端口、DNS、TUN、日志等）；新建或留空保存时会自动补全默认模板。</div>
                    <div><strong style="color: var(--text-primary);">所见即所得</strong>：拉取配置时仅原样组合此处内容与节点/规则，不做隐式改写。</div>
                  </div>
                </div>
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex flex-wrap items-center gap-2">
                    ${TEMPLATE_CLIENTS.map((c) => {
                    const hasCustom = Boolean((baseTemplates[c] || '').trim());
                    return `<button type="button" data-tpl-c="${c}" class="inline-flex h-8 items-center gap-1.5 rounded-md border px-3 text-xs font-medium uppercase transition"
                        style="${draft.selectedClient === c ? 'background-color: var(--accent-tint); border-color: var(--accent-primary); color: var(--accent-primary);' : 'background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);'}">
                        <span>${c}</span>
                        ${hasCustom ? `<span class="rounded-full" style="width: 6px; height: 6px; background-color: var(--accent-cyan);" title="已自定义"></span>` : ''}
                      </button>`;
                }).join('')}
                  </div>
                  <div class="flex flex-wrap items-center gap-2">
                    <button type="button" data-tpl-sync class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">
                      ${icon('refresh', 'h-3.5 w-3.5')}<span>同步到其他平台</span>
                    </button>
                    <button type="button" data-tpl-fill class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">
                      ${icon('fileCode', 'h-3.5 w-3.5')}<span>重置为默认模板</span>
                    </button>
                    ${curTpl.trim() ? `<button type="button" data-tpl-clear class="btn-secondary focus-ring h-8 px-3 text-xs font-medium">清空</button>` : ''}
                  </div>
                </div>
                <div>
                  <label class="mb-1.5 block text-xs" style="color: var(--text-secondary);">
                    ${draft.selectedClient.toUpperCase()} 基础配置模板（${draft.selectedClient === 'mihomo' ? 'YAML' : draft.selectedClient === 'singbox' ? 'JSON' : 'INI [General]'}）
                  </label>
                  <textarea rows="12" data-tpl-body placeholder="${placeholderMap[draft.selectedClient]}" class="input-base mono w-full px-3 py-2.5 text-[12.5px] leading-relaxed">${esc(curTpl)}</textarea>
                </div>
              </div>
            `;
            }
            else {
                const res = draft.previewResult;
                const previewContent = res?.content || '';
                tabBody = `
              <div class="space-y-3">
                <div class="flex flex-wrap items-center justify-between gap-2.5">
                  <div class="flex flex-wrap items-center gap-2">
                    ${TEMPLATE_CLIENTS
                        .map((c) => `<button type="button" data-prev-target="${c}" class="h-8 rounded-md border px-3 text-xs font-medium uppercase transition"
                          style="${draft.previewTarget === c ? 'background-color: var(--accent-tint); border-color: var(--accent-primary); color: var(--accent-primary);' : 'background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);'}">${c}</button>`)
                        .join('')}
                  </div>
                  <div class="flex flex-wrap items-center gap-2">
                    <select data-prev-source class="input-base h-8 px-2.5 text-xs">
                      <option value="" ${draft.previewSource === '' ? 'selected' : ''}>节点源：内置示例节点 (5)</option>
                      ${savedSubs.map((s) => `<option value="subscription:${esc(s.id)}" ${draft.previewSource === `subscription:${s.id}` ? 'selected' : ''}>订阅：${esc(s.name)}</option>`).join('')}
                      ${savedCols.map((c) => `<option value="collection:${esc(c.id)}" ${draft.previewSource === `collection:${c.id}` ? 'selected' : ''}>组合：${esc(c.name)}</option>`).join('')}
                    </select>
                    <label class="flex cursor-pointer items-center gap-1.5 text-xs" style="color: var(--text-secondary);">
                      <input type="checkbox" data-prev-expand ${draft.previewExpand ? 'checked' : ''} class="accent-indigo-600" />
                      <span>展开规则</span>
                    </label>
                    <button type="button" data-prev-run ${draft.previewLoading ? 'disabled' : ''} class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">
                      ${icon('refresh', `h-3.5 w-3.5 ${draft.previewLoading ? 'animate-spin' : ''}`)}<span>${draft.previewLoading ? '生成中...' : '刷新预览'}</span>
                    </button>
                    ${previewContent ? renderCopyButton(previewContent, '复制配置') : ''}
                  </div>
                </div>
                ${res ? `
                <div class="flex flex-wrap items-center gap-3 text-xs tabular-nums" style="color: var(--text-secondary);">
                  <span>目标：<strong style="color: var(--text-primary);">${esc(String(res.target || draft.previewTarget).toUpperCase())}</strong></span>
                  <span>·</span>
                  <span>节点 ${res.proxy_count ?? 0}</span>
                  <span>·</span>
                  <span>策略组 ${res.group_count ?? 0}</span>
                  <span>·</span>
                  <span>规则 ${res.rule_count ?? 0}</span>
                </div>` : ''}
                ${draft.previewError
                    ? `<div class="rounded-lg border px-3.5 py-2.5 text-xs" style="background-color: var(--status-danger-soft); border-color: rgba(244, 63, 94, 0.35); color: var(--status-danger);">预览生成失败：${esc(draft.previewError)}</div>`
                    : ''}
                <pre class="mono max-h-[640px] min-h-[360px] overflow-auto rounded-lg border p-3.5 text-[12.5px] leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle); color: ${previewContent ? 'var(--text-primary)' : 'var(--text-muted)'};">${esc(draft.previewLoading && !previewContent ? '正在根据当前草稿生成配置预览...' : (previewContent || '点击「刷新预览」查看最终生成的客户端配置'))}</pre>
              </div>
            `;
            }

            hostEl.innerHTML = `
            <div class="space-y-5">
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">方案名称 *</label>
                <input type="text" data-p-name value="${esc(draft.name)}" class="input-base h-9 w-full px-3 text-xs" />
              </div>

              <div class="tab-underline-bar">
                ${[
                { id: 'groups', label: `策略组 (${groups.length})` },
                { id: 'rulesets', label: `规则集 (${rulesets.length})` },
                { id: 'templates', label: '基础模板' },
                { id: 'preview', label: '配置预览' },
            ]
                .map((t) => `<button type="button" data-ptab="${t.id}" data-active="${draft.activeTab === t.id ? 'true' : 'false'}" class="tab-underline focus-ring">${t.label}</button>`)
                .join('')}
              </div>

              ${tabBody}

              <div class="flex items-center justify-end gap-2.5 border-t pt-4" style="border-color: var(--border-subtle);">
                <button type="button" data-d-cancel class="btn-secondary focus-ring h-9 px-4 text-xs font-medium">取消</button>
                <button type="button" data-d-save class="btn-primary focus-ring h-9 px-4 text-xs font-medium">保存方案</button>
              </div>
            </div>
          `;

            bindCopyButtons(hostEl);
            const runPreview = async (manual = false) => {
                if (!draft || draft.previewLoading)
                    return;
                draft.previewLoading = true;
                draft.previewError = '';
                renderEditor();
                try {
                    const [resType, resId] = draft.previewSource ? draft.previewSource.split(':') : ['', ''];
                    const res = await api.previewProfile({
                        profile: {
                            ...draft.profile,
                            name: draft.name.trim() || draft.profile.name || 'Preview',
                        },
                        target: draft.previewTarget,
                        resource_type: resType || undefined,
                        resource_id: resId || undefined,
                        expand_rules: draft.previewExpand,
                    });
                    if (!draft)
                        return;
                    draft.previewResult = res;
                    if (manual) {
                        ctx.toast(`已刷新 ${String(res.target || draft.previewTarget).toUpperCase()} 配置预览`);
                    }
                }
                catch (err) {
                    if (!draft)
                        return;
                    draft.previewError = err instanceof Error ? err.message : '无法生成预览，请检查规则或模板格式';
                }
                finally {
                    if (draft) {
                        draft.previewLoading = false;
                        renderEditor();
                    }
                }
            };
            hostEl.querySelector('[data-p-name]')?.addEventListener('input', (e) => {
                draft.name = e.target.value;
            });
            hostEl.querySelectorAll('[data-ptab]').forEach((b) => {
                b.addEventListener('click', () => {
                    const nextTab = b.dataset.ptab;
                    draft.activeTab = nextTab;
                    if (nextTab === 'preview') {
                        runPreview();
                        return;
                    }
                    renderEditor();
                });
            });

            bindDragReorder(hostEl, '[data-g-card]', draft.profile.groups, renderEditor);
            bindDragReorder(hostEl, '[data-r-card]', draft.profile.rulesets, renderEditor);
            // Groups events
            hostEl.querySelector('[data-g-add]')?.addEventListener('click', () => {
                draft.profile.groups = [...(draft.profile.groups || []), { name: '新策略组', type: 'select' }];
                renderEditor();
            });
            hostEl.querySelectorAll('[data-g-up]').forEach((b) => {
                b.addEventListener('click', () => {
                    const idx = Number(b.dataset.gUp);
                    const list = draft.profile.groups || [];
                    if (idx <= 0 || idx >= list.length)
                        return;
                    [list[idx - 1], list[idx]] = [list[idx], list[idx - 1]];
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-g-dn]').forEach((b) => {
                b.addEventListener('click', () => {
                    const idx = Number(b.dataset.gDn);
                    const list = draft.profile.groups || [];
                    if (idx < 0 || idx >= list.length - 1)
                        return;
                    [list[idx], list[idx + 1]] = [list[idx + 1], list[idx]];
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-g-del]').forEach((b) => {
                b.addEventListener('click', () => {
                    const idx = Number(b.dataset.gDel);
                    draft.profile.groups = (draft.profile.groups || []).filter((_, i) => i !== idx);
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-g-name]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.gName);
                    if (draft.profile.groups?.[idx])
                        draft.profile.groups[idx].name = inp.value;
                });
            });
            hostEl.querySelectorAll('[data-g-type]').forEach((sel) => {
                sel.addEventListener('change', () => {
                    const idx = Number(sel.dataset.gType);
                    if (draft.profile.groups?.[idx])
                        draft.profile.groups[idx].type = sel.value;
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-g-proxies]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.gProxies);
                    if (draft.profile.groups?.[idx]) {
                        draft.profile.groups[idx].proxies = inp.value.split(',').map((s) => s.trim()).filter(Boolean);
                    }
                });
            });
            hostEl.querySelectorAll('[data-g-filter]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.gFilter);
                    if (draft.profile.groups?.[idx])
                        draft.profile.groups[idx].filter = inp.value || undefined;
                });
            });
            hostEl.querySelectorAll('[data-g-url]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.gUrl);
                    if (draft.profile.groups?.[idx])
                        draft.profile.groups[idx].url = inp.value || undefined;
                });
            });
            hostEl.querySelectorAll('[data-g-int]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.gInt);
                    if (draft.profile.groups?.[idx]) {
                        draft.profile.groups[idx].interval = inp.value ? Number(inp.value) : undefined;
                    }
                });
            });
            hostEl.querySelectorAll('[data-g-tol]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.gTol);
                    if (draft.profile.groups?.[idx]) {
                        draft.profile.groups[idx].tolerance = inp.value ? Number(inp.value) : undefined;
                    }
                });
            });

            // Rulesets events
            hostEl.querySelector('[data-r-add]')?.addEventListener('click', () => {
                draft.profile.rulesets = [
                    ...(draft.profile.rulesets || []),
                    { group: groupNames[0] || 'DIRECT', source: '', mode: 'inline' },
                ];
                renderEditor();
            });
            hostEl.querySelector('[data-r-import]')?.addEventListener('change', (e) => {
                const sel = e.target;
                const found = savedRulesets.find((rs) => rs.id === sel.value);
                if (!found)
                    return;
                draft.profile.rulesets = [
                    ...(draft.profile.rulesets || []),
                    {
                        group: groupNames[0] || 'DIRECT',
                        ruleset_ids: [found.id],
                        mode: 'inline',
                    },
                ];
                renderEditor();
            });
            hostEl.querySelectorAll('[data-r-add-rs]').forEach((sel) => {
                sel.addEventListener('change', () => {
                    const idx = Number(sel.dataset.rAddRs);
                    const rsId = sel.value;
                    if (!rsId || !draft.profile.rulesets?.[idx])
                        return;
                    const item = draft.profile.rulesets[idx];
                    const nextIDs = getRefRulesetIDs(item);
                    if (!nextIDs.includes(rsId))
                        nextIDs.push(rsId);
                    delete item.ruleset_id;
                    item.ruleset_ids = nextIDs;
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-r-rm-rs]').forEach((btn) => {
                btn.addEventListener('click', () => {
                    const raw = btn.dataset.rRmRs || '';
                    const sep = raw.indexOf(':');
                    if (sep < 0)
                        return;
                    const idx = Number(raw.slice(0, sep));
                    const rsId = raw.slice(sep + 1);
                    const item = draft.profile.rulesets?.[idx];
                    if (!item)
                        return;
                    const nextIDs = getRefRulesetIDs(item).filter((id) => id !== rsId);
                    delete item.ruleset_id;
                    item.ruleset_ids = nextIDs;
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-r-up]').forEach((b) => {
                b.addEventListener('click', () => {
                    const idx = Number(b.dataset.rUp);
                    const list = draft.profile.rulesets || [];
                    if (idx <= 0 || idx >= list.length)
                        return;
                    [list[idx - 1], list[idx]] = [list[idx], list[idx - 1]];
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-r-dn]').forEach((b) => {
                b.addEventListener('click', () => {
                    const idx = Number(b.dataset.rDn);
                    const list = draft.profile.rulesets || [];
                    if (idx < 0 || idx >= list.length - 1)
                        return;
                    [list[idx], list[idx + 1]] = [list[idx + 1], list[idx]];
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-r-del]').forEach((b) => {
                b.addEventListener('click', () => {
                    const idx = Number(b.dataset.rDel);
                    draft.profile.rulesets = (draft.profile.rulesets || []).filter((_, i) => i !== idx);
                    renderEditor();
                });
            });
            hostEl.querySelectorAll('[data-r-src]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.rSrc);
                    if (draft.profile.rulesets?.[idx])
                        draft.profile.rulesets[idx].source = inp.value;
                });
            });
            hostEl.querySelectorAll('[data-r-extra]').forEach((inp) => {
                inp.addEventListener('input', () => {
                    const idx = Number(inp.dataset.rExtra);
                    if (!draft.profile.rulesets?.[idx])
                        return;
                    const lines = inp.value.split('\n').map((s) => s.trim()).filter(Boolean);
                    if (lines.length > 0)
                        draft.profile.rulesets[idx].extra_rules = lines;
                    else
                        delete draft.profile.rulesets[idx].extra_rules;
                });
            });
            hostEl.querySelectorAll('[data-r-grp]').forEach((sel) => {
                sel.addEventListener('change', () => {
                    const idx = Number(sel.dataset.rGrp);
                    if (draft.profile.rulesets?.[idx])
                        draft.profile.rulesets[idx].group = sel.value;
                });
            });
            hostEl.querySelectorAll('[data-r-fmt]').forEach((sel) => {
                sel.addEventListener('change', () => {
                    const idx = Number(sel.dataset.rFmt);
                    if (draft.profile.rulesets?.[idx])
                        draft.profile.rulesets[idx].format = sel.value || undefined;
                });
            });
            hostEl.querySelectorAll('[data-r-mode]').forEach((sel) => {
                sel.addEventListener('change', () => {
                    const idx = Number(sel.dataset.rMode);
                    if (draft.profile.rulesets?.[idx])
                        draft.profile.rulesets[idx].mode = sel.value;
                });
            });
            hostEl.querySelectorAll('[data-r-nr]').forEach((btn) => {
                btn.addEventListener('click', () => {
                    const idx = Number(btn.dataset.rNr);
                    if (draft.profile.rulesets?.[idx]) {
                        const next = !draft.profile.rulesets[idx].no_resolve;
                        draft.profile.rulesets[idx].no_resolve = next;
                        btn.setAttribute('aria-checked', next ? 'true' : 'false');
                        btn.dataset.checked = next ? 'true' : 'false';
                    }
                });
            });

            // Templates events
            hostEl.querySelectorAll('[data-tpl-c]').forEach((b) => {
                b.addEventListener('click', () => {
                    draft.selectedClient = b.dataset.tplC || 'mihomo';
                    renderEditor();
                });
            });
            hostEl.querySelector('[data-tpl-sync]')?.addEventListener('click', () => {
                const srcClient = draft.selectedClient;
                const srcText = (draft.profile.base_templates?.[srcClient] || '').trim();
                if (!srcText) {
                    return ctx.toast(`当前 ${srcClient.toUpperCase()} 基础模板为空`, true);
                }
                let common;
                try {
                    common = extractCommonTemplateConfig(srcClient, srcText);
                }
                catch (err) {
                    return ctx.toast(err instanceof Error ? err.message : '模板解析失败', true);
                }
                if (common.dns.length === 0 && common.ipv6 === null && common.logLevel === null) {
                    return ctx.toast(`未在 ${srcClient.toUpperCase()} 模板中检测到可同步的 DNS、IPv6 或日志级别配置`, true);
                }
                const targetClients = TEMPLATE_CLIENTS.filter((c) => c !== srcClient);
                const summaryParts = [];
                if (common.dns.length > 0)
                    summaryParts.push(`<div><span style="color: var(--text-secondary);">DNS 服务器：</span><code class="mono">${esc(common.dns.join(', '))}</code></div>`);
                if (common.ipv6 !== null)
                    summaryParts.push(`<div><span style="color: var(--text-secondary);">IPv6：</span><code class="mono">${common.ipv6 ? '开启 (true)' : '关闭 (false)'}</code></div>`);
                if (common.logLevel)
                    summaryParts.push(`<div><span style="color: var(--text-secondary);">日志级别：</span><code class="mono">${esc(common.logLevel)}</code></div>`);
                openModal({
                    title: `将 ${srcClient.toUpperCase()} 通用配置同步到其他平台`,
                    maxWidth: 'max-w-lg',
                    bodyHtml: `
                      <div class="space-y-4">
                        <div class="space-y-1.5 rounded-lg border p-3 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                          ${summaryParts.join('')}
                        </div>
                        <div class="space-y-2">
                          <div class="text-xs font-medium" style="color: var(--text-secondary);">选择同步目标平台</div>
                          <div class="grid grid-cols-3 gap-2">
                            ${targetClients
                                .map((c) => `
                              <label class="flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-xs font-medium uppercase transition" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                                <input type="checkbox" data-sync-target="${c}" checked class="accent-indigo-600" />
                                <span>${c}</span>
                              </label>`)
                                .join('')}
                          </div>
                        </div>
                        <div class="text-[11px] leading-relaxed" style="color: var(--text-muted);">
                          仅同步 DNS、IPv6、日志级别等通用项，保留各平台独有配置（如 TUN、Inbound、Rewrite）。
                        </div>
                      </div>
                    `,
                    footerHtml: `
                      <button type="button" data-sync-cancel class="btn-secondary focus-ring h-9 px-4 text-xs font-medium">取消</button>
                      <button type="button" data-sync-ok class="btn-primary focus-ring h-9 px-4 text-xs font-medium">确认同步</button>
                    `,
                    onMount: (mBody, mFooter, close) => {
                        mFooter.querySelector('[data-sync-cancel]')?.addEventListener('click', close);
                        mFooter.querySelector('[data-sync-ok]')?.addEventListener('click', () => {
                            const selected = Array.from(mBody.querySelectorAll('[data-sync-target]:checked')).map((el) => el.dataset.syncTarget);
                            if (selected.length === 0) {
                                return ctx.toast('请至少选择一个目标平台', true);
                            }
                            const nextTemplates = { ...(draft.profile.base_templates || {}) };
                            for (const t of selected) {
                                const base = (nextTemplates[t] || '').trim() ? nextTemplates[t] : BASE_TEMPLATE_PRESETS[t] || '';
                                nextTemplates[t] = applyCommonTemplateConfig(t, base, common);
                            }
                            draft.profile.base_templates = nextTemplates;
                            close();
                            renderEditor();
                            ctx.toast(`已将 ${srcClient.toUpperCase()} 通用配置同步至 ${selected.map((s) => s.toUpperCase()).join('、')}`);
                        });
                    },
                });
            });
            hostEl.querySelector('[data-tpl-fill]')?.addEventListener('click', () => {
                draft.profile.base_templates = {
                    ...(draft.profile.base_templates || {}),
                    [draft.selectedClient]: BASE_TEMPLATE_PRESETS[draft.selectedClient] || '',
                };
                ctx.toast(`已重置 ${draft.selectedClient.toUpperCase()} 为默认模板`);
                renderEditor();
            });
            hostEl.querySelector('[data-tpl-clear]')?.addEventListener('click', () => {
                const next = { ...(draft.profile.base_templates || {}) };
                delete next[draft.selectedClient];
                draft.profile.base_templates = next;
                ctx.toast('已清空当前模板（保存时留空将自动补全默认模板）');
                renderEditor();
            });
            hostEl.querySelector('[data-tpl-body]')?.addEventListener('input', (e) => {
                draft.profile.base_templates = {
                    ...(draft.profile.base_templates || {}),
                    [draft.selectedClient]: e.target.value,
                };
            });

            // Preview events
            hostEl.querySelectorAll('[data-prev-target]').forEach((b) => {
                b.addEventListener('click', () => {
                    draft.previewTarget = b.dataset.prevTarget || 'mihomo';
                    runPreview();
                });
            });
            hostEl.querySelector('[data-prev-source]')?.addEventListener('change', (e) => {
                draft.previewSource = e.target.value || '';
                runPreview();
            });
            hostEl.querySelector('[data-prev-expand]')?.addEventListener('change', (e) => {
                draft.previewExpand = e.target.checked;
                runPreview();
            });
            hostEl.querySelector('[data-prev-run]')?.addEventListener('click', () => {
                runPreview(true);
            });

            // Cancel & Save
            hostEl.querySelector('[data-d-cancel]')?.addEventListener('click', () => {
                expandedId = null;
                draft = null;
                renderList();
            });
            const saveBtn = hostEl.querySelector('[data-d-save]');
            saveBtn?.addEventListener('click', async () => {
                if (!draft)
                    return;
                if (!draft.name.trim())
                    return ctx.toast('请填写规则方案名称', true);
                const finalProfile = { ...draft.profile, name: draft.name.trim() };
                saveBtn.disabled = true;
                saveBtn.textContent = '保存中...';
                try {
                    const payload = { name: draft.name.trim(), profile: finalProfile };
                    if (draft.editingId) {
                        await api.updateProfile(draft.editingId, payload);
                        ctx.toast('规则方案已更新');
                    }
                    else {
                        await api.createProfile(payload);
                        ctx.toast('规则方案已创建');
                    }
                    expandedId = null;
                    draft = null;
                    load();
                }
                catch (err) {
                    ctx.toast(err instanceof Error ? err.message : '保存失败', true);
                    saveBtn.disabled = false;
                    saveBtn.textContent = '保存方案';
                }
            });
        };
        renderEditor();
    };

    const openImportModal = () => {
        openModal({
            title: '导入方案',
            maxWidth: 'max-w-xl',
            bodyHtml: `
        <div class="space-y-4">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">保存方案名称</label>
              <input type="text" data-acl-name value="Imported-Profile" class="input-base h-9 w-full px-3 text-xs" />
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">源格式</label>
              <select data-acl-fmt class="input-base h-9 w-full px-3 text-xs">
                <option value="auto">自动识别 (auto)</option>
                <option value="clash">Clash / Mihomo YAML</option>
                <option value="singbox">Sing-box JSON</option>
                <option value="surge">Surge .conf</option>
                <option value="acl4ssr">ACL4SSR / Subconverter .ini</option>
                <option value="native">原生方案 YAML / JSON</option>
              </select>
            </div>
          </div>
          <div>
            <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">远程配置地址（与下方文本二选一）</label>
            <input type="text" data-acl-url placeholder="https://example.com/clash.yaml 或 .json / .conf / .ini" class="input-base mono h-9 w-full px-3 text-xs" />
          </div>
          <div>
            <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">或直接粘贴配置内容</label>
            <textarea rows="6" data-acl-content placeholder="支持 Clash YAML、Sing-box JSON、Surge .conf 或 ACL4SSR .ini 文本..." class="input-base mono w-full px-3 py-2 text-xs"></textarea>
          </div>
          <div class="flex items-center justify-between gap-3 rounded-lg border px-3.5 py-2.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
            <div>
              <div class="text-xs font-medium" style="color: var(--text-primary);">规则集入库</div>
              <div class="mt-0.5 text-[11px]" style="color: var(--text-secondary);">将方案中的远程规则集自动保存到规则集管理（同地址去重），并合并同策略组条目便于复用</div>
            </div>
            <button type="button" role="switch" aria-checked="true" data-acl-save-rs data-checked="true" class="toggle-switch shrink-0 focus-ring"></button>
          </div>
          <div class="flex justify-end gap-2.5 pt-2">
            <button type="button" data-acl-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
            <button type="button" data-acl-ok class="btn-primary h-9 px-4 text-xs font-medium">解析并导入</button>
          </div>
        </div>
      `,
            onMount: (body, close) => {
                let saveRulesets = true;
                const saveRsBtn = body.querySelector('[data-acl-save-rs]');
                saveRsBtn?.addEventListener('click', () => {
                    saveRulesets = !saveRulesets;
                    saveRsBtn.setAttribute('aria-checked', saveRulesets ? 'true' : 'false');
                    saveRsBtn.dataset.checked = saveRulesets ? 'true' : 'false';
                });
                body.querySelector('[data-acl-cancel]')?.addEventListener('click', close);
                const okBtn = body.querySelector('[data-acl-ok]');
                okBtn.addEventListener('click', async () => {
                    const aclName = body.querySelector('[data-acl-name]').value;
                    const aclFmt = body.querySelector('[data-acl-fmt]').value;
                    const aclURL = body.querySelector('[data-acl-url]').value;
                    const aclContent = body.querySelector('[data-acl-content]').value;
                    if (!aclURL.trim() && !aclContent.trim()) {
                        return ctx.toast('请填写远程配置地址或粘贴配置内容', true);
                    }
                    okBtn.disabled = true;
                    okBtn.textContent = '导入解析中...';
                    try {
                        const imported = await api.importProfile({
                            name: aclName.trim() || 'Imported-Profile',
                            format: aclFmt,
                            url: aclURL.trim() || undefined,
                            content: aclContent.trim() || undefined,
                            save_rulesets: saveRulesets,
                        });
                        ctx.toast(saveRulesets ? '规则方案已导入，远程规则集已同步至规则集管理' : '规则方案已导入');
                        close();
                        await load();
                        openInlineEditor(imported);
                    }
                    catch (err) {
                        ctx.toast(err instanceof Error ? err.message : '导入失败', true);
                        okBtn.disabled = false;
                        okBtn.textContent = '解析并导入';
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
          <div class="relative">
            <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
            <input type="text" data-q-input placeholder="搜索规则方案..." value="${esc(query)}" class="input-base h-9 w-56 pl-8 pr-3 text-xs sm:w-64" />
          </div>
          <div class="flex items-center gap-2">
            <button type="button" data-acl-btn class="btn-secondary focus-ring inline-flex h-9 items-center gap-1.5 px-3.5 text-xs font-medium">
              ${icon('upload', 'h-3.5 w-3.5')}<span>导入方案</span>
            </button>
            <button type="button" data-new-p class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
              ${icon('plus', 'h-3.5 w-3.5')}<span>新建方案</span>
            </button>
          </div>
        </div>
        <div data-list-region></div>
      </div>
    `;
        container.querySelector('[data-q-input]')?.addEventListener('input', (e) => {
            query = e.target.value;
            renderList();
        });
        container.querySelector('[data-acl-btn]')?.addEventListener('click', openImportModal);
        container.querySelector('[data-new-p]')?.addEventListener('click', () => openInlineEditor());
    };

    const renderList = () => {
        renderShell();
        const region = container.querySelector('[data-list-region]');
        if (!region)
            return;
        const q = query.trim().toLowerCase();
        const filtered = q ? items.filter((p) => p.name.toLowerCase().includes(q)) : items;
        const creatingNew = expandedId === '__new__' && draft;

        const newCardHtml = creatingNew
            ? `<div class="card-surface overflow-hidden" style="border-color: var(--border-strong);">
                <div class="flex items-center justify-between gap-3 px-5 py-3.5">
                  <div class="flex items-center gap-2.5">
                    <span class="rounded-full" style="width: 8px; height: 8px; background-color: var(--accent-primary);"></span>
                    <h2 class="text-[15px] font-semibold">新建规则方案</h2>
                  </div>
                  <button type="button" data-p-cancel-new class="btn-secondary focus-ring h-8 px-3 text-xs font-medium">收起</button>
                </div>
                <div class="border-t px-5 py-5" style="border-color: var(--border-subtle);" data-inline-editor="new"></div>
              </div>`
            : '';

        if (loading) {
            region.innerHTML = renderSkeletonGrid(4);
            return;
        }

        if (filtered.length === 0 && !creatingNew) {
            region.innerHTML = renderEmptyState({
                iconHtml: icon('shield', 'h-5 w-5'),
                title: items.length === 0 ? '暂无规则方案' : '没有匹配的规则方案',
                description: '规则方案管理策略组、规则集与客户端基础模板。支持一键导入 Clash / Sing-box / Surge / ACL4SSR 等第三方规则，并在「分享链接」中与订阅组合分发。',
                actionsHtml: items.length === 0
                    ? `<button type="button" data-empty-acl class="btn-secondary h-9 px-4 text-xs font-medium">导入方案</button><button type="button" data-empty-new class="btn-primary h-9 px-4 text-xs font-medium">+ 新建方案</button>`
                    : '',
            });
            region.querySelector('[data-empty-acl]')?.addEventListener('click', openImportModal);
            region.querySelector('[data-empty-new]')?.addEventListener('click', () => openInlineEditor());
            return;
        }

        const listRowsHtml = filtered
            .map((p) => {
            const isExpanded = expandedId === p.id && draft;
            const tplKeys = Object.keys(p.profile?.base_templates || {});
            return `
              <div class="${isExpanded ? 'card-surface' : 'card-interactive'} overflow-hidden" ${isExpanded ? 'style="border-color: var(--border-strong);"' : ''}>
                <div class="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
                  <button type="button" data-p-toggle="${esc(p.id)}" class="flex min-w-0 flex-1 items-center gap-3 text-left">
                    <span class="shrink-0" style="color: var(--text-secondary); transition: transform 150ms ease; transform: rotate(${isExpanded ? '0deg' : '-90deg'});">
                      ${icon('chevronDown', 'h-4 w-4')}
                    </span>
                    <div class="min-w-0 flex-1">
                      <div class="flex flex-wrap items-center gap-2">
                        <h2 class="truncate text-[15px] font-semibold">${esc(p.name)}</h2>
                        ${tplKeys
                            .map((k) => `<span class="rounded-md px-2 py-0.5 text-[11px] font-medium uppercase" style="background-color: var(--accent-tint); color: var(--accent-primary);">${esc(k)}</span>`)
                            .join('')}
                      </div>
                      <div class="mt-1 flex flex-wrap items-center gap-2 text-xs tabular-nums" style="color: var(--text-secondary);">
                        <span>${p.profile?.groups?.length || 0} 个策略组</span>
                        <span>·</span>
                        <span>${p.profile?.rulesets?.length || 0} 条规则集</span>
                      </div>
                    </div>
                  </button>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <button type="button" data-p-toggle="${esc(p.id)}" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">
                      ${icon('edit', 'h-3.5 w-3.5')}<span>${isExpanded ? '收起' : '编辑'}</span>
                    </button>
                    <button type="button" data-p-clone="${esc(p.id)}" title="复制方案" aria-label="复制方案" class="icon-btn focus-ring">
                      ${icon('copy', 'h-3.5 w-3.5')}
                    </button>
                    <button type="button" data-p-del="${esc(p.id)}" title="删除" aria-label="删除" class="icon-btn icon-btn-danger focus-ring">
                      ${icon('trash', 'h-3.5 w-3.5')}
                    </button>
                  </div>
                </div>
                ${isExpanded
                    ? `<div class="border-t px-5 py-5" style="border-color: var(--border-subtle);" data-inline-editor="${esc(p.id)}"></div>`
                    : ''}
              </div>`;
        })
            .join('');

        region.innerHTML = `<div class="space-y-3">${newCardHtml}${listRowsHtml}</div>`;

        if (creatingNew) {
            const newHost = region.querySelector('[data-inline-editor="new"]');
            mountInlineEditor(newHost);
            region.querySelector('[data-p-cancel-new]')?.addEventListener('click', () => {
                expandedId = null;
                draft = null;
                renderList();
            });
        }
        else if (expandedId) {
            const editHost = region.querySelector(`[data-inline-editor="${CSS.escape(expandedId)}"]`);
            if (editHost)
                mountInlineEditor(editHost);
        }

        region.querySelectorAll('[data-p-toggle]').forEach((b) => {
            b.addEventListener('click', () => {
                const p = items.find((x) => x.id === b.dataset.pToggle);
                if (p)
                    openInlineEditor(p);
            });
        });
        region.querySelectorAll('[data-p-clone]').forEach((b) => {
            b.addEventListener('click', () => {
                const p = items.find((x) => x.id === b.dataset.pClone);
                if (p)
                    openCloneEditor(p);
            });
        });
        region.querySelectorAll('[data-p-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const p = items.find((x) => x.id === b.dataset.pDel);
                if (!p)
                    return;
                openConfirm({
                    title: '删除规则方案',
                    description: `确认删除规则方案「${p.name}」？已绑定该方案的分享链接将失去对应分流规则。`,
                    onConfirm: async () => {
                        await api.deleteProfile(p.id);
                        if (expandedId === p.id) {
                            expandedId = null;
                            draft = null;
                        }
                        ctx.toast('规则方案已删除');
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
            const [res, rsList, subList, colList] = await Promise.all([
                api.listProfiles(),
                api.listRulesets().catch(() => []),
                api.listSubscriptions().catch(() => []),
                api.listCollections().catch(() => []),
            ]);
            if (ctx.isAlive && !ctx.isAlive())
                return;
            items = res;
            savedRulesets = rsList;
            savedSubs = subList;
            savedCols = colList;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            ctx.toast(err instanceof Error ? err.message : '加载规则方案失败', true);
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive())
                return;
            loading = false;
            render();
        }
    };

    load();
    if (autoOpenImport)
        openImportModal();
}
