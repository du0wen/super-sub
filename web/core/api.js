const KEY_BASE_URL = 'super_sub_base_url';
const KEY_API_TOKEN = 'super_sub_api_token';
export class ApiError extends Error {
    status;
    constructor(message, status) {
        super(message);
        this.status = status;
    }
}
export function getConnectionConfig() {
    return {
        baseURL: (localStorage.getItem(KEY_BASE_URL) || '').replace(/\/+$/, ''),
        apiToken: localStorage.getItem(KEY_API_TOKEN) || '',
    };
}
export function saveConnectionConfig(baseURL, apiToken) {
    localStorage.setItem(KEY_BASE_URL, baseURL.trim().replace(/\/+$/, ''));
    localStorage.setItem(KEY_API_TOKEN, apiToken.trim());
}
function resolveUrl(path) {
    const { baseURL } = getConnectionConfig();
    const normalized = path.startsWith('/') ? path : `/${path}`;
    if (baseURL)
        return `${baseURL}${normalized}`;
    return `./${normalized.replace(/^\/+/, '')}`;
}
function translateHttpError(status, raw) {
    if (status === 401 || status === 403) {
        return 'API Token 未授权或已失效，请点击右上角「后端设置」检查 X-API-Token。';
    }
    if (status === 404) {
        return '请求的资源不存在，或后端当前运行在无状态模式。';
    }
    if (status >= 500) {
        return `后端服务处理异常 (${status})：${raw || '请稍后重试或查看服务日志。'}`;
    }
    return raw || `请求失败 (${status})`;
}
async function request(path, init = {}) {
    const { apiToken } = getConnectionConfig();
    const headers = new Headers(init.headers);
    if (!headers.has('Content-Type') && init.body) {
        headers.set('Content-Type', 'application/json');
    }
    if (apiToken) {
        headers.set('X-API-Token', apiToken);
    }
    let res;
    try {
        res = await fetch(resolveUrl(path), { ...init, headers });
    }
    catch {
        throw new ApiError('无法连接到后端服务，请检查服务是否运行或调整「后端设置」。', 0);
    }
    const text = await res.text();
    if (!res.ok) {
        let rawMsg = '';
        try {
            const parsed = JSON.parse(text);
            if (parsed?.error)
                rawMsg = parsed.error;
        }
        catch {
            rawMsg = text;
        }
        throw new ApiError(translateHttpError(res.status, rawMsg), res.status);
    }
    return (text ? JSON.parse(text) : null);
}
export async function getServerVersion() {
    try {
        const res = await fetch(resolveUrl('/version'));
        if (!res.ok)
            return { online: false, version: '', mode: 'unknown' };
        const text = (await res.text()).trim();
        const match = text.match(/mode=(\w+)/);
        const mode = match?.[1] === 'full'
            ? 'full'
            : match?.[1] === 'stateless'
                ? 'stateless'
                : 'unknown';
        return { online: true, version: text, mode };
    }
    catch {
        return { online: false, version: '', mode: 'unknown' };
    }
}
export async function flushCache() {
    await request('/api/v1/cache/flush', { method: 'POST' });
}
export async function fetchOpenAPIYaml() {
    const res = await fetch(resolveUrl('/openapi.yaml'));
    if (!res.ok) {
        throw new ApiError(translateHttpError(res.status, '无法获取 OpenAPI 契约文件'), res.status);
    }
    return res.text();
}
export function absoluteEndpoint(pathAndQuery) {
    const { baseURL } = getConnectionConfig();
    if (baseURL)
        return `${baseURL}${pathAndQuery}`;
    return new URL(pathAndQuery.replace(/^\/+/, ''), new URL('.', window.location.href)).toString();
}
export function buildConvertPath(p) {
    const qs = new URLSearchParams();
    qs.set('target', p.target);
    qs.set('url', p.url);
    if (p.mode === 'config') {
        if (p.config)
            qs.set('config', p.config);
        if (p.expand === false)
            qs.set('expand', 'false');
    }
    if (p.ua)
        qs.set('ua', p.ua);
    if (p.include)
        qs.set('include', p.include);
    if (p.exclude)
        qs.set('exclude', p.exclude);
    if (p.rename)
        qs.set('rename', p.rename);
    if (p.emoji)
        qs.set('emoji', 'true');
    if (p.useless)
        qs.set('useless', 'true');
    if (p.sort)
        qs.set('sort', 'true');
    if (p.sort_desc)
        qs.set('sort_desc', 'true');
    if (p.dedup)
        qs.set('dedup', 'true');
    if (p.append_type)
        qs.set('append_type', 'true');
    if (p.udp && p.udp !== 'unset')
        qs.set('udp', p.udp);
    if (p.tfo && p.tfo !== 'unset')
        qs.set('tfo', p.tfo);
    if (p.scv && p.scv !== 'unset')
        qs.set('scv', p.scv);
    if (p.fdn)
        qs.set('fdn', 'true');
    return `/convert/${p.mode}?${qs.toString()}`;
}
export function buildRulesPath(p) {
    const qs = new URLSearchParams();
    qs.set('url', p.url);
    qs.set('target', p.target);
    if (p.format && p.format !== 'auto')
        qs.set('format', p.format);
    if (p.group)
        qs.set('group', p.group);
    if (p.noResolve)
        qs.set('no_resolve', 'true');
    return `/convert/rules?${qs.toString()}`;
}
export async function fetchRawWithMeta(pathAndQuery) {
    let res;
    try {
        res = await fetch(resolveUrl(pathAndQuery));
    }
    catch {
        throw new Error('无法连接到后端服务，请检查网络或「后端设置」。');
    }
    const body = await res.text();
    if (!res.ok) {
        let rawMsg = body;
        try {
            const parsed = JSON.parse(body);
            if (parsed?.error)
                rawMsg = parsed.error;
        }
        catch {
            // ignore
        }
        throw new Error(translateHttpError(res.status, rawMsg));
    }
    return {
        body,
        proxyCount: res.headers.get('X-Proxy-Count'),
        userInfo: res.headers.get('Subscription-Userinfo'),
    };
}
export async function renderTemplate(template, vars) {
    const res = await fetch(resolveUrl('/convert/template'), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ template, vars }),
    });
    const text = await res.text();
    if (!res.ok) {
        try {
            const parsed = JSON.parse(text);
            throw new Error(parsed?.error || text);
        }
        catch (e) {
            if (e instanceof Error)
                throw e;
            throw new Error(text);
        }
    }
    return text;
}
// --- Stateful Management API (/api/v1/*) ---
export const api = {
    listSubscriptions: () => request('/api/v1/subscriptions'),
    createSubscription: (sub) => request('/api/v1/subscriptions', {
        method: 'POST',
        body: JSON.stringify(sub),
    }),
    updateSubscription: (id, sub) => request(`/api/v1/subscriptions/${id}`, {
        method: 'PUT',
        body: JSON.stringify(sub),
    }),
    deleteSubscription: (id) => request('/api/v1/subscriptions/' + id, { method: 'DELETE' }),
    previewSubscription: (id, noCache = false) => request(`/api/v1/subscriptions/${id}/preview${noCache ? '?nocache=true' : ''}`, {
        method: 'POST',
    }),
    listCollections: () => request('/api/v1/collections'),
    createCollection: (col) => request('/api/v1/collections', {
        method: 'POST',
        body: JSON.stringify(col),
    }),
    updateCollection: (id, col) => request(`/api/v1/collections/${id}`, {
        method: 'PUT',
        body: JSON.stringify(col),
    }),
    deleteCollection: (id) => request('/api/v1/collections/' + id, { method: 'DELETE' }),
    previewCollection: (id) => request(`/api/v1/collections/${id}/preview`, {
        method: 'POST',
    }),
    listOperators: () => request('/api/v1/operators'),
    createOperator: (op) => request('/api/v1/operators', {
        method: 'POST',
        body: JSON.stringify(op),
    }),
    updateOperator: (id, op) => request(`/api/v1/operators/${id}`, {
        method: 'PUT',
        body: JSON.stringify(op),
    }),
    deleteOperator: (id) => request('/api/v1/operators/' + id, { method: 'DELETE' }),
    listRulesets: () => request('/api/v1/rulesets'),
    createRuleset: (rs) => request('/api/v1/rulesets', {
        method: 'POST',
        body: JSON.stringify(rs),
    }),
    updateRuleset: (id, rs) => request(`/api/v1/rulesets/${id}`, {
        method: 'PUT',
        body: JSON.stringify(rs),
    }),
    deleteRuleset: (id) => request('/api/v1/rulesets/' + id, { method: 'DELETE' }),
    previewRuleset: (id, noCache = false) => request(`/api/v1/rulesets/${id}/preview${noCache ? '?nocache=true' : ''}`, { method: 'POST' }),
    listProfiles: () => request('/api/v1/profiles'),
    createProfile: (prof) => request('/api/v1/profiles', {
        method: 'POST',
        body: JSON.stringify(prof),
    }),
    updateProfile: (id, prof) => request(`/api/v1/profiles/${id}`, {
        method: 'PUT',
        body: JSON.stringify(prof),
    }),
    importProfile: (payload) => request('/api/v1/profiles/import', {
        method: 'POST',
        body: JSON.stringify(payload),
    }),
    importACL4SSR: (payload) => request('/api/v1/profiles/import-acl4ssr', {
        method: 'POST',
        body: JSON.stringify(payload),
    }),
    previewProfile: (payload) => request('/api/v1/profiles/preview', {
        method: 'POST',
        body: JSON.stringify(payload),
    }),
    deleteProfile: (id) => request('/api/v1/profiles/' + id, { method: 'DELETE' }),
    listShares: () => request('/api/v1/shares'),
    createShare: (share) => request('/api/v1/shares', {
        method: 'POST',
        body: JSON.stringify(share),
    }),
    deleteShare: (id) => request('/api/v1/shares/' + id, { method: 'DELETE' }),
};
