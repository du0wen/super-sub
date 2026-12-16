import { createAppShell } from './core/shell.js';
import { ALL_NAV_ITEMS } from './core/routes.js';
import { mountCollectionsPage } from './pages/collections.js';
import { mountConverterPage } from './pages/converter.js';
import { mountDocsPage } from './pages/docs.js';
import { mountLabPage } from './pages/lab.js';
import { mountOverviewPage } from './pages/overview.js';
import { mountProfilesPage } from './pages/profiles.js';
import { mountRulesetsPage } from './pages/rulesets.js';
import { mountScriptsPage } from './pages/scripts.js';
import { mountSharesPage } from './pages/shares.js';
import { mountSubscriptionsPage } from './pages/subscriptions.js';
import { flushCache, getServerVersion } from './core/api.js';
import { showToast } from './core/overlays.js';
import { initCustomSelects } from './core/select.js';

const KEY_THEME = 'super_sub_theme';
const VALID_TABS = new Set(ALL_NAV_ITEMS.map((i) => i.id));

function parseTabFromHash() {
    const raw = window.location.hash.replace(/^#\/?/, '').trim();
    return VALID_TABS.has(raw) ? raw : 'overview';
}

const root = document.getElementById('root');
if (!root) {
    throw new Error('Missing #root element');
}

let activeTab = parseTabFromHash();
let theme = localStorage.getItem(KEY_THEME) === 'light' ? 'light' : 'dark';
let status = { online: false, version: '', mode: 'unknown' };
let mountSeq = 0;

let pendingCreateSub = false;
let pendingImportAcl = false;
let pendingShareDraft = null;

const applyTheme = (next) => {
    theme = next;
    document.documentElement.setAttribute('data-theme', next);
    localStorage.setItem(KEY_THEME, next);
};
applyTheme(theme);
initCustomSelects();

const shell = createAppShell(root, {
    initialTab: activeTab,
    initialTheme: theme,
    onTabChange: (tab) => navigate(tab),
    onToggleTheme: () => {
        applyTheme(theme === 'dark' ? 'light' : 'dark');
        shell.setTheme(theme);
    },
    onRefreshStatus: () => {
        refreshStatus();
    },
    onFlushCache: async () => {
        shell.setFlushing(true);
        try {
            await flushCache();
            showToast('后端缓存已清空');
        }
        catch (err) {
            showToast(err instanceof Error ? err.message : '清缓存失败', true);
        }
        finally {
            shell.setFlushing(false);
        }
    },
});

const baseCtx = {
    getStatus: () => status,
    navigate: (tab, intent) => navigate(tab, intent),
    toast: showToast,
    refreshStatus: () => refreshStatus(),
};

function renderActivePage() {
    const mySeq = ++mountSeq;
    const pageCtx = {
        ...baseCtx,
        isAlive: () => mountSeq === mySeq,
    };
    const mountEl = shell.getMountEl();
    mountEl.innerHTML = '';

    if (activeTab === 'overview') {
        mountOverviewPage(mountEl, pageCtx);
    }
    else if (activeTab === 'converter') {
        mountConverterPage(mountEl, pageCtx);
    }
    else if (activeTab === 'subscriptions') {
        const auto = pendingCreateSub;
        pendingCreateSub = false;
        mountSubscriptionsPage(mountEl, pageCtx, auto);
    }
    else if (activeTab === 'collections') {
        mountCollectionsPage(mountEl, pageCtx);
    }
    else if (activeTab === 'scripts') {
        mountScriptsPage(mountEl, pageCtx);
    }
    else if (activeTab === 'rulesets') {
        mountRulesetsPage(mountEl, pageCtx);
    }
    else if (activeTab === 'profiles') {
        const auto = pendingImportAcl;
        pendingImportAcl = false;
        mountProfilesPage(mountEl, pageCtx, auto);
    }
    else if (activeTab === 'shares') {
        const draft = pendingShareDraft;
        pendingShareDraft = null;
        mountSharesPage(mountEl, pageCtx, draft);
    }
    else if (activeTab === 'lab') {
        mountLabPage(mountEl, pageCtx);
    }
    else if (activeTab === 'docs') {
        mountDocsPage(mountEl, pageCtx);
    }
}

function navigate(nextTab, intent) {
    activeTab = nextTab;
    const targetHash = `#/${nextTab}`;
    if (window.location.hash !== targetHash) {
        window.location.hash = targetHash;
    }
    if (intent?.type === 'create-subscription') {
        pendingCreateSub = true;
    }
    else if (intent?.type === 'import-acl4ssr' || intent?.type === 'import-profile') {
        pendingImportAcl = true;
    }
    else if (intent?.type === 'create-share') {
        pendingShareDraft = {
            resourceType: intent.resourceType,
            resourceId: intent.resourceId,
        };
    }
    shell.setActiveTab(nextTab);
    renderActivePage();
}

window.addEventListener('hashchange', () => {
    const next = parseTabFromHash();
    if (next !== activeTab) {
        activeTab = next;
        shell.setActiveTab(next);
        renderActivePage();
    }
});

async function refreshStatus() {
    const prevOnline = status.online;
    const prevMode = status.mode;
    status = await getServerVersion();
    shell.updateStatus(status);
    if (prevOnline !== status.online || prevMode !== status.mode) {
        renderActivePage();
    }
}

renderActivePage();
refreshStatus();
