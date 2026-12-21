import { absoluteEndpoint, buildConvertPath, fetchRawWithMeta, } from '../core/api.js';
import { bindCopyButtons, downloadText, esc, renderCopyButton } from '../core/dom.js';
import { icon } from '../core/icons.js';
import { openModal } from '../core/overlays.js';
import { parseSubInfoHeader, renderQrCodeInto, renderTrafficBar } from '../core/widgets.js';
const TARGETS = [
    { value: 'mihomo', label: 'Mihomo (Clash.Meta)' },
    { value: 'clash', label: 'Clash' },
    { value: 'singbox', label: 'sing-box' },
    { value: 'surge', label: 'Surge' },
    { value: 'quanx', label: 'Quantumult X' },
    { value: 'uri', label: 'URI 明文列表' },
    { value: 'mixed', label: 'Mixed (Base64)' },
    { value: 'json', label: 'JSON (IR)' },
    { value: 'auto', label: 'Auto (按 UA 自动识别)' },
];
export function mountConverterPage(container, ctx) {
    let mode = 'config';
    let urlsText = '';
    let target = 'mihomo';
    let configURL = '';
    let expand = true;
    let ua = '';
    let include = '';
    let exclude = '';
    let rename = '';
    let emoji = true;
    let useless = true;
    let sort = false;
    let dedup = false;
    let appendType = false;
    let fdn = true;
    let udp = 'unset';
    let tfo = 'unset';
    let scv = 'unset';
    let showAdvanced = false;
    let previewBody = '';
    let proxyCount = null;
    let userInfo = null;
    const buildParams = (joined) => ({
        mode,
        url: joined,
        target,
        config: configURL.trim() || undefined,
        expand,
        ua: ua.trim() || undefined,
        include: include.trim() || undefined,
        exclude: exclude.trim() || undefined,
        rename: rename.trim() || undefined,
        emoji,
        useless,
        sort,
        dedup,
        append_type: appendType,
        udp,
        tfo,
        scv,
        fdn,
    });
    const computeFullURL = () => {
        const joined = urlsText
            .split('\n')
            .map((s) => s.trim())
            .filter(Boolean)
            .join('|');
        if (!joined)
            return '';
        return absoluteEndpoint(buildConvertPath(buildParams(joined)));
    };
    const updateOutputBar = () => {
        const fullURL = computeFullURL();
        const urlInput = container.querySelector('[data-out-url]');
        const copyWrap = container.querySelector('[data-out-copy-wrap]');
        const qrBtn = container.querySelector('[data-out-qr]');
        const prevBtn = container.querySelector('[data-out-preview]');
        if (urlInput) {
            urlInput.value = fullURL || '输入订阅源后自动生成转换链接...';
            urlInput.style.color = fullURL ? 'var(--text-primary)' : 'var(--text-muted)';
        }
        if (copyWrap) {
            copyWrap.innerHTML = renderCopyButton(fullURL, '复制链接');
            bindCopyButtons(copyWrap);
        }
        if (qrBtn)
            qrBtn.disabled = !fullURL;
        if (prevBtn)
            prevBtn.disabled = !fullURL;
    };
    const render = () => {
        const fullURL = computeFullURL();
        const subInfo = parseSubInfoHeader(userInfo);
        container.innerHTML = `
      <div class="grid gap-6 lg:grid-cols-12">
        <div class="space-y-4 lg:col-span-5">
          <div class="card-surface space-y-4 p-5">
            <div>
              <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">订阅源 URL 或节点 URI（每行一条）</label>
              <textarea rows="4" data-f-urls placeholder="https://example.com/sub&#10;ss://YWVzLTEyOC1nY206dGVzdA==@192.0.2.1:8888#HK-Node" class="input-base mono w-full px-3 py-2.5 text-xs">${esc(urlsText)}</textarea>
            </div>

            <div class="grid gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">输出形态</label>
                <div class="grid grid-cols-2 rounded-lg border p-1" style="background-color: var(--bg-recessed); border-color: var(--border-subtle);">
                  <button type="button" data-mode="config" class="h-7 rounded-lg text-xs font-medium transition" style="${mode === 'config' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">完整配置</button>
                  <button type="button" data-mode="nodes" class="h-7 rounded-lg text-xs font-medium transition" style="${mode === 'nodes' ? 'background-color: var(--accent-primary); color: #fff;' : 'color: var(--text-secondary);'}">仅节点列表</button>
                </div>
              </div>
              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">目标客户端</label>
                <select data-f-target class="input-base h-9 w-full px-3 text-xs">
                  ${TARGETS.map((t) => `<option value="${t.value}" ${target === t.value ? 'selected' : ''}>${esc(t.label)}</option>`).join('')}
                </select>
              </div>
            </div>

            ${mode === 'config'
            ? `<div class="space-y-3">
                    <div>
                      <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">远程规则方案 URL（可选）</label>
                      <input type="text" data-f-config placeholder="https://raw.githubusercontent.com/.../ACL4SSR.ini" value="${esc(configURL)}" class="input-base mono h-9 w-full px-3 text-xs" />
                    </div>
                    <div class="flex items-center justify-between gap-3 rounded-lg border px-3 py-2.5" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                      <span class="text-xs" style="color: var(--text-secondary);">展开远程规则集为内联规则</span>
                      <button type="button" role="switch" aria-checked="${expand ? 'true' : 'false'}" data-f-expand data-checked="${expand ? 'true' : 'false'}" class="toggle-switch focus-ring"></button>
                    </div>
                  </div>`
            : ''}

            <div class="space-y-2.5 border-t pt-3.5" style="border-color: var(--border-subtle);">
              <div class="text-xs font-medium" style="color: var(--text-secondary);">节点处理快捷选项</div>
              <div class="grid grid-cols-2 gap-2 text-xs">
                ${[
            { k: 'useless', l: '过滤无效节点', v: useless },
            { k: 'emoji', l: '国旗 Emoji', v: emoji },
            { k: 'dedup', l: '重名去重', v: dedup },
            { k: 'sort', l: '名称排序', v: sort },
            { k: 'append_type', l: '追加协议标签', v: appendType },
            { k: 'fdn', l: '过滤不支持节点', v: fdn },
        ]
            .map((o) => `<label class="flex cursor-pointer items-center justify-between gap-2 rounded-lg border px-3 py-2" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <span>${o.l}</span>
                    <input type="checkbox" data-toggle="${o.k}" ${o.v ? 'checked' : ''} class="accent-indigo-600" />
                  </label>`)
            .join('')}
              </div>
            </div>

            <button type="button" data-adv-btn class="flex w-full items-center justify-between border-t pt-3.5 text-xs font-medium" style="border-color: var(--border-subtle); color: var(--text-secondary);">
              <span>正则筛选、协议覆写与请求 UA</span>
              <span>${showAdvanced ? '收起' : '展开'}</span>
            </button>

            ${showAdvanced
            ? `<div class="space-y-3">
                    <div>
                      <label class="mb-1 block text-xs font-medium" style="color: var(--text-secondary);">上游请求 User-Agent</label>
                      <input type="text" data-f-ua placeholder="例如: Clash.Meta" value="${esc(ua)}" class="input-base mono h-9 w-full px-3 text-xs" />
                    </div>
                    <div class="grid gap-3 sm:grid-cols-2">
                      <div>
                        <label class="mb-1 block text-xs font-medium" style="color: var(--text-secondary);">包含正则 (include)</label>
                        <input type="text" data-f-inc placeholder="香港|新加坡" value="${esc(include)}" class="input-base mono h-9 w-full px-3 text-xs" />
                      </div>
                      <div>
                        <label class="mb-1 block text-xs font-medium" style="color: var(--text-secondary);">排除正则 (exclude)</label>
                        <input type="text" data-f-exc placeholder="过期|剩余流量" value="${esc(exclude)}" class="input-base mono h-9 w-full px-3 text-xs" />
                      </div>
                    </div>
                    <div>
                      <label class="mb-1 block text-xs font-medium" style="color: var(--text-secondary);">重命名规则 (原正则@替换词)</label>
                      <input type="text" data-f-ren placeholder="\\s*VIP\\s*@ " value="${esc(rename)}" class="input-base mono h-9 w-full px-3 text-xs" />
                    </div>
                    <div class="grid grid-cols-3 gap-2">
                      ${[
                { k: 'udp', l: 'UDP 转发', v: udp },
                { k: 'tfo', l: 'TCP Fast Open', v: tfo },
                { k: 'scv', l: '跳过证书校验', v: scv },
            ]
                .map((o) => `<div>
                            <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">${o.l}</label>
                            <select data-f-tri="${o.k}" class="input-base h-8 w-full px-2 text-xs">
                              <option value="unset" ${o.v === 'unset' ? 'selected' : ''}>保持原样</option>
                              <option value="true" ${o.v === 'true' ? 'selected' : ''}>强制开启</option>
                              <option value="false" ${o.v === 'false' ? 'selected' : ''}>强制关闭</option>
                            </select>
                          </div>`)
                .join('')}
                    </div>
                  </div>`
            : ''}
          </div>
        </div>

        <div class="flex flex-col space-y-4 lg:col-span-7">
          <div class="card-surface space-y-3 p-5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">生成的订阅转换链接</span>
              <div class="flex flex-wrap items-center gap-2">
                <span data-out-copy-wrap>${renderCopyButton(fullURL, '复制链接')}</span>
                <button type="button" data-out-qr ${!fullURL ? 'disabled' : ''} class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">
                  ${icon('qr', 'h-3.5 w-3.5')}<span>二维码</span>
                </button>
                <button type="button" data-out-preview ${!fullURL ? 'disabled' : ''} class="btn-primary focus-ring inline-flex h-8 items-center gap-1.5 px-3.5 text-xs font-medium">
                  ${icon('play', 'h-3.5 w-3.5')}<span>在线预览</span>
                </button>
              </div>
            </div>

            <input type="text" readonly data-out-url value="${esc(fullURL || '输入订阅源后自动生成转换链接...')}" class="input-base mono h-9 w-full px-3 text-xs" style="color: ${fullURL ? 'var(--text-primary)' : 'var(--text-muted)'};" />

            ${proxyCount || subInfo
            ? `<div class="space-y-2 rounded-lg border p-3" style="background-color: var(--bg-elevated); border-color: var(--border-subtle);">
                    <div class="flex items-center justify-between text-xs">
                      <span style="color: var(--text-secondary);">响应遥测</span>
                      ${proxyCount ? `<span class="font-semibold tabular-nums" style="color: var(--accent-cyan);">输出节点数：${esc(proxyCount)}</span>` : ''}
                    </div>
                    ${renderTrafficBar(subInfo)}
                  </div>`
            : ''}
          </div>

          <div class="card-surface flex min-h-[420px] flex-1 flex-col p-5">
            <div class="mb-3 flex items-center justify-between">
              <span class="text-xs font-medium" style="color: var(--text-secondary);">配置源码预览</span>
              <div class="flex items-center gap-2">
                ${renderCopyButton(previewBody, '复制配置')}
                <button type="button" data-out-dl ${!previewBody ? 'disabled' : ''} class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-3 text-xs font-medium">
                  ${icon('download', 'h-3.5 w-3.5')}<span>下载</span>
                </button>
              </div>
            </div>
            <pre class="mono flex-1 overflow-auto rounded-lg border p-3.5 text-[12.5px] leading-relaxed" style="background-color: var(--bg-recessed); border-color: var(--border-subtle); color: ${previewBody ? 'var(--text-primary)' : 'var(--text-muted)'}; max-height: 520px;">${esc(previewBody || '点击右上角「在线预览」在此查看实时转换输出...')}</pre>
          </div>
        </div>
      </div>
    `;
        bindCopyButtons(container);
        container.querySelector('[data-f-urls]')?.addEventListener('input', (e) => {
            urlsText = e.target.value;
            updateOutputBar();
        });
        container.querySelectorAll('[data-mode]').forEach((b) => {
            b.addEventListener('click', () => {
                mode = b.dataset.mode;
                render();
            });
        });
        container.querySelector('[data-f-target]')?.addEventListener('change', (e) => {
            target = e.target.value;
            updateOutputBar();
        });
        container.querySelector('[data-f-config]')?.addEventListener('input', (e) => {
            configURL = e.target.value;
            updateOutputBar();
        });
        container.querySelector('[data-f-expand]')?.addEventListener('click', (e) => {
            expand = !expand;
            const btn = e.currentTarget;
            btn.setAttribute('aria-checked', expand ? 'true' : 'false');
            btn.dataset.checked = expand ? 'true' : 'false';
            updateOutputBar();
        });
        container.querySelectorAll('[data-toggle]').forEach((cb) => {
            cb.addEventListener('change', () => {
                const k = cb.dataset.toggle;
                if (k === 'useless')
                    useless = cb.checked;
                if (k === 'emoji')
                    emoji = cb.checked;
                if (k === 'dedup')
                    dedup = cb.checked;
                if (k === 'sort')
                    sort = cb.checked;
                if (k === 'append_type')
                    appendType = cb.checked;
                if (k === 'fdn')
                    fdn = cb.checked;
                updateOutputBar();
            });
        });
        container.querySelectorAll('[data-f-tri]').forEach((sel) => {
            sel.addEventListener('change', () => {
                const k = sel.dataset.fTri;
                if (k === 'udp')
                    udp = sel.value;
                if (k === 'tfo')
                    tfo = sel.value;
                if (k === 'scv')
                    scv = sel.value;
                updateOutputBar();
            });
        });
        container.querySelector('[data-adv-btn]')?.addEventListener('click', () => {
            showAdvanced = !showAdvanced;
            render();
        });
        container.querySelector('[data-f-ua]')?.addEventListener('input', (e) => {
            ua = e.target.value;
            updateOutputBar();
        });
        container.querySelector('[data-f-inc]')?.addEventListener('input', (e) => {
            include = e.target.value;
            updateOutputBar();
        });
        container.querySelector('[data-f-exc]')?.addEventListener('input', (e) => {
            exclude = e.target.value;
            updateOutputBar();
        });
        container.querySelector('[data-f-ren]')?.addEventListener('input', (e) => {
            rename = e.target.value;
            updateOutputBar();
        });
        container.querySelector('[data-out-qr]')?.addEventListener('click', () => {
            const url = computeFullURL();
            if (!url)
                return;
            openModal({
                title: '订阅转换二维码',
                maxWidth: 'max-w-sm',
                bodyHtml: `<div class="flex flex-col items-center gap-3 py-2"><div data-qr-box></div><p class="mono break-all text-center text-[11px]" style="color: var(--text-muted);">${esc(url)}</p></div>`,
                onMount: (body) => {
                    const box = body.querySelector('[data-qr-box]');
                    renderQrCodeInto(box, url, 188, '使用代理客户端扫描导入');
                },
            });
        });
        container.querySelector('[data-out-preview]')?.addEventListener('click', async (e) => {
            const urlPath = computeFullURL();
            if (!urlPath)
                return;
            const btn = e.currentTarget;
            btn.disabled = true;
            btn.innerHTML = `${icon('play', 'h-3.5 w-3.5')}<span>转换中...</span>`;
            try {
                const joined = urlsText.split('\n').map((s) => s.trim()).filter(Boolean).join('|');
                const path = buildConvertPath(buildParams(joined));
                const res = await fetchRawWithMeta(path);
                previewBody = res.body;
                proxyCount = res.proxyCount;
                userInfo = res.userInfo;
                ctx.toast('转换预览成功');
                render();
            }
            catch (err) {
                ctx.toast(err instanceof Error ? err.message : '转换失败', true);
                render();
            }
        });
        container.querySelector('[data-out-dl]')?.addEventListener('click', () => {
            if (!previewBody)
                return;
            const ext = target === 'singbox' || target === 'json' ? 'json' : target === 'surge' || target === 'quanx' ? 'conf' : 'yaml';
            const filename = `super-sub-${target}.${ext}`;
            downloadText(filename, previewBody);
            ctx.toast(`已下载 ${filename}`);
        });
    };
    render();
}
