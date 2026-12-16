# 03. 节点处理流水线与脚本开发指南

[English](03-pipeline-and-scripts.md) | 简体中文 | [返回 README](../README.zh-CN.md)

## 流水线机制

所有节点列表都会按顺序经过 `pipeline.Chain` 中的各个 `pipeline.Processor`：

```go
type Processor interface {
    Name() string
    Process(ctx context.Context, proxies []model.Proxy) ([]model.Proxy, error)
}
```

在**无状态模式**（`/convert/config`、`/convert/nodes`）下，`pipeline.BuildFromOptions` 按以下固定顺序构建流水线：
1. `UselessFilter`（`remove_useless=true`）：剔除剩余流量、到期提醒、官网网址等无效节点
2. `RegexFilter`：正则保留（`include`）与正则排除（`exclude`）
3. `TypeFilter`：协议类型保留与排除
4. `RegionFilter`：地区保留与排除
5. `QuickSettingOperator`：协议参数覆写（`udp`、`tfo`、`scv`）
6. `RenameOperator`：正则重命名
7. `FlagEmojiOperator`：添加或移除地区国旗 Emoji
8. `AppendTypeOperator`：追加协议标签
9. `DedupOperator`：节点去重
10. `SortOperator`：按名称升序或降序排列

在**完整模式**（托管订阅与组合订阅）中，你可以自由编排、启用/停用并调整每一步内置处理步骤与 JS 脚本的执行顺序。

## 内置处理步骤说明

| 处理步骤 | 作用说明 |
| :--- | :--- |
| 过滤无效节点 | 自动识别并剔除流量提示、过期提醒、官网提示等非代理节点 |
| 正则筛选 / 排除 | 按节点名称匹配正则表达式保留或剔除节点 |
| 协议筛选 | 按 `type`（`ss`、`vmess`、`vless`、`trojan`、`hysteria2` 等）筛选节点 |
| 地区筛选 | 按识别出的地区标签保留或排除节点 |
| 国旗 Emoji | 为节点名称自动添加或移除对应国家/地区国旗 Emoji |
| 正则重命名 | 使用正则匹配与替换规则批量改写节点名称 |
| 追加协议标签 | 在节点名称末尾追加协议类型标识 |
| 协议参数覆写 | 批量覆盖节点的 `udp`、`tfo`（TCP Fast Open）、`skip_cert_verify`（跳过证书验证） |
| 节点去重 | 移除重复的节点条目 |
| 名称排序 | 按节点名称进行升序或降序排列 |

## JavaScript 沙箱（`goja`）

`super-sub` 内置纯 Go 实现的 `goja` JS 沙箱（`internal/jsruntime`），每次执行均受超时限制（`js.timeout`，默认 `2s`）。

### 统一入口函数：`operator(proxies, args)`

无论脚本在界面上归类为「节点改写」「节点过滤」还是「自定义」，统一使用 `operator(proxies, args)` 作为入口：

```javascript
function operator(proxies, args) {
  return proxies
    .filter((p) => !/官网|套餐|剩余流量/i.test(p.name))
    .map((p) => {
      p.name = `[精选] ${p.name}`;
      return p;
    });
}
```

- **`proxies`**：归一化后的 `Proxy` 对象数组（常用字段包括 `name`、`type`、`server`、`port`、`password`、`uuid`、`udp`、`tfo`、`tls`、`transport` 等）。
- **`args`**：步骤执行时传入的可选参数对象。
- **返回值**：返回处理后的 `Proxy` 对象数组。

### 脚本引用的快照语义

在订阅或组合订阅中引入脚本时，系统会将当前脚本内容**保存为一份快照副本**存入该订阅的 `operators_json`。后续在「脚本管理」中修改原脚本时，**不会**自动改动已引用该脚本的既有订阅，避免线上分享链接意外变化。
