import * as yaml from '../vendor/js-yaml.mjs';

function addUniqueDNS(list, raw) {
    let val = String(raw || '').trim();
    if (!val)
        return;
    const hashIdx = val.indexOf('#');
    if (hashIdx !== -1) {
        val = val.slice(0, hashIdx).trim();
    }
    const lower = val.toLowerCase();
    if (!val || lower === 'system' || lower === 'fakeip' || lower.startsWith('rcode://') || lower.startsWith('dhcp://'))
        return;
    if (!list.includes(val))
        list.push(val);
}

function isEncryptedDNS(addr) {
    const lower = String(addr || '').toLowerCase();
    return lower.startsWith('https://') || lower.startsWith('tls://') || lower.startsWith('quic://') || lower.startsWith('h3://');
}

function isCNorDirectDNS(addr) {
    const lower = String(addr || '').toLowerCase();
    return (
        lower.includes('alidns') ||
        lower.includes('doh.pub') ||
        lower.includes('dnspod') ||
        lower.startsWith('223.') ||
        lower.startsWith('119.29.') ||
        lower.startsWith('114.114.') ||
        lower.startsWith('180.76.')
    );
}

function splitINISections(text) {
    const lines = String(text || '').replace(/\r\n/g, '\n').split('\n');
    const sections = [];
    let current = { header: '', name: '', lines: [] };
    for (const line of lines) {
        const trimmed = line.trim();
        const m = trimmed.match(/^\[([^\]]+)\]$/);
        if (m) {
            sections.push(current);
            current = { header: trimmed, name: m[1].trim().toLowerCase(), lines: [] };
        }
        else {
            current.lines.push(line);
        }
    }
    sections.push(current);
    return sections;
}

function joinINISections(sections) {
    return sections
        .filter((s, idx) => idx > 0 || s.lines.some((l) => l.trim() !== ''))
        .map((s) => {
            const body = s.lines.join('\n').replace(/\n+$/, '');
            if (!s.header)
                return body;
            return body ? `${s.header}\n${body}` : s.header;
        })
        .filter(Boolean)
        .join('\n\n');
}

function upsertINIKey(lines, key, value) {
    const lowerKey = key.toLowerCase();
    let replaced = false;
    const out = lines.map((line) => {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith('#') || trimmed.startsWith(';'))
            return line;
        const eqIdx = trimmed.indexOf('=');
        if (eqIdx === -1)
            return line;
        const k = trimmed.slice(0, eqIdx).trim().toLowerCase();
        if (k === lowerKey) {
            replaced = true;
            return `${key} = ${value}`;
        }
        return line;
    });
    if (!replaced) {
        out.push(`${key} = ${value}`);
    }
    return out;
}

function mapSurgeLogLevel(level) {
    const l = String(level || '').toLowerCase();
    if (l === 'debug' || l === 'verbose')
        return 'verbose';
    if (l === 'warning' || l === 'error')
        return 'warning';
    return 'notify';
}

function mapSingboxLogLevel(level) {
    const l = String(level || '').toLowerCase();
    if (l === 'silent' || l === 'panic' || l === 'fatal')
        return 'error';
    if (l === 'notify')
        return 'info';
    if (['trace', 'debug', 'info', 'warn', 'warning', 'error'].includes(l))
        return l === 'warning' ? 'warn' : l;
    return 'info';
}

function mapMihomoLogLevel(level) {
    const l = String(level || '').toLowerCase();
    if (l === 'verbose' || l === 'trace')
        return 'debug';
    if (l === 'notify')
        return 'info';
    if (l === 'warn')
        return 'warning';
    if (['debug', 'info', 'warning', 'error', 'silent'].includes(l))
        return l;
    return 'info';
}

/**
 * Extract common settings (dns, ipv6, logLevel) from a client base template.
 */
