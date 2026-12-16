# 03. Node Processing Pipeline & Scripting Guide

English | [简体中文](03-pipeline-and-scripts.zh-CN.md) | [Back to README](../README.md)

## Pipeline Architecture

Every node list passes through a `pipeline.Chain` of `pipeline.Processor` steps in strict sequential order:

```go
type Processor interface {
    Name() string
    Process(ctx context.Context, proxies []model.Proxy) ([]model.Proxy, error)
}
```

In **stateless mode** (`/convert/config`, `/convert/nodes`), `pipeline.BuildFromOptions` constructs the chain in this order:
1. `UselessFilter` (`remove_useless=true`) — drops traffic/expiry/website info nodes
2. `RegexFilter` (include / exclude patterns)
3. `TypeFilter` (include / exclude protocol types)
4. `RegionFilter` (include / exclude regions)
5. `QuickSettingOperator` (protocol overrides: `udp`, `tfo`, `scv`)
6. `RenameOperator` (regex rename rules)
7. `FlagEmojiOperator` (add or remove regional flag emojis)
8. `AppendTypeOperator` (append `[SS]`, `[VMess]`, etc.)
9. `DedupOperator` (remove duplicate nodes)
10. `SortOperator` (ascending or descending name sort)

In **full mode** (managed subscriptions & collections), you can freely compose and reorder built-in steps and JavaScript scripts in any sequence.

## Built-in Processing Steps

| Step Type | Description |
| :--- | :--- |
| Filter Useless Nodes | Removes informational entries (e.g., remaining traffic, expiration notices, homepage URLs) |
| Regex Include / Exclude | Keeps or drops nodes whose `name` matches the configured regex patterns |
| Type Filter | Keeps or drops nodes by `type` (`ss`, `vmess`, `vless`, `trojan`, `hysteria2`, etc.) |
| Region Filter | Keeps or drops nodes by detected region |
| Flag Emoji | Automatically prepends or removes regional flag emojis on node names |
| Regex Rename | Rewrites node names using `pattern@replacement` or regex pairs |
| Append Protocol Type | Appends the protocol tag to node names |
| Quick Settings | Overrides `udp`, `tfo` (TCP Fast Open), and `skip_cert_verify` (`scv`) via `TriBool` |
| Deduplicate | Removes duplicate proxy entries |
| Sort by Name | Sorts nodes alphabetically (ascending or descending) |

## JavaScript Sandbox (`goja`)

`super-sub` embeds a pure-Go `goja` ECMAScript runtime (`internal/jsruntime`) with configurable execution timeout (`js.timeout`, default `2s`).

### Unified Entry Function: `operator(proxies, args)`

All user scripts—whether categorized as node rewrite, node filter, or custom script—use the same `operator(proxies, args)` entry function:

```javascript
function operator(proxies, args) {
  return proxies
    .filter((p) => !/官网|套餐|剩余流量/i.test(p.name))
    .map((p) => {
      p.name = `[VIP] ${p.name}`;
      return p;
    });
}
```

- **`proxies`**: Array of normalized `Proxy` objects (`name`, `type`, `server`, `port`, `password`, `uuid`, `udp`, `tfo`, `tls`, `transport`, etc.).
- **`args`**: Optional key-value arguments passed when the step runs.
- **Return value**: Must return the transformed array of `Proxy` objects.

### Snapshot Semantics on Reference

When you import a script from **Script Management** into a subscription or collection, `super-sub` stores a **snapshot copy** inside `operators_json`. Editing the script later in Script Management does **not** silently alter existing subscriptions—preserving predictable production links.
