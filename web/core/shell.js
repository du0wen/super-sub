import { getConnectionConfig, saveConnectionConfig } from './api.js';
import { esc } from './dom.js';
import { icon } from './icons.js';
import { openModal } from './overlays.js';
import { ALL_NAV_ITEMS, NAV_GROUPS } from './routes.js';
export function createAppShell(root, opts) {
    let currentTab = opts.initialTab;
    let currentStatus = { online: false, version: '', mode: 'unknown' };
    let currentTheme = opts.initialTheme;
    let isFlushing = false;
    let mobileNavOpen = false;
    root.innerHTML = `
    <div class="flex min-h-screen" style="background-color: var(--bg-canvas); color: var(--text-primary);">
      <aside class="hidden w-60 shrink-0 flex-col border-r lg:flex" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
        <div class="flex h-14 items-center gap-2.5 border-b px-5" style="border-color: var(--border-subtle);">
          <div class="flex h-8 w-8 items-center justify-center rounded-lg" style="background-color: var(--accent-tint); color: var(--accent-primary);">
            ${icon('fileCode', 'h-4 w-4')}
          </div>
          <div class="min-w-0">
            <div class="truncate text-sm font-semibold tracking-tight">super-sub</div>
            <div class="truncate text-[11px]" style="color: var(--text-muted);">代理订阅管理</div>
          </div>
        </div>
        <nav data-sidebar-nav class="flex-1 space-y-5 overflow-y-auto p-3"></nav>
        <div data-version-footer class="border-t px-4 py-3 text-[11px] tabular-nums" style="border-color: var(--border-subtle); color: var(--text-muted);">
          OpenAPI 3.1 · Go
        </div>
      </aside>

      <div data-mobile-nav class="fixed inset-0 z-50 hidden lg:hidden" style="background-color: rgba(8, 9, 10, 0.65);">
        <aside class="flex h-full w-64 flex-col border-r" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
          <div class="flex h-14 items-center justify-between border-b px-4" style="border-color: var(--border-subtle);">
            <span class="text-sm font-semibold">super-sub</span>
            <button type="button" data-close-mobile aria-label="关闭导航" class="icon-btn focus-ring">
              ${icon('x', 'h-4 w-4')}
            </button>
          </div>
          <nav data-mobile-sidebar-nav class="flex-1 space-y-5 overflow-y-auto p-3"></nav>
        </aside>
      </div>

      <div class="flex min-w-0 flex-1 flex-col">
        <header class="flex h-14 shrink-0 items-center justify-between gap-3 border-b px-4 sm:px-6" style="background-color: var(--bg-surface); border-color: var(--border-subtle);">
          <div class="flex min-w-0 items-center gap-2.5">
            <button type="button" data-open-mobile aria-label="打开菜单" class="btn-secondary flex h-9 w-9 items-center justify-center lg:hidden">
              ${icon('menu', 'h-4 w-4')}
            </button>
            <h1 data-header-title class="truncate text-[16px] font-semibold sm:text-[18px]"></h1>
            <span data-status-pill class="inline-flex shrink-0 items-center gap-1.5 rounded-md border px-2 py-0.5 text-[11px] font-medium"></span>
          </div>

          <div class="flex shrink-0 items-center gap-2">
            <button type="button" data-flush-btn title="清空后端缓存" class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-2.5 text-xs font-medium">
              <span data-flush-icon>${icon('refresh', 'h-3.5 w-3.5')}</span>
              <span class="hidden sm:inline">清缓存</span>
            </button>
            <button type="button" data-settings-btn class="btn-secondary focus-ring inline-flex h-8 items-center gap-1.5 px-2.5 text-xs font-medium">
              ${icon('settings', 'h-3.5 w-3.5')}
              <span class="hidden sm:inline">后端设置</span>
            </button>
            <button type="button" data-theme-btn aria-label="切换主题" class="btn-secondary focus-ring flex h-8 w-8 items-center justify-center"></button>
          </div>
        </header>

        <div data-offline-banner class="hidden flex-wrap items-center justify-between gap-2 border-b px-4 py-2.5 text-xs sm:px-6"
          style="background-color: var(--status-danger-soft); border-color: rgba(244, 63, 94, 0.25); color: var(--status-danger);">
          <span class="flex items-center gap-2">
            ${icon('alert', 'h-4 w-4')}
            <span>无法连接到后端服务，请确认服务已启动或检查后端地址配置。</span>
          </span>
          <div class="flex items-center gap-2">
            <button type="button" data-retry-conn class="btn-secondary h-8 px-3 text-xs">重试连接</button>
            <button type="button" data-banner-settings class="btn-primary h-8 px-3 text-xs">打开后端设置</button>
          </div>
        </div>

        <main class="min-w-0 flex-1 p-4 sm:p-6">
          <div id="page-mount" class="mx-auto max-w-[1360px]"></div>
        </main>
      </div>
    </div>
  `;
    const sidebarNav = root.querySelector('[data-sidebar-nav]');
    const mobileSidebarNav = root.querySelector('[data-mobile-sidebar-nav]');
    const mobileOverlay = root.querySelector('[data-mobile-nav]');
    const headerTitle = root.querySelector('[data-header-title]');
    const statusPill = root.querySelector('[data-status-pill]');
    const versionFooter = root.querySelector('[data-version-footer]');
    const flushBtn = root.querySelector('[data-flush-btn]');
    const flushIcon = root.querySelector('[data-flush-icon]');
    const themeBtn = root.querySelector('[data-theme-btn]');
    const offlineBanner = root.querySelector('[data-offline-banner]');
    const pageMount = root.querySelector('#page-mount');
    const renderNavInto = (target) => {
        target.innerHTML = NAV_GROUPS.map((g) => `
      <div class="space-y-1">
        <div class="px-3 pb-1 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--text-muted);">${esc(g.title)}</div>
        ${g.items
            .map((item) => {
            const active = currentTab === item.id;
            const restricted = currentStatus.online && currentStatus.mode === 'stateless' && item.requiresFull;
            const style = active
                ? 'background-color: var(--accent-tint); color: var(--accent-primary);'
                : 'color: var(--text-secondary);';
            return `
              <button type="button" data-nav-tab="${item.id}" data-active="${active ? 'true' : 'false'}" class="focus-ring flex w-full items-center justify-between rounded-lg px-3 py-2 text-[13.5px] font-medium transition" style="${style}">
                <span class="flex items-center gap-2.5 truncate">
                  ${icon(item.icon, 'h-4 w-4')}
                  <span class="truncate">${esc(item.label)}</span>
                </span>
                ${restricted ? `<span class="rounded-md px-1.5 py-0.5 text-[10px] font-medium" style="background-color: var(--bg-elevated); color: var(--text-muted);">完整模式</span>` : ''}
              </button>
            `;
        })
            .join('')}
      </div>
    `).join('');
        target.querySelectorAll('[data-nav-tab]').forEach((btn) => {
            btn.addEventListener('click', () => {
                const next = btn.dataset.navTab;
                if (mobileNavOpen) {
                    mobileNavOpen = false;
                    mobileOverlay.classList.add('hidden');
                    mobileOverlay.classList.remove('flex');
                }
                opts.onTabChange(next);
            });
        });
    };
    const renderChrome = () => {
        renderNavInto(sidebarNav);
        renderNavInto(mobileSidebarNav);
        const activeItem = ALL_NAV_ITEMS.find((i) => i.id === currentTab);
        headerTitle.textContent = activeItem?.label || '';
        const modeLabel = currentStatus.mode === 'full' ? '完整模式' : currentStatus.mode === 'stateless' ? '无状态模式' : '未知模式';
        if (currentStatus.online) {
            statusPill.style.borderColor = 'rgba(16, 185, 129, 0.3)';
            statusPill.style.backgroundColor = 'var(--status-success-soft)';
            statusPill.style.color = 'var(--status-success)';
            statusPill.innerHTML = `<span class="h-1.5 w-1.5 rounded-full" style="background-color: var(--status-success);"></span> ${modeLabel}`;
            offlineBanner.classList.add('hidden');
            offlineBanner.classList.remove('flex');
        }
        else {
            statusPill.style.borderColor = 'rgba(244, 63, 94, 0.35)';
            statusPill.style.backgroundColor = 'var(--status-danger-soft)';
            statusPill.style.color = 'var(--status-danger)';
            statusPill.innerHTML = `<span class="h-1.5 w-1.5 rounded-full" style="background-color: var(--status-danger);"></span> 服务离线`;
            offlineBanner.classList.remove('hidden');
            offlineBanner.classList.add('flex');
        }
        versionFooter.textContent = currentStatus.version || 'OpenAPI 3.1 · Go';
        flushBtn.disabled = !currentStatus.online || isFlushing;
        flushIcon.className = isFlushing ? 'animate-spin' : '';
        themeBtn.title = currentTheme === 'dark' ? '切换浅色模式' : '切换深色模式';
        themeBtn.innerHTML = icon(currentTheme === 'dark' ? 'sun' : 'moon', 'h-3.5 w-3.5');
    };
    const openSettingsModal = () => {
        const cur = getConnectionConfig();
        openModal({
            title: '后端连接与鉴权设置',
            maxWidth: 'max-w-md',
            bodyHtml: `
        <div class="space-y-4">
          <div>
            <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">后端服务地址（留空则使用当前同源地址）</label>
            <input type="text" data-cfg-url placeholder="http://127.0.0.1:25500" value="${esc(cur.baseURL)}" class="input-base mono h-9 w-full px-3 text-xs" />
          </div>
          <div>
            <label class="mb-1.5 block text-xs font-medium" style="color: var(--text-secondary);">API Token（X-API-Token，如后端未启用可留空）</label>
            <input type="password" data-cfg-token placeholder="可选" value="${esc(cur.apiToken)}" class="input-base mono h-9 w-full px-3 text-xs" />
          </div>
          <div class="flex justify-end gap-2 pt-2">
            <button type="button" data-cfg-cancel class="btn-secondary h-9 px-4 text-xs font-medium">取消</button>
            <button type="button" data-cfg-save class="btn-primary h-9 px-4 text-xs font-medium">保存并重连</button>
          </div>
        </div>
      `,
            onMount: (body, close) => {
                body.querySelector('[data-cfg-cancel]')?.addEventListener('click', close);
                body.querySelector('[data-cfg-save]')?.addEventListener('click', () => {
                    const urlInput = body.querySelector('[data-cfg-url]');
                    const tokenInput = body.querySelector('[data-cfg-token]');
                    saveConnectionConfig(urlInput.value, tokenInput.value);
                    close();
                    opts.onRefreshStatus();
                });
            },
        });
    };
    root.querySelector('[data-open-mobile]')?.addEventListener('click', () => {
        mobileNavOpen = true;
        mobileOverlay.classList.remove('hidden');
        mobileOverlay.classList.add('flex');
    });
    root.querySelector('[data-close-mobile]')?.addEventListener('click', () => {
        mobileNavOpen = false;
        mobileOverlay.classList.add('hidden');
        mobileOverlay.classList.remove('flex');
    });
    mobileOverlay.addEventListener('click', (e) => {
        if (e.target === mobileOverlay) {
            mobileNavOpen = false;
            mobileOverlay.classList.add('hidden');
            mobileOverlay.classList.remove('flex');
        }
    });
    flushBtn.addEventListener('click', opts.onFlushCache);
    themeBtn.addEventListener('click', opts.onToggleTheme);
    root.querySelector('[data-settings-btn]')?.addEventListener('click', openSettingsModal);
    root.querySelector('[data-banner-settings]')?.addEventListener('click', openSettingsModal);
    root.querySelector('[data-retry-conn]')?.addEventListener('click', opts.onRefreshStatus);
    renderChrome();
    return {
        setActiveTab: (tab) => {
            currentTab = tab;
            renderChrome();
        },
        updateStatus: (st) => {
            currentStatus = st;
            renderChrome();
        },
        setTheme: (th) => {
            currentTheme = th;
            renderChrome();
        },
        setFlushing: (f) => {
            isFlushing = f;
            renderChrome();
        },
        getMountEl: () => pageMount,
    };
}
