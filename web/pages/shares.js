import { absoluteEndpoint, api } from '../core/api.js';
import { bindCopyButtons, esc, renderCopyButton, utf8ToBase64 } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openConfirm, openDrawer, openModal } from '../core/overlays.js';
import { renderEmptyState, renderQrCodeInto, renderSkeletonGrid, renderStatelessGuard, } from '../core/widgets.js';
const SHARE_TARGETS = ['auto', 'mihomo', 'singbox', 'surge', 'quanx', 'mixed', 'uri', 'json'];
function buildQuanXPolicySnippet(prof) {
    const groups = prof?.profile?.groups || prof?.groups;
    if (!Array.isArray(groups) || groups.length === 0)
        return '';
    const mapType = (t) => {
        const s = String(t || '').trim().toLowerCase();
        if (s === 'url-test')
            return 'url-latency-benchmark';
        if (s === 'fallback')
            return 'available';
        if (s === 'load-balance')
            return 'round-robin';
        return 'static';
    };
    const lines = groups.map((g) => {
        let qxType = mapType(g.type);
        const isAuto = qxType === 'url-latency-benchmark' || qxType === 'available' || qxType === 'round-robin';
        const members = [];
        let usesAll = false;
        let hadExplicitKeywordOnly = false;
        for (const raw of g.proxies || []) {
            const m = String(raw || '').trim();
            if (!m)
                continue;
            const upper = m.toUpperCase();
            if (upper === 'ALL' || m === '*') {
                usesAll = true;
            }
            else if (upper === 'DIRECT') {
                if (!isAuto)
                    members.push('direct');
                else
                    hadExplicitKeywordOnly = true;
            }
            else if (upper === 'REJECT') {
                if (!isAuto)
                    members.push('reject');
                else
                    hadExplicitKeywordOnly = true;
            }
            else {
                members.push(m);
            }
        }
        let regex = String(g.filter || '').trim() || (usesAll ? '.*' : '');
        if (isAuto && members.length === 0 && !regex) {
            if (hadExplicitKeywordOnly) {
                qxType = 'static';
                members.push('direct');
            }
            else {
                regex = '.*';
            }
        }
        else if (!isAuto && members.length === 0 && !regex) {
            members.push('direct');
        }
        const parts = [g.name, ...members];
        if (regex)
            parts.push(`server-tag-regex=${regex}`);
        if (qxType === 'url-latency-benchmark' || qxType === 'available') {
            parts.push(`check-interval=${Math.max(Number(g.interval) || 0, 600)}`);
        }
        return `${qxType}=${parts.join(', ')}`;
    });
    return `[policy]\n${lines.join('\n')}`;
}
export function mountSharesPage(container, ctx, draftIntent) {
    const status = ctx.getStatus();
    if (status.online && status.mode === 'stateless') {
        container.innerHTML = renderStatelessGuard('分享链接');
        container.querySelector('[data-go-converter]')?.addEventListener('click', () => ctx.navigate('converter'));
        return;
    }
    let shares = [];
    let subs = [];
    let cols = [];
    let profiles = [];
    let loading = true;
    let query = '';
    let pendingDraft = draftIntent || null;
    const resourceName = (s) => s.resource_type === 'subscription'
        ? subs.find((x) => x.id === s.resource_id)?.name || s.resource_id
        : cols.find((x) => x.id === s.resource_id)?.name || s.resource_id;
    const profileName = (id) => id ? profiles.find((p) => p.id === id)?.name || id : '未绑定规则方案（仅节点）';
    const getExpiryBadge = (exp) => {
        if (!exp)
            return { label: '永久', bg: 'var(--status-success-soft)', color: 'var(--status-success)' };
        const diffDays = Math.ceil((new Date(exp).getTime() - Date.now()) / 86400000);
        if (diffDays <= 0)
            return { label: '已过期', bg: 'var(--status-danger-soft)', color: 'var(--status-danger)' };
        if (diffDays <= 7)
            return { label: `剩余 ${diffDays} 天`, bg: 'var(--status-warning-soft)', color: 'var(--status-warning)' };
        return { label: `剩余 ${diffDays} 天`, bg: 'var(--status-success-soft)', color: 'var(--status-success)' };
    };
    const openCreateDrawer = (preset) => {
        let name = '';
        let resType = preset?.resourceType || 'subscription';
        let resID = preset?.resourceId || (resType === 'subscription' ? subs[0]?.id || '' : cols[0]?.id || '');
        let profileID = '';
        let defaultTarget = 'auto';
        let expiryMode = 'never';
        let customExpiry = '';
        openDrawer({
            title: '新建分享链接',
            subtitle: '在此将「订阅 / 组合订阅」与「规则方案」装配生成脱敏分发短链',
            footerHtml: `
        <button type="button" data-d-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
        <button type="button" data-d-save class="btn-primary h-9 px-4 text-xs font-medium">生成分享链接</button>
      `,
            onMount: (body, footer, close) => {
                const renderForm = () => {
                    const list = resType === 'subscription' ? subs : cols;
                    body.innerHTML = `
            <div class="space-y-4">
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">分享名称</label>
                <input type="text" data-sh-name placeholder="例如: 手机主力配置" value="${esc(name)}" class="input-base h-9 w-full px-3 text-xs" />
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">关联资源类型</label>
                <div class="inline-flex rounded-lg border p-1" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                  <button type="button" data-sh-rt="subscription" class="h-8 rounded-lg px-3.5 text-xs font-medium transition" style="${resType === 'subscription' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">订阅</button>
                  <button type="button" data-sh-rt="collection" class="h-8 rounded-lg px-3.5 text-xs font-medium transition" style="${resType === 'collection' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">组合订阅</button>
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">选择关联资源 *</label>
                <select data-sh-rid class="input-base h-9 w-full px-3 text-xs">
                  ${list.map((r) => `<option value="${esc(r.id)}" ${resID === r.id ? 'selected' : ''}>${esc(r.name)}</option>`).join('')}
                </select>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">绑定规则方案（可选，实现节点资产与分流策略的解耦装配）</label>
                <select data-sh-pid class="input-base h-9 w-full px-3 text-xs">
                  <option value="">不绑定规则方案（仅输出节点）</option>
                  ${profiles.map((p) => `<option value="${esc(p.id)}" ${profileID === p.id ? 'selected' : ''}>${esc(p.name)}</option>`).join('')}
                </select>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">默认目标客户端</label>
                <div class="flex flex-wrap items-center gap-2">
                  ${SHARE_TARGETS
                        .map((t) => `<button type="button" data-sh-tgt="${t}" class="h-8 rounded-md border px-3 text-xs font-medium transition" style="${defaultTarget === t ? 'background-color: var(--accent-primary); border-color: var(--accent-primary); color: #fff;' : 'background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);'}">${t}</button>`)
                        .join('')}
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">有效期设置</label>
                <select data-sh-exp class="input-base h-9 w-full px-3 text-xs">
                  <option value="never" ${expiryMode === 'never' ? 'selected' : ''}>永久有效</option>
                  <option value="7d" ${expiryMode === '7d' ? 'selected' : ''}>7 天后过期</option>
                  <option value="30d" ${expiryMode === '30d' ? 'selected' : ''}>30 天后过期</option>
                  <option value="custom" ${expiryMode === 'custom' ? 'selected' : ''}>自定义日期</option>
                </select>
              </div>

              ${expiryMode === 'custom'
                        ? `<div>
                      <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">到期日期</label>
                      <input type="date" data-sh-date value="${esc(customExpiry)}" class="input-base h-9 w-full px-3 text-xs" />
                    </div>`
                        : ''}
            </div>
          `;
                    body.querySelector('[data-sh-name]')?.addEventListener('input', (e) => {
                        name = e.target.value;
                    });
                    body.querySelectorAll('[data-sh-rt]').forEach((b) => {
                        b.addEventListener('click', () => {
                            resType = b.dataset.shRt;
                            resID = resType === 'subscription' ? subs[0]?.id || '' : cols[0]?.id || '';
                            renderForm();
                        });
                    });
                    body.querySelector('[data-sh-rid]')?.addEventListener('change', (e) => {
                        resID = e.target.value;
                    });
                    body.querySelector('[data-sh-pid]')?.addEventListener('change', (e) => {
                        profileID = e.target.value;
                    });
                    body.querySelectorAll('[data-sh-tgt]').forEach((b) => {
                        b.addEventListener('click', () => {
                            defaultTarget = b.dataset.shTgt;
                            renderForm();
                        });
                    });
                    body.querySelector('[data-sh-exp]')?.addEventListener('change', (e) => {
                        expiryMode = e.target.value;
                        renderForm();
                    });
                    body.querySelector('[data-sh-date]')?.addEventListener('input', (e) => {
                        customExpiry = e.target.value;
                    });
                };
                renderForm();
                footer.querySelector('[data-d-cancel]')?.addEventListener('click', close);
                const saveBtn = footer.querySelector('[data-d-save]');
                saveBtn.addEventListener('click', async () => {
                    if (!resID)
                        return ctx.toast('请选择要分发的订阅或组合订阅', true);
                    let expiresAt = null;
                    if (expiryMode === '7d')
                        expiresAt = new Date(Date.now() + 7 * 86400000).toISOString();
                    else if (expiryMode === '30d')
                        expiresAt = new Date(Date.now() + 30 * 86400000).toISOString();
                    else if (expiryMode === 'custom' && customExpiry)
                        expiresAt = new Date(`${customExpiry}T23:59:59`).toISOString();
                    saveBtn.disabled = true;
                    saveBtn.textContent = '创建中...';
                    try {
                        await api.createShare({
                            name: name.trim() || undefined,
                            resource_type: resType,
                            resource_id: resID,
                            profile_id: profileID || undefined,
                            default_target: defaultTarget,
                            expires_at: expiresAt,
                        });
                        ctx.toast('分享链接已创建');
                        close();
                        load();
                    }
                    catch (err) {
                        ctx.toast(err instanceof Error ? err.message : '创建分享失败', true);
                        saveBtn.disabled = false;
                        saveBtn.textContent = '生成分享链接';
                    }
                });
            },
        });
    };
    const openDistributionModal = (sh) => {
        let overrideTarget = sh.default_target || 'auto';
        let expandRules = true;
        let showAdvancedNodes = false;
        let qrTab = 'config';
        const buildURL = (kind, target = overrideTarget) => {
            const suffix = kind === 'config' ? '' : `/${kind}`;
            const qs = new URLSearchParams();
            if (target && target !== 'auto')
                qs.set('target', target);
            if (kind === 'config' && !expandRules)
                qs.set('expand', 'false');
            const qStr = qs.toString();
            return absoluteEndpoint(`/s/${sh.token}${suffix}${qStr ? `?${qStr}` : ''}`);
        };
        const shareLabel = (sh.name || sh.token).trim();
        const hasProfile = Boolean(sh.profile_id);
        const boundProfile = hasProfile ? profiles.find((p) => p.id === sh.profile_id) || null : null;
        const qxPolicyText = buildQuanXPolicySnippet(boundProfile);
        openModal({
            title: `分发链接与二维码：${sh.name || sh.token}`,
            maxWidth: 'max-w-2xl',
            onMount: (body) => {
                const renderDist = () => {
                    const cfgURL = buildURL('config');
                    const nodesURL = buildURL('nodes');
                    const isNodesOnlyTarget = overrideTarget === 'mixed' || overrideTarget === 'uri' || overrideTarget === 'json';
                    let linkRows;
                    if (overrideTarget === 'mixed') {
                        linkRows = [{ id: 'config', label: '纯节点订阅 (Base64)', url: cfgURL, qrLabel: '纯节点订阅二维码' }];
                    }
                    else if (overrideTarget === 'uri' || overrideTarget === 'json') {
                        linkRows = [{ id: 'nodes', label: '纯节点列表', url: nodesURL, qrLabel: '纯节点二维码' }];
                    }
                    else {
                        linkRows = [{ id: 'config', label: '完整配置', url: cfgURL, qrLabel: '完整配置二维码' }];
                        if (showAdvancedNodes) {
                            linkRows.push({ id: 'nodes', label: '纯节点列表', url: nodesURL, qrLabel: '纯节点二维码' });
                        }
                    }
                    if (!linkRows.some((r) => r.id === qrTab)) {
                        qrTab = linkRows[0].id;
                    }
                    const activeRow = linkRows.find((r) => r.id === qrTab) || linkRows[0];
                    const clashURL = buildURL('config', 'mihomo');
                    const singboxURL = buildURL('config', 'singbox');
                    const srURL = buildURL('config', 'mixed');
                    const surgeURL = buildURL('config', 'surge');
                    const qxNodesURL = buildURL('nodes', 'quanx');
                    const qxRulesURL = buildURL('rules', 'quanx');
                    const qxTag = shareLabel.replace(/,/g, ' ');
                    const qxPayload = {
                        server_remote: [`${qxNodesURL}, tag=${qxTag}, update-interval=86400, opt-parser=false, enabled=true`],
                    };
                    if (hasProfile) {
                        qxPayload.filter_remote = [`${qxRulesURL}, tag=${qxTag}, update-interval=86400, opt-parser=false, enabled=true`];
                    }
                    const qxHref = `quantumult-x:///add-resource?remote-resource=${encodeURIComponent(JSON.stringify(qxPayload))}`;

                    let actionTitle = '客户端操作';
                    let actionsHtml = '';
                    let actionHint = '';
                    if (overrideTarget === 'auto') {
                        actionHint = '客户端拉取时将按 User-Agent 自动识别格式；如需专属一键导入，请切换上方目标平台。';
                    }
                    else if (overrideTarget === 'mihomo') {
                        actionTitle = 'Clash / Mihomo 一键导入';
                        actionsHtml = `<a href="clash://install-config?url=${encodeURIComponent(clashURL)}&name=${encodeURIComponent(shareLabel)}" class="btn-secondary focus-ring inline-flex h-8 items-center justify-center gap-1.5 px-3 text-xs">${icon('external', 'h-3 w-3')}一键导入 Clash / Mihomo</a>`;
                    }
                    else if (overrideTarget === 'singbox') {
                        actionTitle = 'sing-box 一键导入';
                        actionsHtml = `<a href="sing-box://import-remote-profile?url=${encodeURIComponent(singboxURL)}#${encodeURIComponent(shareLabel)}" class="btn-secondary focus-ring inline-flex h-8 items-center justify-center gap-1.5 px-3 text-xs">${icon('external', 'h-3 w-3')}一键导入 sing-box</a>`;
                    }
                    else if (overrideTarget === 'surge') {
                        actionTitle = 'Surge 一键导入';
                        actionsHtml = `<a href="surge:///install-config?url=${encodeURIComponent(surgeURL)}" class="btn-secondary focus-ring inline-flex h-8 items-center justify-center gap-1.5 px-3 text-xs">${icon('external', 'h-3 w-3')}一键导入 Surge</a>`;
                    }
                    else if (overrideTarget === 'quanx') {
                        actionTitle = hasProfile ? 'Quantumult X 无损追加（不覆盖本地配置）' : 'Quantumult X 导入';
                        actionsHtml = `
                          <a href="${qxHref}" class="btn-secondary focus-ring inline-flex h-8 items-center justify-center gap-1.5 px-3 text-xs">${icon('external', 'h-3 w-3')}${hasProfile ? '一键追加节点与分流' : '一键导入节点订阅'}</a>
                          ${hasProfile && qxPolicyText ? renderCopyButton(qxPolicyText, '复制 [policy] 策略段') : ''}
                        `;
                        if (hasProfile) {
                            actionHint = '无损追加不会覆盖本地 [dns] / [rewrite] / [mitm]：先点左侧追加节点与分流，再复制策略段粘贴到 QuanX「配置文件 → 编辑」；如需整套覆盖，请复制上方完整配置链接到「配置文件 → 下载」。';
                        }
                    }
                    else if (overrideTarget === 'mixed') {
                        actionTitle = 'Shadowrocket 导入';
                        actionsHtml = `
                          <a href="shadowrocket://add/sub://${utf8ToBase64(srURL)}?remark=${encodeURIComponent(shareLabel)}" class="btn-secondary focus-ring inline-flex h-8 items-center justify-center gap-1.5 px-3 text-xs">${icon('external', 'h-3 w-3')}${hasProfile ? 'Shadowrocket 节点' : 'Shadowrocket'}</a>
                          ${hasProfile ? `<a href="shadowrocket://config/add/${esc(surgeURL)}" class="btn-secondary focus-ring inline-flex h-8 items-center justify-center gap-1.5 px-3 text-xs">${icon('external', 'h-3 w-3')}Shadowrocket 配置</a>` : ''}
                        `;
                        if (hasProfile) {
                            actionHint = 'Shadowrocket 需分别导入节点订阅与规则配置。';
                        }
                    }
                    else {
                        actionHint = '纯文本 / JSON 输出，直接复制上方链接或扫描右侧二维码使用。';
                    }

                    body.innerHTML = `
            <div class="space-y-4">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex flex-wrap items-center gap-1.5">
                  ${SHARE_TARGETS
                        .map((t) => `<button type="button" data-ot="${t}" class="h-8 rounded-md border px-3 text-xs font-medium transition"
                        style="${overrideTarget === t ? 'background-color: var(--accent-primary); border-color: var(--accent-primary); color: #fff;' : 'background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);'}">${t}</button>`)
                        .join('')}
                </div>
                ${hasProfile && !isNodesOnlyTarget ? `
                <div class="flex items-center gap-2 text-xs" style="color: var(--text-secondary);">
                  <span>展开规则</span>
                  <button type="button" role="switch" aria-checked="${expandRules ? 'true' : 'false'}" data-exp-rules data-checked="${expandRules ? 'true' : 'false'}" class="toggle-switch focus-ring" title="展开远程规则集"></button>
                </div>` : ''}
              </div>

              <div class="space-y-2.5">
                ${linkRows
                        .map((row) => `
                  <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-2.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <div class="min-w-0 flex-1">
                      <div class="text-[11px] font-medium" style="color: var(--text-secondary);">${row.label}</div>
                      <div class="mono truncate text-xs">${esc(row.url)}</div>
                    </div>
                    <div class="flex shrink-0 items-center gap-1.5">
                      ${linkRows.length > 1 ? `<button type="button" data-qrtab="${row.id}" class="btn-secondary h-8 px-2.5 text-xs"
                        style="${qrTab === row.id ? 'border-color: var(--accent-primary); color: var(--accent-primary);' : ''}">二维码</button>` : ''}
                      ${renderCopyButton(row.url, '复制')}
                    </div>
                  </div>`)
                        .join('')}
                ${!isNodesOnlyTarget ? `
                <div>
                  <button type="button" data-toggle-adv-nodes class="inline-flex items-center gap-1.5 text-[11px] font-medium transition hover:opacity-80" style="color: var(--text-secondary);">
                    <span class="inline-flex transition" style="${showAdvancedNodes ? '' : 'transform: rotate(-90deg);'}">${icon('chevronDown', 'h-3 w-3')}</span>
                    <span>外部节点源（proxy-provider / server_remote）</span>
                  </button>
                </div>` : ''}
              </div>

              <div class="flex flex-wrap items-start justify-between gap-4 border-t pt-4" style="border-color: var(--border-subtle);">
                <div class="min-w-0 flex-1 space-y-2.5">
                  <div class="text-xs font-medium" style="color: var(--text-secondary);">${actionTitle}</div>
                  ${actionsHtml ? `<div class="flex flex-wrap items-center gap-2">${actionsHtml}</div>` : ''}
                  ${actionHint ? `<div class="text-[11px] leading-relaxed" style="color: var(--text-muted);">${esc(actionHint)}</div>` : ''}
                </div>
                <div data-qr-box class="shrink-0"></div>
              </div>
            </div>
          `;
                    bindCopyButtons(body);
                    const qrBox = body.querySelector('[data-qr-box]');
                    renderQrCodeInto(qrBox, activeRow.url, 156, activeRow.qrLabel);
                    body.querySelectorAll('[data-ot]').forEach((b) => {
                        b.addEventListener('click', () => {
                            overrideTarget = b.dataset.ot || 'auto';
                            renderDist();
                        });
                    });
                    body.querySelector('[data-exp-rules]')?.addEventListener('click', () => {
                        expandRules = !expandRules;
                        renderDist();
                    });
                    body.querySelector('[data-toggle-adv-nodes]')?.addEventListener('click', () => {
                        showAdvancedNodes = !showAdvancedNodes;
                        renderDist();
                    });
                    body.querySelectorAll('[data-qrtab]').forEach((b) => {
                        b.addEventListener('click', () => {
                            qrTab = b.dataset.qrtab;
                            renderDist();
                        });
                    });
                };
                renderDist();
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
            <input type="text" data-q-input placeholder="搜索分享名称、Token 或资源..." value="${esc(query)}" class="input-base h-9 w-56 pl-8 pr-3 text-xs sm:w-64" />
          </div>
          <button type="button" data-new-sh class="btn-primary focus-ring inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">
            ${icon('plus', 'h-3.5 w-3.5')}<span>新建分享</span>
          </button>
        </div>
        <div data-list-region></div>
      </div>
    `;
        container.querySelector('[data-q-input]')?.addEventListener('input', (e) => {
            query = e.target.value;
            renderList();
        });
        container.querySelector('[data-new-sh]')?.addEventListener('click', () => openCreateDrawer());
    };
    const renderList = () => {
        renderShell();
        const region = container.querySelector('[data-list-region]');
        if (!region)
            return;
        const q = query.trim().toLowerCase();
        const filtered = q
            ? shares.filter((s) => (s.name || '').toLowerCase().includes(q) ||
                s.token.toLowerCase().includes(q) ||
                resourceName(s).toLowerCase().includes(q))
            : shares;
        region.innerHTML = loading
            ? renderSkeletonGrid(4)
            : filtered.length === 0
                ? renderEmptyState({
                    iconHtml: icon('share', 'h-5 w-5'),
                    title: shares.length === 0 ? '暂无分享链接' : '没有匹配的分享链接',
                    description: '在此将「订阅」或「组合订阅」与「规则方案」装配生成脱敏短链，不暴露上游真实地址，支持随时吊销。',
                    actionsHtml: shares.length === 0
                        ? `<button type="button" data-empty-new class="btn-primary h-9 px-4 text-xs font-medium">+ 创建第一个分享链接</button>`
                        : '',
                })
                : `<div class="grid gap-4 md:grid-cols-2">${filtered
                    .map((sh) => {
                    const exp = getExpiryBadge(sh.expires_at);
                    return `
                <div class="card-interactive flex flex-col justify-between p-5">
                  <div class="space-y-2.5">
                    <div class="flex items-start justify-between gap-3">
                      <div class="min-w-0">
                        <div class="flex items-center gap-2">
                          <h2 class="truncate text-[15px] font-semibold">${esc(sh.name || sh.token)}</h2>
                          <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-medium tabular-nums" style="background-color: ${exp.bg}; color: ${exp.color};">${exp.label}</span>
                        </div>
                        <div class="mono mt-1 truncate text-xs" style="color: var(--text-secondary);">/s/${esc(sh.token)}</div>
                      </div>
                      <span class="shrink-0 rounded-md px-2 py-0.5 text-[11px] font-medium uppercase" style="background-color: var(--bg-elevated); color: var(--text-secondary);">${esc(sh.default_target || 'auto')}</span>
                    </div>

                    <div class="flex flex-wrap items-center gap-2 text-xs">
                      <span class="rounded-md px-2 py-0.5 text-[11px] font-medium" style="background-color: var(--accent-tint); color: var(--accent-primary);">
                        ${sh.resource_type === 'subscription' ? '订阅' : '组合订阅'}：${esc(resourceName(sh))}
                      </span>
                      <span class="rounded-md border px-2 py-0.5 text-[11px]" style="background-color: var(--bg-elevated); border-color: var(--border-subtle); color: var(--text-secondary);">
                        方案：${esc(profileName(sh.profile_id))}
                      </span>
                    </div>
                  </div>

                  <div class="mt-4 flex items-center justify-between border-t pt-3" style="border-color: var(--border-subtle);">
                    <button type="button" data-sh-dist="${esc(sh.id)}" class="btn-secondary inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">${icon('qr', 'h-3.5 w-3.5')}<span>分发与二维码</span></button>
                    <button type="button" data-sh-del="${esc(sh.id)}" class="btn-danger-ghost focus-ring">${icon('trash', 'h-3.5 w-3.5')}<span>吊销</span></button>
                  </div>
                </div>`;
                })
                    .join('')}</div>`;
        region.querySelector('[data-empty-new]')?.addEventListener('click', () => openCreateDrawer());
        region.querySelectorAll('[data-sh-dist]').forEach((b) => {
            b.addEventListener('click', () => {
                const sh = shares.find((x) => x.id === b.dataset.shDist);
                if (sh)
                    openDistributionModal(sh);
            });
        });
        region.querySelectorAll('[data-sh-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const sh = shares.find((x) => x.id === b.dataset.shDel);
                if (!sh)
                    return;
                openConfirm({
                    title: '吊销分享链接',
                    description: `确认立即吊销「${sh.name || sh.token}」？吊销后所有使用 /s/${sh.token} 的客户端将无法继续拉取配置。`,
                    confirmText: '确认吊销',
                    onConfirm: async () => {
                        await api.deleteShare(sh.id);
                        ctx.toast('分享链接已吊销');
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
            const [sh, su, co, pr] = await Promise.all([
                api.listShares(),
                api.listSubscriptions(),
                api.listCollections(),
                api.listProfiles(),
            ]);
            if (ctx.isAlive && !ctx.isAlive()) return;
            shares = sh;
            subs = su;
            cols = co;
            profiles = pr;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive()) return;
            ctx.toast(err instanceof Error ? err.message : '加载分享链接失败', true);
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive()) return;
            loading = false;
            render();
            if (pendingDraft) {
                const d = pendingDraft;
                pendingDraft = null;
                openCreateDrawer(d);
            }
        }
    };
    load();
}
