import { absoluteEndpoint, buildRulesPath, fetchRawWithMeta, renderTemplate, } from '../core/api.js';
import { bindCopyButtons, esc, renderCopyButton } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { renderProtocolBadge } from '../core/widgets.js';
function parseURILines(input) {
    return input
        .split('\n')
        .map((l) => l.trim())
        .filter(Boolean)
        .map((line) => {
        const m = line.match(/^([a-zA-Z0-9+-]+):\/\//);
        const protocol = m ? m[1].toLowerCase() : 'unknown';
        let name = '—';
        let host = '—';
        let port = '—';
        try {
            if (protocol === 'vmess') {
                const decoded = JSON.parse(atob(line.slice('vmess://'.length).trim()));
                name = decoded.ps || '—';
                host = decoded.add || '—';
                port = String(decoded.port || '—');
            }
            else {
                const u = new URL(line);
                name = decodeURIComponent(u.hash.replace(/^#/, '')) || '—';
                host = u.hostname || '—';
                port = u.port || '—';
            }
        }
        catch {
            const hashIdx = line.indexOf('#');
            if (hashIdx >= 0)
                name = decodeURIComponent(line.slice(hashIdx + 1));
        }
        return { protocol, name, host, port };
    });
}
export function mountLabPage(container, ctx) {
    let tab = 'rules';
    let ruleURL = '';
    let ruleFormat = 'auto';
    let ruleTarget = 'clash';
    let ruleGroup = 'Proxy';
    let noResolve = false;
    let ruleOut = '';
    let tplText = 'mixed-port: {{ mixed_port }}\nallow-lan: {{ allow_lan }}\nmode: rule';
    let varsText = '{\n  "mixed_port": 7890,\n  "allow_lan": true\n}';
    let tplOut = '';
    let uriInput = '';
    const computeRulesURL = () => ruleURL.trim()
        ? absoluteEndpoint(buildRulesPath({
            url: ruleURL.trim(),
            target: ruleTarget,
            format: ruleFormat,
            group: ruleGroup.trim() || undefined,
            noResolve,
        }))
        : '';
    const updateRuleURLBar = () => {
        const full = computeRulesURL();
        const inp = container.querySelector('[data-r-outurl]');
        const wrap = container.querySelector('[data-r-copywrap]');
        const btn = container.querySelector('[data-r-run]');
        if (inp) {
            inp.value = full || '填写规则集 URL 后自动生成...';
            inp.style.color = full ? 'var(--text-primary)' : 'var(--text-muted)';
        }
        if (wrap) {
            wrap.innerHTML = renderCopyButton(full, '复制');
            bindCopyButtons(wrap);
        }
        if (btn)
            btn.disabled = !ruleURL.trim();
    };
    const render = () => {
        const rulesFullURL = computeRulesURL();
        const parsedURIs = parseURILines(uriInput);
        let bodyHtml = '';
        if (tab === 'rules') {
            bodyHtml = `
        <div class="grid gap-6 lg:grid-cols-12">
          <div class="card-surface space-y-4 p-5 lg:col-span-5">
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">远程规则集 URL *</label>
              <input type="text" data-r-url placeholder="https://raw.githubusercontent.com/.../LocalAreaNetwork.list" value="${esc(ruleURL)}" class="input-base mono h-9 w-full px-3 text-xs" />
            </div>
            <div class="grid gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">源格式</label>
                <select data-r-fmt class="input-base h-9 w-full px-3 text-xs">
                  ${[
                ['auto', '自动识别 (auto)'],
                ['surge', 'Surge (.list)'],
                ['clash-domain', 'Clash Domain'],
                ['clash-ipcidr', 'Clash IPCIDR'],
                ['clash-classic', 'Clash Classic'],
                ['quanx', 'Quantumult X'],
            ]
                .map(([v, l]) => `<option value="${v}" ${ruleFormat === v ? 'selected' : ''}>${l}</option>`)
                .join('')}
                </select>
              </div>
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">目标客户端格式</label>
                <select data-r-tgt class="input-base h-9 w-full px-3 text-xs">
                  ${[
                ['clash', 'Clash / Mihomo'],
                ['surge', 'Surge'],
                ['singbox', 'sing-box (JSON)'],
                ['quanx', 'Quantumult X'],
            ]
                .map(([v, l]) => `<option value="${v}" ${ruleTarget === v ? 'selected' : ''}>${l}</option>`)
                .join('')}
                </select>
              </div>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">绑定策略组名称</label>
              <input type="text" data-r-grp value="${esc(ruleGroup)}" class="input-base h-9 w-full px-3 text-xs" />
            </div>
            <div class="flex items-center justify-between gap-3 rounded-[10px] border p-3.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
              <div class="min-w-0">
                <div class="text-xs font-medium" style="color: var(--text-primary);">跳过 DNS 解析 (no_resolve)</div>
                <div class="mt-0.5 text-[11px]" style="color: var(--text-secondary);">对 IP-CIDR 规则追加 no-resolve 参数，避免本地 DNS 泄漏</div>
              </div>
              <button type="button" role="switch" aria-checked="${noResolve ? 'true' : 'false'}" data-r-nr data-checked="${noResolve ? 'true' : 'false'}" class="toggle-switch focus-ring"></button>
            </div>
          </div>

          <div class="card-surface flex flex-col space-y-3 p-5 lg:col-span-7">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">生成的 /convert/rules 链接</span>
              <div class="flex items-center gap-2">
                <span data-r-copywrap>${renderCopyButton(rulesFullURL, '复制')}</span>
                <button type="button" data-r-run ${!ruleURL.trim() ? 'disabled' : ''} class="btn-primary inline-flex h-8 items-center gap-1.5 px-3.5 text-xs font-medium">${icon('play', 'h-3.5 w-3.5')}<span>立即转换预览</span></button>
              </div>
            </div>
            <input type="text" readonly data-r-outurl value="${esc(rulesFullURL || '填写规则集 URL 后自动生成...')}" class="input-base mono h-9 w-full px-3 text-xs" style="color: ${rulesFullURL ? 'var(--text-primary)' : 'var(--text-muted)'};" />
            <pre class="mono min-h-[300px] flex-1 overflow-auto rounded-[10px] border p-3.5 text-[12.5px] leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle); color: ${ruleOut ? 'var(--text-primary)' : 'var(--text-muted)'};">${esc(ruleOut || '转换后的规则集内容将显示在这里...')}</pre>
          </div>
        </div>
      `;
        }
        else if (tab === 'template') {
            bodyHtml = `
        <div class="grid gap-6 lg:grid-cols-12">
          <div class="card-surface space-y-4 p-5 lg:col-span-5">
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">Jinja2 / pongo2 模板内容</label>
              <textarea rows="9" data-t-tpl class="input-base mono w-full px-3 py-2.5 text-xs">${esc(tplText)}</textarea>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">模板变量 (JSON)</label>
              <textarea rows="6" data-t-vars class="input-base mono w-full px-3 py-2.5 text-xs">${esc(varsText)}</textarea>
            </div>
            <button type="button" data-t-run class="btn-primary inline-flex h-9 items-center gap-1.5 px-4 text-xs font-medium">${icon('play', 'h-3.5 w-3.5')}<span>执行渲染</span></button>
          </div>
          <div class="card-surface flex flex-col space-y-3 p-5 lg:col-span-7">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">渲染输出</span>
              ${renderCopyButton(tplOut, '复制输出')}
            </div>
            <pre class="mono min-h-[360px] flex-1 overflow-auto rounded-[10px] border p-3.5 text-[12.5px] leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle); color: ${tplOut ? 'var(--text-primary)' : 'var(--text-muted)'};">${esc(tplOut || '点击左侧「执行渲染」查看 Jinja2/pongo2 输出结果...')}</pre>
          </div>
        </div>
      `;
        }
        else {
            bodyHtml = `
        <div class="grid gap-6 lg:grid-cols-12">
          <div class="card-surface space-y-3 p-5 lg:col-span-5">
            <label class="block text-xs font-medium" style="color: var(--text-secondary);">粘贴代理节点 URI（每行一条，支持 ss / vmess / vless / trojan / hy2 / tuic）</label>
            <textarea rows="14" data-u-inp placeholder="vless://uuid@example.com:443?security=tls#HK-01&#10;hy2://pass@example.com:8443#JP-01" class="input-base mono w-full px-3 py-2.5 text-xs">${esc(uriInput)}</textarea>
          </div>
          <div class="card-surface space-y-3 p-5 lg:col-span-7">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">解析结果</span>
              <span data-u-cnt class="text-xs tabular-nums" style="color: var(--accent-cyan);">共 ${parsedURIs.length} 条</span>
            </div>
            <div class="max-h-[380px] overflow-auto rounded-[10px] border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>协议</th>
                    <th>节点名称</th>
                    <th>服务器</th>
                    <th class="text-right">端口</th>
                  </tr>
                </thead>
                <tbody data-u-tbody>
                  ${renderURIRows(parsedURIs)}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      `;
        }
        container.innerHTML = `
      <div class="space-y-5">
        <div class="inline-flex rounded-[10px] border p-1" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
          ${[
            { id: 'rules', label: '规则集转换' },
            { id: 'template', label: '模板渲染调试' },
            { id: 'uri', label: '节点 URI 检查' },
        ]
            .map((t) => `<button type="button" data-ltab="${t.id}" class="h-8 rounded-lg px-3.5 text-xs font-medium transition"
                style="${tab === t.id ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">${t.label}</button>`)
            .join('')}
        </div>
        ${bodyHtml}
      </div>
    `;
        bindCopyButtons(container);
        container.querySelectorAll('[data-ltab]').forEach((b) => {
            b.addEventListener('click', () => {
                tab = b.dataset.ltab;
                render();
            });
        });
        // Rules events
        container.querySelector('[data-r-url]')?.addEventListener('input', (e) => {
            ruleURL = e.target.value;
            updateRuleURLBar();
        });
        container.querySelector('[data-r-fmt]')?.addEventListener('change', (e) => {
            ruleFormat = e.target.value;
            updateRuleURLBar();
        });
        container.querySelector('[data-r-tgt]')?.addEventListener('change', (e) => {
            ruleTarget = e.target.value;
            updateRuleURLBar();
        });
        container.querySelector('[data-r-grp]')?.addEventListener('input', (e) => {
            ruleGroup = e.target.value;
            updateRuleURLBar();
        });
        container.querySelector('[data-r-nr]')?.addEventListener('click', (e) => {
            noResolve = !noResolve;
            const btn = e.currentTarget;
            btn.setAttribute('aria-checked', noResolve ? 'true' : 'false');
            btn.dataset.checked = noResolve ? 'true' : 'false';
            updateRuleURLBar();
        });
        container.querySelector('[data-r-run]')?.addEventListener('click', async (e) => {
            if (!ruleURL.trim())
                return ctx.toast('请输入远程规则集 URL', true);
            const btn = e.currentTarget;
            btn.disabled = true;
            btn.textContent = '转换中...';
            try {
                const res = await fetchRawWithMeta(buildRulesPath({
                    url: ruleURL.trim(),
                    target: ruleTarget,
                    format: ruleFormat,
                    group: ruleGroup.trim() || undefined,
                    noResolve,
                }));
                ruleOut = res.body;
                ctx.toast('规则转换成功');
                render();
            }
            catch (err) {
                ctx.toast(err instanceof Error ? err.message : '规则转换失败', true);
                render();
            }
        });
        // Template events
        container.querySelector('[data-t-tpl]')?.addEventListener('input', (e) => {
            tplText = e.target.value;
        });
        container.querySelector('[data-t-vars]')?.addEventListener('input', (e) => {
            varsText = e.target.value;
        });
        container.querySelector('[data-t-run]')?.addEventListener('click', async (e) => {
            const btn = e.currentTarget;
            btn.disabled = true;
            btn.textContent = '渲染中...';
            try {
                const vars = varsText.trim() ? JSON.parse(varsText) : {};
                tplOut = await renderTemplate(tplText, vars);
                ctx.toast('模板渲染成功');
                render();
            }
            catch (err) {
                ctx.toast(err instanceof Error ? err.message : '模板渲染失败', true);
                render();
            }
        });
        // URI events
        container.querySelector('[data-u-inp]')?.addEventListener('input', (e) => {
            uriInput = e.target.value;
            const parsed = parseURILines(uriInput);
            const tbody = container.querySelector('[data-u-tbody]');
            const cnt = container.querySelector('[data-u-cnt]');
            if (tbody)
                tbody.innerHTML = renderURIRows(parsed);
            if (cnt)
                cnt.textContent = `共 ${parsed.length} 条`;
        });
    };
    render();
}
function renderURIRows(list) {
    if (list.length === 0) {
        return `<tr><td colspan="4" class="px-3 py-10 text-center" style="color: var(--text-muted);">在左侧粘贴代理 URI 即可实时解析字段</td></tr>`;
    }
    return list
        .map((item) => `<tr>
      <td>${renderProtocolBadge(item.protocol)}</td>
      <td class="font-medium" style="color: var(--text-primary);">${esc(item.name)}</td>
      <td class="mono" style="color: var(--text-secondary);">${esc(item.host)}</td>
      <td class="mono text-right tabular-nums" style="color: var(--text-secondary);">${esc(item.port)}</td>
    </tr>`)
        .join('');
}