export function extractCommonTemplateConfig(client, rawText) {
    const text = String(rawText || '').trim();
    const dns = [];
    let ipv6 = null;
    let logLevel = null;

    if (!text) {
        return { dns, ipv6, logLevel };
    }

    if (client === 'mihomo') {
        let doc;
        try {
            doc = yaml.load(text);
        }
        catch (err) {
            throw new Error(`Mihomo 模板 YAML 解析失败：${err instanceof Error ? err.message : '格式错误'}`);
        }
        if (doc && typeof doc === 'object') {
            if (doc.dns && typeof doc.dns === 'object') {
                for (const key of ['nameserver', 'default-nameserver', 'fallback']) {
                    if (Array.isArray(doc.dns[key])) {
                        for (const item of doc.dns[key])
                            addUniqueDNS(dns, item);
                    }
                }
            }
            if (typeof doc.ipv6 === 'boolean')
                ipv6 = doc.ipv6;
            if (typeof doc['log-level'] === 'string' && doc['log-level'].trim())
                logLevel = doc['log-level'].trim();
        }
        return { dns, ipv6, logLevel };
    }

    if (client === 'singbox') {
        let doc;
        try {
            doc = JSON.parse(text);
        }
        catch (err) {
            throw new Error(`sing-box 模板 JSON 解析失败：${err instanceof Error ? err.message : '格式错误'}`);
        }
        if (doc && typeof doc === 'object') {
            if (doc.dns && Array.isArray(doc.dns.servers)) {
                for (const srv of doc.dns.servers) {
                    if (srv && typeof srv.address === 'string')
                        addUniqueDNS(dns, srv.address);
                }
            }
            if (doc.log && typeof doc.log.level === 'string' && doc.log.level.trim())
                logLevel = doc.log.level.trim();
        }
        return { dns, ipv6, logLevel };
    }

    if (client === 'surge') {
        const sections = splitINISections(text);
        const gen = sections.find((s) => s.name === 'general');
        if (gen) {
            for (const line of gen.lines) {
                const trimmed = line.trim();
                if (!trimmed || trimmed.startsWith('#') || trimmed.startsWith(';'))
                    continue;
                const eqIdx = trimmed.indexOf('=');
                if (eqIdx === -1)
                    continue;
                const k = trimmed.slice(0, eqIdx).trim().toLowerCase();
                const v = trimmed.slice(eqIdx + 1).trim();
                if (k === 'dns-server' || k === 'encrypted-dns-server') {
                    for (const part of v.split(','))
                        addUniqueDNS(dns, part);
                }
                else if (k === 'ipv6') {
                    if (v.toLowerCase() === 'true')
                        ipv6 = true;
                    else if (v.toLowerCase() === 'false')
                        ipv6 = false;
                }
                else if (k === 'loglevel') {
                    logLevel = v;
                }
            }
        }
        return { dns, ipv6, logLevel };
    }

    if (client === 'quanx') {
        const sections = splitINISections(text);
        const dnsSec = sections.find((s) => s.name === 'dns');
        if (dnsSec) {
            for (const line of dnsSec.lines) {
                const trimmed = line.trim();
                if (!trimmed || trimmed.startsWith('#') || trimmed.startsWith(';'))
                    continue;
                if (trimmed.toLowerCase() === 'no-ipv6') {
                    ipv6 = false;
                    continue;
                }
                const eqIdx = trimmed.indexOf('=');
                if (eqIdx === -1)
                    continue;
                const k = trimmed.slice(0, eqIdx).trim().toLowerCase();
                const v = trimmed.slice(eqIdx + 1).trim();
                if (k === 'server' || k === 'doh-server') {
                    addUniqueDNS(dns, v);
                }
            }
        }
        return { dns, ipv6, logLevel };
    }

    return { dns, ipv6, logLevel };
}

/**
 * Non-destructively merge common settings (dns, ipv6, logLevel) into a target client template.
 */
