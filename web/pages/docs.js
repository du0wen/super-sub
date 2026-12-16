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
                        <span class="w-12 shrink-0 rounded px-1.5 py-0.5 text-center text-[10px] font-bold" style="${METHOD_STYLE[ep.method] || METHOD_STYLE.GET}">${ep.method}</span>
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
                  <span class="rounded-md px-2 py-0.5 text-xs font-bold" style="${METHOD_STYLE[activeEp.method] || METHOD_STYLE.GET}">${activeEp.method}</span>
                  <code class="mono text-sm font-semibold">${esc(activeEp.path)}</code>
                  ${activeEp.requiresAuth ? `<span class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px]" style="background-color: var(--status-warning-soft); color: var(--status-warning);">${icon('lock', 'h-3 w-3')}需 X-API-Token</span>` : ''}
                </div>
                <p class="text-xs" style="color: var(--text-secondary);">${esc(activeEp.summary)}</p>
              </div>

              ${activeEp.parameters.length > 0
                        ? `<div class="space-y-2">
                      <h3 class="text-xs font-semibold">请求参数</h3>
                      <div class="overflow-x-auto rounded-[10px] border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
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
                <pre class="mono overflow-x-auto rounded-[10px] border p-3.5 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${esc(buildCurl(activeEp))}</pre>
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
        else {
            contentHtml = `
        <div class="grid gap-4 md:grid-cols-2">
          <div class="card-surface space-y-3 p-5">
            <h2 class="text-[15px] font-semibold">JS 沙箱脚本规范</h2>
            <p class="text-xs leading-relaxed" style="color: var(--text-secondary);">
              支持「节点改写脚本」「节点过滤脚本」「自定义脚本」三种用途。常用节点字段：<code class="mono">name</code>、<code class="mono">type</code>、<code class="mono">server</code>、<code class="mono">port</code>、<code class="mono">udp</code>、<code class="mono">tfo</code>。
            </p>
            <pre class="mono overflow-x-auto rounded-[10px] border p-3 text-xs" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">function operator(proxies, args) {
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
          <div class="inline-flex rounded-[10px] border p-1" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
            ${[
            { id: 'openapi', label: 'OpenAPI 接口文档' },
            { id: 'guide', label: '使用指南' },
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
                        <span class="w-12 shrink-0 rounded px-1.5 py-0.5 text-center text-[10px] font-bold" style="${METHOD_STYLE[ep.method] || METHOD_STYLE.GET}">${ep.method}</span>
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
                  <span class="rounded-md px-2 py-0.5 text-xs font-bold" style="${METHOD_STYLE[curEp.method] || METHOD_STYLE.GET}">${curEp.method}</span>
                  <code class="mono text-sm font-semibold">${esc(curEp.path)}</code>
                  ${curEp.requiresAuth ? `<span class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px]" style="background-color: var(--status-warning-soft); color: var(--status-warning);">${icon('lock', 'h-3 w-3')}需 X-API-Token</span>` : ''}
                </div>
                <p class="text-xs" style="color: var(--text-secondary);">${esc(curEp.summary)}</p>
              </div>
              ${curEp.parameters.length > 0
                ? `<div class="space-y-2">
                      <h3 class="text-xs font-semibold">请求参数</h3>
                      <div class="overflow-x-auto rounded-[10px] border" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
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
                <pre class="mono overflow-x-auto rounded-[10px] border p-3.5 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${esc(buildCurl(curEp))}</pre>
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
            <pre class="mono max-h-[65vh] overflow-auto rounded-[10px] border p-3.5 text-xs leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">${esc(rawYaml)}</pre>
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
