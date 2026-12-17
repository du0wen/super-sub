import * as yaml from '../vendor/js-yaml.mjs';
import { absoluteEndpoint, fetchOpenAPIYaml } from '../core/api.js';
import { bindCopyButtons, downloadText, esc, renderCopyButton } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openModal } from '../core/overlays.js';
const METHOD_STYLE = {
    GET: 'background-color: rgba(16, 185, 129, 0.14); color: var(--status-success);',
    POST: 'background-color: var(--accent-tint); color: var(--accent-primary);',
    PUT: 'background-color: var(--status-warning-soft); color: var(--status-warning);',
    DELETE: 'background-color: var(--status-danger-soft); color: var(--status-danger);',
};
function classifyGroup(path) {
    if (path.startsWith('/convert'))
        return '无状态转换 (/convert)';
    if (path.startsWith('/s/'))
        return '分享分发 (/s/{token})';
    if (path.startsWith('/api/v1'))
        return '管理接口 (/api/v1)';
    return '健康与元信息';
}
function parseOpenAPI(raw) {
    if (!raw)
        return [];
    try {
        const doc = yaml.load(raw);
        if (!doc?.paths)
            return [];
        const list = [];
        for (const [path, methods] of Object.entries(doc.paths)) {
            for (const [method, op] of Object.entries(methods)) {
                const upper = method.toUpperCase();
                if (!['GET', 'POST', 'PUT', 'DELETE', 'PATCH'].includes(upper))
                    continue;
                list.push({
                    key: `${upper} ${path}`,
                    group: classifyGroup(path),
                    method: upper,
                    path,
                    summary: op.summary || path,
                    requiresAuth: Array.isArray(op.security) && op.security.length > 0,
                    parameters: op.parameters || [],
                    responses: Object.entries(op.responses || {}).map(([c, r]) => [c, r?.description || '']),
                    hasBody: !!op.requestBody,
                });
            }
        }
        return list;
    }
    catch {
        return [];
    }
}
export function mountDocsPage(container, ctx) {
    let tab = 'openapi';
    let rawYaml = '';
    let loadingYaml = false;
    let yamlErr = '';
    let search = '';
    let selectedKey = '';
    const buildCurl = (ep) => {
        const lines = [`curl -X ${ep.method} "${absoluteEndpoint(ep.path)}"`];
        if (ep.requiresAuth)
            lines.push(`  -H "X-API-Token: YOUR_TOKEN"`);
        if (ep.hasBody) {
            lines.push(`  -H "Content-Type: application/json"`);
            lines.push(`  -d '{}'`);
        }
        return lines.join(' \\\n');
    };
    const render = () => {
        const endpoints = parseOpenAPI(rawYaml);
        const q = search.trim().toLowerCase();
        const filtered = q
            ? endpoints.filter((e) => e.path.toLowerCase().includes(q) ||
                e.summary.toLowerCase().includes(q) ||
                e.method.toLowerCase().includes(q))
            : endpoints;
        const grouped = new Map();
        for (const ep of filtered) {
            const arr = grouped.get(ep.group) || [];
            arr.push(ep);
            grouped.set(ep.group, arr);
        }
        const activeEp = endpoints.find((e) => e.key === selectedKey) || filtered[0] || null;
        let contentHtml = '';
        if (tab === 'openapi') {
            if (loadingYaml) {
                contentHtml = `<div class="card-surface p-10 text-center text-xs" style="color: var(--text-secondary);">正在从后端加载 /openapi.yaml ...</div>`;
            }
            else if (yamlErr) {
                contentHtml = `<div class="card-surface space-y-3 p-6 text-xs"><div style="color: var(--status-danger);">${esc(yamlErr)}</div><button type="button" data-reload-yaml class="btn-secondary h-8 px-3 text-xs">重新加载</button></div>`;
            }
            else {
                const treeHtml = Array.from(grouped.entries())
                    .map(([groupName, list]) => `
            <div class="space-y-1.5">
              <div class="px-2 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--text-muted);">${esc(groupName)}</div>
              ${list
                    .map((ep) => {
                    const active = activeEp?.key === ep.key;
                    return `
                    <button type="button" data-ep-key="${esc(ep.key)}" class="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition"
                      style="${active ? 'background-color: var(--accent-tint); color: var(--text-primary);' : 'color: var(--text-secondary);'}">
                      <div class="flex min-w-0 items-center gap-2">
                        <span class="w-12 shrink-0 rounded px-1.5 py-0.5 text-center text-[10px] font-semibold" style="${METHOD_STYLE[ep.method] || METHOD_STYLE.GET}">${ep.method}</span>
                        <span class="mono truncate">${esc(ep.path)}</span>
                      </div>
                      ${ep.requiresAuth ? `<span style="color: var(--status-warning);">${icon('lock', 'h-3 w-3')}</span>` : ''}
                    </button>`;
                })
                    .join('')}
            </div>`)
                    .join('');
                const detailHtml = activeEp
                    ? `
            <div class="space-y-5">
              <div class="space-y-2 border-b pb-4" style="border-color: var(--border-subtle);">
                <div class="flex flex-wrap items-center gap-2.5">
                  <span class="rounded-md px-2 py-0.5 text-xs font-semibold" style="${METHOD_STYLE[activeEp.method] || METHOD_STYLE.GET}">${activeEp.method}</span>
                  <code class="mono text-sm font-semibold">${esc(activeEp.path)}</code>
                  ${activeEp.requiresAuth ? `<span class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px]" style="background-color: var(--status-warning-soft); color: var(--status-warning);">${icon('lock', 'h-3 w-3')}需 X-API-Token</span>` : ''}
                </div>
                <p class="text-xs" style="color: var(--text-secondary);">${esc(activeEp.summary)}</p>
              </div>

              ${activeEp.parameters.length > 0
                        ? `<div class="space-y-2">
                      <h3 class="text-xs font-semibold">请求参数</h3>
                      <div class="overflow-x-auto rounded-lg border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                        <table class="data-table">
                          <thead>
                            <tr>
                              <th>参数名</th>
                              <th>位置</th>
                              <th>类型</th>
                              <th>必填</th>
                              <th>默认值</th>
                            </tr>
                          </thead>
                          <tbody>
                            ${activeEp.parameters
                            .map((p) => `<tr>
                                <td class="mono font-semibold" style="color: var(--text-primary);">${esc(p.name)}</td>
                                <td style="color: var(--text-secondary);">${esc(p.in)}</td>
                                <td class="mono" style="color: var(--accent-cyan);">${esc(p.schema?.type || 'string')}</td>
                                <td>${p.required ? `<span style="color: var(--status-danger);">是</span>` : `<span style="color: var(--text-muted);">否</span>`}</td>
                                <td class="mono" style="color: var(--text-muted);">${p.schema?.default !== undefined ? esc(String(p.schema.default)) : '—'}</td>
                              </tr>`)
                            .join('')}
                          </tbody>
                        </table>
                      </div>
                    </div>`
                        : ''}

              <div class="space-y-2">
                <h3 class="text-xs font-semibold">响应状态</h3>
                <div class="flex flex-wrap gap-2">
                  ${activeEp.responses
                        .map(([code, desc]) => `
                    <div class="rounded-lg border px-3 py-1.5 text-xs" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                      <span class="mono font-semibold" style="color: ${code.startsWith('2') ? 'var(--status-success)' : 'var(--status-warning)'};">${esc(code)}</span>
                      <span style="color: var(--text-secondary);">${esc(desc)}</span>
                    </div>`)
                        .join('')}
                </div>
              </div>

              <div class="space-y-2">
                <div class="flex items-center justify-between">
                  <h3 class="text-xs font-semibold">cURL 示例</h3>
                  ${renderCopyButton(buildCurl(activeEp), '复制 cURL')}
                </div>
                <pre class="mono overflow-x-auto rounded-lg border p-3.5 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${esc(buildCurl(activeEp))}</pre>
              </div>
            </div>`
                    : `<div class="py-12 text-center text-xs" style="color: var(--text-muted);">请选择左侧接口查看详情</div>`;
                contentHtml = `
          <div class="grid gap-5 lg:grid-cols-12">
            <div class="card-surface max-h-[640px] space-y-4 overflow-y-auto p-4 lg:col-span-4">${treeHtml}</div>
            <div class="card-surface p-5 lg:col-span-8">${detailHtml}</div>
          </div>
        `;
            }
        }
        else if (tab === 'guide') {
            contentHtml = `
        <div class="grid gap-4 md:grid-cols-2">
          <div class="card-surface space-y-2.5 p-5">
            <h2 class="text-[15px] font-semibold">托管分发标准工作流（full 模式）</h2>
            <ol class="list-inside list-decimal space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
              <li>在 <strong>订阅管理</strong> 接入远程订阅或本地节点，按需配置「节点处理」清洗步骤。</li>
              <li>如需多机场聚合，在 <strong>组合订阅</strong> 选择多个订阅并调整合并顺序。</li>
              <li>在 <strong>规则方案</strong> 导入第三方规则（支持 Clash / Mihomo、Sing-box、Surge、ACL4SSR）或自定义策略组、规则集与客户端模板。</li>
              <li>在 <strong>分享链接</strong> 将「订阅/组合」与「规则方案」装配生成脱敏短链（<code class="mono">/s/{token}</code>），通过二维码或一键导入投递给客户端。</li>
            </ol>
          </div>
          <div class="card-surface space-y-2.5 p-5">
            <h2 class="text-[15px] font-semibold">full 与 stateless 双模式说明</h2>
            <p class="text-xs leading-relaxed" style="color: var(--text-secondary);">
              <strong>stateless（无状态模式）</strong>：不依赖数据库，仅提供 <code class="mono">/convert/*</code> 即时转换与「规则与模板」调试，适合轻量容器或公共转换站部署。
            </p>
            <p class="text-xs leading-relaxed" style="color: var(--text-secondary);">
              <strong>full（完整模式）</strong>：通过 <code class="mono">-mode full</code> 启动，启用 SQLite 持久化与 <code class="mono">/api/v1/*</code>、<code class="mono">/s/{token}</code> 脱敏分发能力。
            </p>
          </div>
        </div>
      `;
        }
        else if (tab === 'clients') {
            contentHtml = `
        <div class="space-y-4">
          <div class="card-surface space-y-3 p-5">
            <h2 class="text-[15px] font-semibold">各分流客户端导入能力总览</h2>
            <p class="text-xs leading-relaxed" style="color: var(--text-secondary);">
              主流客户端均不支持单独订阅远程策略组，因此在分享弹窗中切换上方目标平台即可获取对应客户端的专属导入方式：
            </p>
            <div class="overflow-x-auto rounded-lg border" style="border-color: var(--border-subtle);">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>客户端</th>
                    <th>目标格式</th>
                    <th>推荐导入方式</th>
                    <th>一键导入支持</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td class="font-medium">Clash / Mihomo</td>
                    <td class="mono">mihomo</td>
                    <td>完整配置（节点 + 策略组 + 规则）</td>
                    <td>支持（<code class="mono">clash://install-config</code>）</td>
                  </tr>
                  <tr>
                    <td class="font-medium">sing-box</td>
                    <td class="mono">singbox</td>
                    <td>完整配置（JSON Profile）</td>
                    <td>支持（<code class="mono">sing-box://import-remote-profile</code>）</td>
                  </tr>
                  <tr>
                    <td class="font-medium">Surge / Surfboard</td>
                    <td class="mono">surge</td>
                    <td>完整配置（<code class="mono">.conf</code>）</td>
                    <td>支持（<code class="mono">surge:///install-config</code>）</td>
                  </tr>
                  <tr>
                    <td class="font-medium">Shadowrocket（小火箭）</td>
                    <td class="mono">mixed + surge</td>
                    <td>首页节点订阅 + 配置页 <code class="mono">.conf</code>（两步）</td>
                    <td>支持（节点与配置分两个按钮）</td>
                  </tr>
                  <tr>
                    <td class="font-medium">Quantumult X（圈 X）</td>
                    <td class="mono">quanx</td>
                    <td>客户端「配置文件 → 下载」粘贴完整配置</td>
                    <td>仅支持节点订阅（<code class="mono">add-resource</code>）</td>
                  </tr>
                  <tr>
                    <td class="font-medium">V2Ray / NekoBox / 通用</td>
                    <td class="mono">mixed / uri / json</td>
                    <td>纯节点订阅或纯文本 / JSON</td>
                    <td>复制链接或扫描二维码</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <div class="card-surface space-y-2.5 p-5">
              <h2 class="text-[15px] font-semibold">Clash / Mihomo（Verge / FlClash / Stash）</h2>
              <ul class="space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
                <li><strong>标准导入</strong>：在分享弹窗切换到 <code class="mono">mihomo</code>，直接点击「一键导入 Clash / Mihomo」即可一次性导入节点、策略组与规则。</li>
                <li><strong>外部节点源</strong>：若自行维护主配置，可展开「外部节点源」复制纯节点链接填入 <code class="mono">proxy-providers</code>。</li>
              </ul>
            </div>

            <div class="card-surface space-y-2.5 p-5">
              <h2 class="text-[15px] font-semibold">Shadowrocket（小火箭）</h2>
              <ol class="list-inside list-decimal space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
                <li>切换到 <code class="mono">mixed</code>，点击 <strong>Shadowrocket 节点</strong> 将节点订阅导入首页（仅管理节点，不含策略组）。</li>
                <li>若绑定了规则方案，再点击 <strong>Shadowrocket 配置</strong>，将 <code class="mono">.conf</code> 完整配置（含策略组与规则）导入配置页并启用。</li>
              </ol>
            </div>

            <div class="card-surface space-y-2.5 p-5">
              <h2 class="text-[15px] font-semibold">Quantumult X（圈 X）</h2>
              <ul class="space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
                <li><strong>整套覆盖（会替换本地配置）</strong>：切换到 <code class="mono">quanx</code>，复制上方「完整配置」链接，在 QuanX <strong>设置 → 配置文件 → 下载</strong> 中粘贴即可一次写入节点、策略组与分流（可将个人 <code class="mono">[dns]</code> / <code class="mono">[rewrite_local]</code> 预先写入 <code class="mono">quanx</code> 基础模板）。</li>
                <li><strong>无损追加（推荐老用户）</strong>：点击 <strong>一键追加节点与分流</strong>（<code class="mono">add-resource</code> 同时追加 <code class="mono">server_remote</code> 与 <code class="mono">filter_remote</code>，不覆盖本地 DNS/重写/MITM），再点击 <strong>复制 [policy] 策略段</strong> 粘贴到 QuanX <strong>配置文件 → 编辑</strong> 即可。</li>
              </ul>
            </div>

            <div class="card-surface space-y-2.5 p-5">
              <h2 class="text-[15px] font-semibold">Surge / Surfboard</h2>
              <ul class="space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
                <li><strong>标准导入</strong>：切换到 <code class="mono">surge</code>，点击「一键导入 Surge」即可导入完整配置。</li>
                <li><strong>外部节点源</strong>：展开「外部节点源」复制纯节点链接，可挂载到已有配置的 <code class="mono">policy-path</code> 中。</li>
              </ul>
            </div>

            <div class="card-surface space-y-2.5 p-5">
              <h2 class="text-[15px] font-semibold">sing-box（SFA / SFI / SFM）</h2>
              <ul class="space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
                <li><strong>标准导入</strong>：切换到 <code class="mono">singbox</code>，点击「一键导入 sing-box」或复制完整配置链接在客户端导入远程 Profile（完整 JSON，包含出站与路由）。</li>
              </ul>
            </div>

            <div class="card-surface space-y-2.5 p-5">
              <h2 class="text-[15px] font-semibold">为什么默认只显示完整配置链接？</h2>
              <ul class="space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
                <li><strong>默认模式（auto）</strong>：服务端会根据客户端请求头自动识别输出格式。</li>
                <li><strong>节点解耦、规则与策略强绑定</strong>：只有纯节点链接适合作为外部源被复用；分流规则强依赖方案里的策略组名称，单独导入规则会导致策略不生效，因此弹窗默认只保留主链接与可折叠的外部节点源。</li>
              </ul>
            </div>
          </div>
        </div>
      `;
        }
        else {
            contentHtml = `
        <div class="grid gap-4 md:grid-cols-2">
          <div class="card-surface space-y-3 p-5">
            <h2 class="text-[15px] font-semibold">JS 沙箱脚本规范</h2>
            <p class="text-xs leading-relaxed" style="color: var(--text-secondary);">
              支持「节点改写脚本」「节点过滤脚本」「自定义脚本」三种用途。常用节点字段：<code class="mono">name</code>、<code class="mono">type</code>、<code class="mono">server</code>、<code class="mono">port</code>、<code class="mono">udp</code>、<code class="mono">tfo</code>。
            </p>
            <pre class="mono overflow-x-auto rounded-lg border p-3 text-xs" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">function operator(proxies, args) {
  return proxies.map(function(p) {
    p.name = p.name.replace(/官网|剩余流量/g, "").trim();
    return p;
  });
}</pre>
          </div>
          <div class="card-surface space-y-3 p-5">
            <h2 class="text-[15px] font-semibold">内置节点处理步骤说明</h2>
            <ul class="space-y-1.5 text-xs leading-relaxed" style="color: var(--text-secondary);">
              <li><strong>过滤无效节点</strong>：自动剔除流量提示、到期时间、官网域名等非代理节点。</li>
              <li><strong>正则保留 / 排除</strong>：按节点名称正则匹配筛选，每行一条规则。</li>
              <li><strong>正则重命名</strong>：使用 <code class="mono">原正则@替换词</code> 格式批量改名。</li>
              <li><strong>协议参数覆写</strong>：统一开关 UDP、TCP Fast Open 与跳过证书校验。</li>
            </ul>
          </div>
        </div>
      `;
        }
        container.innerHTML = `
      <div class="space-y-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="inline-flex rounded-lg border p-1" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
            ${[
            { id: 'openapi', label: 'OpenAPI 接口文档' },
            { id: 'guide', label: '使用指南' },
            { id: 'clients', label: '客户端导入指南' },
            { id: 'reference', label: '脚本与规则参考' },
        ]
            .map((t) => `<button type="button" data-dtab="${t.id}" class="h-8 rounded-lg px-3.5 text-xs font-medium transition"
                  style="${tab === t.id ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">${t.label}</button>`)
            .join('')}
          </div>

          ${tab === 'openapi'
            ? `<div class="flex flex-wrap items-center gap-2">
                  <div class="relative">
                    <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--text-muted);">${icon('search', 'h-3.5 w-3.5')}</span>
                    <input type="text" data-api-search placeholder="检索接口路径或说明..." value="${esc(search)}" class="input-base h-8 w-52 pl-8 pr-3 text-xs" />
                  </div>
                  <button type="button" data-raw-yaml ${!rawYaml ? 'disabled' : ''} class="btn-secondary inline-flex h-8 items-center gap-1.5 px-3 text-xs">${icon('fileCode', 'h-3.5 w-3.5')}<span>查看原始 YAML</span></button>
                  <button type="button" data-dl-yaml ${!rawYaml ? 'disabled' : ''} class="btn-secondary inline-flex h-8 items-center gap-1.5 px-3 text-xs">${icon('download', 'h-3.5 w-3.5')}<span>下载 openapi.yaml</span></button>
                </div>`
            : ''}
        </div>
        <div data-docs-body>${contentHtml}</div>
      </div>
    `;
        const docsBody = container.querySelector('[data-docs-body]');
        const bindBodyEvents = () => {
            if (!docsBody) return;
            bindCopyButtons(docsBody);
            docsBody.querySelectorAll('[data-ep-key]').forEach((b) => {
                b.addEventListener('click', () => {
                    selectedKey = b.dataset.epKey || '';
                    renderOpenAPIOnly();
                });
            });
            docsBody.querySelector('[data-reload-yaml]')?.addEventListener('click', loadOpenAPI);
        };
        const renderOpenAPIOnly = () => {
            if (!docsBody || tab !== 'openapi') return;
            const eps = parseOpenAPI(rawYaml);
            const ql = search.trim().toLowerCase();
            const flt = ql
                ? eps.filter((e) => e.path.toLowerCase().includes(ql) || e.summary.toLowerCase().includes(ql) || e.method.toLowerCase().includes(ql))
                : eps;
            const grp = new Map();
            for (const ep of flt) {
                const arr = grp.get(ep.group) || [];
                arr.push(ep);
                grp.set(ep.group, arr);
            }
            const curEp = eps.find((e) => e.key === selectedKey) || flt[0] || null;
            const tHtml = Array.from(grp.entries())
                .map(([groupName, list]) => `
            <div class="space-y-1.5">
              <div class="px-2 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--text-muted);">${esc(groupName)}</div>
              ${list
                .map((ep) => {
                const active = curEp?.key === ep.key;
                return `
                    <button type="button" data-ep-key="${esc(ep.key)}" class="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition"
                      style="${active ? 'background-color: var(--accent-tint); color: var(--text-primary);' : 'color: var(--text-secondary);'}">
                      <div class="flex min-w-0 items-center gap-2">
                        <span class="w-12 shrink-0 rounded px-1.5 py-0.5 text-center text-[10px] font-semibold" style="${METHOD_STYLE[ep.method] || METHOD_STYLE.GET}">${ep.method}</span>
                        <span class="mono truncate">${esc(ep.path)}</span>
                      </div>
                      ${ep.requiresAuth ? `<span style="color: var(--status-warning);">${icon('lock', 'h-3 w-3')}</span>` : ''}
                    </button>`;
            })
                .join('')}
            </div>`)
                .join('');
            const dHtml = curEp
                ? `
            <div class="space-y-5">
              <div class="space-y-2 border-b pb-4" style="border-color: var(--border-subtle);">
                <div class="flex flex-wrap items-center gap-2.5">
                  <span class="rounded-md px-2 py-0.5 text-xs font-semibold" style="${METHOD_STYLE[curEp.method] || METHOD_STYLE.GET}">${curEp.method}</span>
                  <code class="mono text-sm font-semibold">${esc(curEp.path)}</code>
                  ${curEp.requiresAuth ? `<span class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px]" style="background-color: var(--status-warning-soft); color: var(--status-warning);">${icon('lock', 'h-3 w-3')}需 X-API-Token</span>` : ''}
                </div>
                <p class="text-xs" style="color: var(--text-secondary);">${esc(curEp.summary)}</p>
              </div>
              ${curEp.parameters.length > 0
                ? `<div class="space-y-2">
                      <h3 class="text-xs font-semibold">请求参数</h3>
                      <div class="overflow-x-auto rounded-lg border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                        <table class="data-table">
                          <thead>
                            <tr>
                              <th>参数名</th>
                              <th>位置</th>
                              <th>类型</th>
                              <th>必填</th>
                              <th>默认值</th>
                            </tr>
                          </thead>
                          <tbody>
                            ${curEp.parameters
                    .map((p) => `<tr>
                                <td class="mono font-semibold" style="color: var(--text-primary);">${esc(p.name)}</td>
                                <td style="color: var(--text-secondary);">${esc(p.in)}</td>
                                <td class="mono" style="color: var(--accent-cyan);">${esc(p.schema?.type || 'string')}</td>
                                <td>${p.required ? `<span style="color: var(--status-danger);">是</span>` : `<span style="color: var(--text-muted);">否</span>`}</td>
                                <td class="mono" style="color: var(--text-muted);">${p.schema?.default !== undefined ? esc(String(p.schema.default)) : '—'}</td>
                              </tr>`)
                    .join('')}
                          </tbody>
                        </table>
                      </div>
                    </div>`
                : ''}
              <div class="space-y-2">
                <h3 class="text-xs font-semibold">响应状态</h3>
                <div class="flex flex-wrap gap-2">
                  ${curEp.responses
                .map(([code, desc]) => `
                    <div class="rounded-lg border px-3 py-1.5 text-xs" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                      <span class="mono font-semibold" style="color: ${code.startsWith('2') ? 'var(--status-success)' : 'var(--status-warning)'};">${esc(code)}</span>
                      <span style="color: var(--text-secondary);">${esc(desc)}</span>
                    </div>`)
                .join('')}
                </div>
              </div>
              <div class="space-y-2">
                <div class="flex items-center justify-between">
                  <h3 class="text-xs font-semibold">cURL 示例</h3>
                  ${renderCopyButton(buildCurl(curEp), '复制 cURL')}
                </div>
                <pre class="mono overflow-x-auto rounded-lg border p-3.5 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${esc(buildCurl(curEp))}</pre>
              </div>
            </div>`
                : `<div class="py-12 text-center text-xs" style="color: var(--text-muted);">请选择左侧接口查看详情</div>`;
            docsBody.innerHTML = `
          <div class="grid gap-5 lg:grid-cols-12">
            <div class="card-surface max-h-[640px] space-y-4 overflow-y-auto p-4 lg:col-span-4">${tHtml}</div>
            <div class="card-surface p-5 lg:col-span-8">${dHtml}</div>
          </div>
        `;
            bindBodyEvents();
        };
        bindBodyEvents();
        container.querySelectorAll('[data-dtab]').forEach((b) => {
            b.addEventListener('click', () => {
                tab = b.dataset.dtab;
                render();
            });
        });
        container.querySelector('[data-api-search]')?.addEventListener('input', (e) => {
            search = e.target.value;
            renderOpenAPIOnly();
        });
        container.querySelector('[data-dl-yaml]')?.addEventListener('click', () => {
            if (!rawYaml)
                return;
            downloadText('openapi.yaml', rawYaml, 'application/yaml;charset=utf-8');
            ctx.toast('已下载 openapi.yaml');
        });
        container.querySelector('[data-raw-yaml]')?.addEventListener('click', () => {
            openModal({
                title: 'openapi.yaml 原始契约',
                maxWidth: 'max-w-3xl',
                bodyHtml: `
          <div class="space-y-3">
            <div class="flex justify-end">${renderCopyButton(rawYaml, '复制 YAML')}</div>
            <pre class="mono max-h-[65vh] overflow-auto rounded-lg border p-3.5 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${esc(rawYaml)}</pre>
          </div>
        `,
                onMount: (body) => bindCopyButtons(body),
            });
        });
    };
    const loadOpenAPI = async () => {
        loadingYaml = true;
        yamlErr = '';
        render();
        try {
            const txt = await fetchOpenAPIYaml();
            if (ctx.isAlive && !ctx.isAlive()) return;
            rawYaml = txt;
        }
        catch (err) {
            if (ctx.isAlive && !ctx.isAlive()) return;
            yamlErr = err instanceof Error ? err.message : '加载 openapi.yaml 失败';
        }
        finally {
            if (ctx.isAlive && !ctx.isAlive()) return;
            loadingYaml = false;
            render();
        }
    };
    loadOpenAPI();
}
