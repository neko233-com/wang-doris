# wang-doris

Apache Doris Stream Load 有界请求与回执工具，附带**仅供合成回环诊断**的纯 Wang 客户端。优先复用 wang-mysql 作为 FE SQL 协议实验基础，但尚未在真实 Doris 中验证 SQL、认证、预处理语句或 TLS。

- `PrepareStreamLoad`：严格数据库/表/标签，JSON Lines 或 CSV，1 MiB UTF-8 正文、严格模式、零容错比、1–60 秒服务端超时。调用方负责批次内容、标签与持久化对账。
- `DecodeStreamLoadResponse`：原始 JSON 有界扫描，拒绝解码后重复键，Int64 原始数字不会饱和或四舍五入，匹配标签并对账行数。`Success` 且无丢弃行才成功；部分已提交和 `Publish Timeout`（已提交尚不可见）不得重放；标签重复需对账，不能断言当前正文已提交。
- `LoadLocal`：仅 `127.0.0.1:port` 合成直接 BE，单次 PUT，不发送凭据、不跟随重定向、不重试，传输中断或回执歧义返回 `UnknownOutcome`。没有 Expect/continue 或真实流式上传；当前不是生产远程客户端。

实际 Mac Wang1.0.10 严格检查、VM/native 各 3/3，独立 TCP 回环 11/11 各通过；无真实 Doris/跨平台/吞吐/生产声明。具体命令、源码锁、官方协议资料和边界见英文 README。

[中文 API](docs/api/zh-CN/index.html) / [English API](docs/api/en/index.html)。

可选 [原生 HTTPS 子包](https/README.md) 已通过 Linux x64 实际合成 TLS1.3 对端14/14，根包无 TLS 依赖；显式信任 CA/名称、无重放和凭据日志，仍未宣称真实 Doris/远程生产验收。

可选 [HTTPS 子包](https/README.md) 已实际通过官方 bundled stock0 Linux x64 musl 冷安装原生合成14/14；精确四行锁，构建仅Git源码托管，无用户外部归档/编译器，无真实Doris。历史外部归档回执独立。

## Canonical migration receipt

Current source requires PascalCase aliases `Doris`, `DorisHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 3/3 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/308/47 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
