import { esc } from './dom.js';
import { icon } from './icons.js';
const BUILTIN_STEP_TYPES = [
    { value: 'useless', label: '过滤无效节点', hint: '剔除剩余流量、过期提醒、官网地址等无效节点' },
    { value: 'emoji', label: '国旗 Emoji', hint: '自动为节点名称添加或移除地区国旗' },
    { value: 'regex_include', label: '正则保留', hint: '仅保留名称匹配以下正则的节点' },
    { value: 'regex_exclude', label: '正则排除', hint: '排除名称匹配以下正则的节点' },
    { value: 'rename', label: '正则重命名', hint: '格式: 原正则@替换词，每行一条' },
    { value: 'sort', label: '名称排序', hint: '按节点名称升序或降序排列' },
    { value: 'dedup', label: '重名去重', hint: '自动为重名节点追加递增编号' },
    { value: 'append_type', label: '追加协议标签', hint: '在节点名前追加 [SS]/[VLESS] 等协议标签' },
    { value: 'quick_setting', label: '协议参数覆写', hint: '批量设置 UDP、TFO、跳过证书校验' },
];
const SCRIPT_STEP_META = [
    { value: 'js_operator', label: '节点改写脚本', hint: 'function operator(proxies, args)' },
    { value: 'js_filter', label: '节点过滤脚本', hint: 'function operator(proxies, args)' },
    { value: 'custom', label: '自定义脚本', hint: '通用 JS 处理脚本' },
];
const ALL_STEP_META = [...BUILTIN_STEP_TYPES, ...SCRIPT_STEP_META];
export function mountProcessingStepsEditor(container, initial, savedScripts, onChange) {
    let steps = initial.map((s) => ({
        ...s,
        config: s.config ? { ...s.config } : {},
    }));
    const emit = () => onChange(steps);
    const addStep = (type) => {
        const next = { type, enabled: true, config: {} };
        if (type === 'emoji')
            next.config = { add: true };
        if (type === 'sort')
            next.config = { order: 'asc' };
        if (type === 'quick_setting')
            next.config = { udp: 'unset', tfo: 'unset', scv: 'unset' };
        steps = [...steps, next];
        emit();
        render();
    };
    const render = () => {
        const moreOpts = BUILTIN_STEP_TYPES.map((t) => `<option value="${t.value}">${esc(t.label)}</option>`).join('');
        const scriptOpts = savedScripts
            .map((s) => `<option value="${esc(s.id)}">${esc(s.name)}</option>`)
            .join('');
        const listHtml = steps.length === 0
            ? `<div class="rounded-[10px] border border-dashed px-4 py-5 text-center text-xs" style="border-color: var(--border-strong); color: var(--text-muted);">暂无处理步骤，可从下方「+ 添加处理步骤」或「+ 引入脚本」添加。</div>`
            : `<div class="space-y-2.5">${steps
                .map((step, idx) => {
                const meta = ALL_STEP_META.find((t) => t.value === step.type);
                const cfg = (step.config || {});
                const patterns = Array.isArray(cfg.patterns)
                    ? cfg.patterns.join('\n')
                    : typeof cfg.pattern === 'string'
                        ? cfg.pattern
                        : '';
                const rulesText = Array.isArray(cfg.rules)
                    ? cfg.rules.join('\n')
                    : '';
                const isScript = step.type === 'js_operator' ||
                    step.type === 'js_filter' ||
                    step.type === 'custom';
                let bodyHtml = '';
                if (step.type === 'regex_include' || step.type === 'regex_exclude') {
                    bodyHtml = `<textarea rows="2" data-step-patterns="${idx}" placeholder="每行一条正则表达式，例如: 香港|HK" class="input-base mono mt-2.5 w-full px-2.5 py-2 text-xs">${esc(patterns)}</textarea>`;
                }
                else if (step.type === 'rename') {
                    bodyHtml = `<textarea rows="2" data-step-rules="${idx}" placeholder="每行一条，格式: 原正则@替换词，例如: ^香港@🇭🇰 HK" class="input-base mono mt-2.5 w-full px-2.5 py-2 text-xs">${esc(rulesText)}</textarea>`;
                }
                else if (step.type === 'emoji') {
                    const addChecked = cfg.add !== false;
                    bodyHtml = `
                  <div class="mt-2.5 flex items-center gap-4 text-xs" style="color: var(--text-secondary);">
                    <label class="flex cursor-pointer items-center gap-1.5"><input type="radio" name="emoji-${idx}" data-emoji-add="${idx}" value="true" ${addChecked ? 'checked' : ''} class="accent-indigo-600" /> 添加国旗 Emoji</label>
                    <label class="flex cursor-pointer items-center gap-1.5"><input type="radio" name="emoji-${idx}" data-emoji-add="${idx}" value="false" ${!addChecked ? 'checked' : ''} class="accent-indigo-600" /> 移除国旗 Emoji</label>
                  </div>`;
                }
                else if (step.type === 'sort') {
                    const isDesc = cfg.order === 'desc';
                    bodyHtml = `
                  <div class="mt-2.5 flex items-center gap-4 text-xs" style="color: var(--text-secondary);">
                    <label class="flex cursor-pointer items-center gap-1.5"><input type="radio" name="sort-${idx}" data-sort-order="${idx}" value="asc" ${!isDesc ? 'checked' : ''} class="accent-indigo-600" /> 升序 (A → Z)</label>
                    <label class="flex cursor-pointer items-center gap-1.5"><input type="radio" name="sort-${idx}" data-sort-order="${idx}" value="desc" ${isDesc ? 'checked' : ''} class="accent-indigo-600" /> 降序 (Z → A)</label>
                  </div>`;
                }
                else if (step.type === 'quick_setting') {
                    const keys = [
                        { k: 'udp', l: 'UDP 转发' },
                        { k: 'tfo', l: 'TCP Fast Open' },
                        { k: 'scv', l: '跳过证书校验' },
                    ];
                    bodyHtml = `<div class="mt-2.5 grid grid-cols-3 gap-2">${keys
                        .map((o) => {
                        const cur = cfg[o.k] || 'unset';
                        return `<div>
                      <label class="mb-1 block text-[11px]" style="color: var(--text-secondary);">${o.l}</label>
                      <select data-qs="${idx}:${o.k}" class="input-base h-8 w-full px-2 text-xs">
                        <option value="unset" ${cur === 'unset' ? 'selected' : ''}>保持原样</option>
                        <option value="true" ${cur === 'true' ? 'selected' : ''}>强制开启</option>
                        <option value="false" ${cur === 'false' ? 'selected' : ''}>强制关闭</option>
                      </select>
                    </div>`;
                    })
                        .join('')}</div>`;
                }
                else if (isScript) {
                    bodyHtml = `<textarea rows="5" data-step-script="${idx}" class="input-base mono mt-2.5 w-full px-2.5 py-2 text-xs">${esc(step.script || '')}</textarea>`;
                }
                const titleText = isScript && cfg.script_name
                    ? `脚本：${cfg.script_name}`
                    : meta?.label || step.type;
                return `
                <div class="rounded-[10px] border px-3.5 py-3 transition" style="background-color: var(--bg-elevated); border-color: var(--border-subtle); opacity: ${step.enabled ? 1 : 0.6};">
                  <div class="flex items-center justify-between gap-2">
                    <div class="flex min-w-0 items-center gap-2">
                      <span class="truncate text-xs font-semibold tabular-nums" title="${esc(meta?.hint || '')}">${idx + 1}. ${esc(titleText)}</span>
                      ${isScript ? `<span class="shrink-0" style="color: var(--accent-cyan);">${icon('code', 'h-3.5 w-3.5')}</span>` : ''}
                    </div>
                    <div class="flex shrink-0 items-center gap-1.5">
                      <button type="button" data-step-up="${idx}" ${idx === 0 ? 'disabled' : ''} title="上移" aria-label="上移" class="icon-btn-sm focus-ring">${icon('arrowUp', 'h-3.5 w-3.5')}</button>
                      <button type="button" data-step-down="${idx}" ${idx === steps.length - 1 ? 'disabled' : ''} title="下移" aria-label="下移" class="icon-btn-sm focus-ring">${icon('arrowDown', 'h-3.5 w-3.5')}</button>
                      <button type="button" role="switch" aria-checked="${step.enabled ? 'true' : 'false'}" data-step-enable="${idx}" data-checked="${step.enabled ? 'true' : 'false'}" class="toggle-switch focus-ring" title="${step.enabled ? '已启用' : '已停用'}"></button>
                      <button type="button" data-step-del="${idx}" title="删除" aria-label="删除" class="icon-btn-sm icon-btn-danger focus-ring">${icon('trash', 'h-3.5 w-3.5')}</button>
                    </div>
                  </div>
                  ${bodyHtml}
                </div>`;
            })
                .join('')}</div>`;
        container.innerHTML = `
      <div class="space-y-3">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium" style="color: var(--text-secondary);">节点处理</span>
          <span class="text-xs tabular-nums" style="color: var(--text-secondary);">${steps.length} 个步骤</span>
        </div>
        ${listHtml}
        <div class="mt-3 flex flex-wrap items-center gap-2">
          <select data-more-step class="btn-secondary focus-ring h-8 px-3 text-xs font-medium">
            <option value="">+ 添加处理步骤</option>
            ${moreOpts}
          </select>
          ${savedScripts.length > 0
            ? `<select data-import-script class="btn-secondary focus-ring h-8 px-3 text-xs font-medium">
                  <option value="">+ 引入脚本</option>
                  ${scriptOpts}
                </select>`
            : `<button type="button" disabled title="请先在「脚本管理」中新建脚本" class="btn-secondary h-8 px-3 text-xs font-medium">+ 引入脚本（请先在脚本管理新建）</button>`}
        </div>
      </div>
    `;
        container.querySelector('[data-more-step]')?.addEventListener('change', (e) => {
            const sel = e.target;
            if (sel.value)
                addStep(sel.value);
        });
        container.querySelector('[data-import-script]')?.addEventListener('change', (e) => {
            const sel = e.target;
            const found = savedScripts.find((s) => s.id === sel.value);
            if (!found)
                return;
            steps = [
                ...steps,
                {
                    type: found.spec?.type || (found.kind === 'builtin' ? 'useless' : found.kind),
                    config: {
                        ...(found.spec?.config ? { ...found.spec.config } : {}),
                        script_name: found.name,
                    },
                    script: found.spec?.script,
                    enabled: true,
                },
            ];
            emit();
            render();
        });
        container.querySelectorAll('[data-step-enable]').forEach((btn) => {
            btn.addEventListener('click', () => {
                const idx = Number(btn.dataset.stepEnable);
                steps[idx].enabled = !steps[idx].enabled;
                emit();
                render();
            });
        });
        container.querySelectorAll('[data-step-up]').forEach((b) => {
            b.addEventListener('click', () => {
                const idx = Number(b.dataset.stepUp);
                if (idx <= 0)
                    return;
                const [item] = steps.splice(idx, 1);
                steps.splice(idx - 1, 0, item);
                emit();
                render();
            });
        });
        container.querySelectorAll('[data-step-down]').forEach((b) => {
            b.addEventListener('click', () => {
                const idx = Number(b.dataset.stepDown);
                if (idx >= steps.length - 1)
                    return;
                const [item] = steps.splice(idx, 1);
                steps.splice(idx + 1, 0, item);
                emit();
                render();
            });
        });
        container.querySelectorAll('[data-step-del]').forEach((b) => {
            b.addEventListener('click', () => {
                const idx = Number(b.dataset.stepDel);
                steps.splice(idx, 1);
                emit();
                render();
            });
        });
        container.querySelectorAll('[data-step-patterns]').forEach((ta) => {
            ta.addEventListener('input', () => {
                const idx = Number(ta.dataset.stepPatterns);
                steps[idx].config = {
                    ...(steps[idx].config || {}),
                    patterns: ta.value.split('\n').map((s) => s.trim()).filter(Boolean),
                };
                emit();
            });
        });
        container.querySelectorAll('[data-step-rules]').forEach((ta) => {
            ta.addEventListener('input', () => {
                const idx = Number(ta.dataset.stepRules);
                steps[idx].config = {
                    ...(steps[idx].config || {}),
                    rules: ta.value.split('\n').map((s) => s.trim()).filter(Boolean),
                };
                emit();
            });
        });
        container.querySelectorAll('[data-emoji-add]').forEach((r) => {
            r.addEventListener('change', () => {
                const idx = Number(r.dataset.emojiAdd);
                steps[idx].config = { add: r.value === 'true' };
                emit();
            });
        });
        container.querySelectorAll('[data-sort-order]').forEach((r) => {
            r.addEventListener('change', () => {
                const idx = Number(r.dataset.sortOrder);
                steps[idx].config = { order: r.value };
                emit();
            });
        });
        container.querySelectorAll('[data-qs]').forEach((sel) => {
            sel.addEventListener('change', () => {
                const [idxStr, key] = (sel.dataset.qs || '').split(':');
                const idx = Number(idxStr);
                steps[idx].config = { ...(steps[idx].config || {}), [key]: sel.value };
                emit();
            });
        });
        container.querySelectorAll('[data-step-script]').forEach((ta) => {
            ta.addEventListener('input', () => {
                const idx = Number(ta.dataset.stepScript);
                steps[idx].script = ta.value;
                emit();
            });
        });
    };
    render();
}
