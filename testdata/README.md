# testdata

Sanitized fixture files for unit and regression tests (`go test`).

- `subs/`: Sample subscription payloads (mixed URI list, Clash/Mihomo YAML, etc.)
- `profiles/`: Sample routing profiles (ACL4SSR `.ini`, native YAML Profile)
- `rulesets/`: Sample ruleset files (`.list`, Clash `payload:` YAML)

> **Note:** Never commit real/private subscription URLs, passwords, or tokens here. Use `data/` (gitignored) for local live testing data.