export function applyCommonTemplateConfig(targetClient, existingText, common) {
    const raw = String(existingText || '').trim();
    const { dns = [], ipv6 = null, logLevel = null } = common || {};

    if (targetClient === 'mihomo') {
        let doc = {};
        if (raw) {
            try {
                const parsed = yaml.load(raw);
                if (parsed && typeof parsed === 'object')
                    doc = parsed;
            }
            catch {
                doc = {};
            }
        }
        if (dns.length > 0) {
            doc.dns = doc.dns && typeof doc.dns === 'object' ? doc.dns : {};
            doc.dns.enable = true;
            doc.dns.nameserver = [...dns];
        }
        if (ipv6 !== null)
            doc.ipv6 = ipv6;
        if (logLevel)
            doc['log-level'] = mapMihomoLogLevel(logLevel);
        return yaml.dump(doc, { noRefs: true, lineWidth: 120 }).trim();
    }

    if (targetClient === 'singbox') {
        let doc = {};
        if (raw) {
            try {
                const parsed = JSON.parse(raw);
                if (parsed && typeof parsed === 'object')
                    doc = parsed;
            }
            catch {
                doc = {};
            }
        }
        if (dns.length > 0) {
            doc.dns = doc.dns && typeof doc.dns === 'object' ? doc.dns : {};
            doc.dns.servers = dns.map((addr, i) => {
                const srv = { tag: `dns-${i + 1}`, address: addr };
                if (isCNorDirectDNS(addr))
                    srv.detour = 'direct';
                return srv;
            });
        }
        if (logLevel) {
            doc.log = doc.log && typeof doc.log === 'object' ? doc.log : {};
            doc.log.level = mapSingboxLogLevel(logLevel);
        }
        return JSON.stringify(doc, null, 2);
    }

    if (targetClient === 'surge') {
        const sections = splitINISections(raw);
        let gen = sections.find((s) => s.name === 'general');
        if (!gen) {
            gen = { header: '[General]', name: 'general', lines: [] };
            sections.splice(1, 0, gen);
        }
        if (dns.length > 0) {
            const plain = dns.filter((d) => !isEncryptedDNS(d));
            const encrypted = dns.filter((d) => isEncryptedDNS(d));
            if (plain.length > 0) {
                gen.lines = upsertINIKey(gen.lines, 'dns-server', `system, ${plain.join(', ')}`);
            }
            if (encrypted.length > 0) {
                gen.lines = upsertINIKey(gen.lines, 'encrypted-dns-server', encrypted.join(', '));
            }
        }
        if (ipv6 !== null) {
            gen.lines = upsertINIKey(gen.lines, 'ipv6', ipv6 ? 'true' : 'false');
        }
        if (logLevel) {
            gen.lines = upsertINIKey(gen.lines, 'loglevel', mapSurgeLogLevel(logLevel));
        }
        return joinINISections(sections);
    }

    if (targetClient === 'quanx') {
        const sections = splitINISections(raw);
        let dnsSec = sections.find((s) => s.name === 'dns');
        if (!dnsSec) {
            dnsSec = { header: '[dns]', name: 'dns', lines: [] };
            const genIdx = sections.findIndex((s) => s.name === 'general');
            sections.splice(genIdx >= 0 ? genIdx + 1 : 1, 0, dnsSec);
        }
        const preserved = dnsSec.lines.filter((line) => {
            const trimmed = line.trim();
            if (!trimmed)
                return false;
            if (trimmed.startsWith('#') || trimmed.startsWith(';'))
                return true;
            const lower = trimmed.toLowerCase();
            if (ipv6 !== null && lower === 'no-ipv6')
                return false;
            if (dns.length > 0) {
                const eqIdx = trimmed.indexOf('=');
                if (eqIdx !== -1) {
                    const k = trimmed.slice(0, eqIdx).trim().toLowerCase();
                    if (k === 'server' || k === 'doh-server')
                        return false;
                }
            }
            return true;
        });
        const newLines = [...preserved];
        if (ipv6 === false) {
            newLines.push('no-ipv6');
        }
        if (dns.length > 0) {
            const plainLines = [];
            const dohLines = [];
            for (const d of dns) {
                if (d.toLowerCase().startsWith('https://')) {
                    dohLines.push(`doh-server=${d}`);
                }
                else if (!isEncryptedDNS(d)) {
                    plainLines.push(`server=${d}`);
                }
            }
            if (dohLines.length > 0 && plainLines.length === 0) {
                plainLines.push('server=223.5.5.5');
            }
            newLines.push(...plainLines, ...dohLines);
        }
        dnsSec.lines = newLines;
        return joinINISections(sections);
    }

    return raw;
}
