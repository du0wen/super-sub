CREATE TABLE IF NOT EXISTS rulesets (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    source_type TEXT NOT NULL DEFAULT 'custom',
    url TEXT NOT NULL DEFAULT '',
    format TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    extra_rules_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
