# wang-doris

Bounded Apache Doris Stream Load request/receipt primitives and a **diagnostic loopback-only** Wang client. Prefer the native [wang-mysql](https://github.com/neko233-com/wang-mysql) SQL protocol library for experiments with FE SQL; native-password/typed prepared features there are tested against MariaDB, not Doris. This package does not implement the Doris engine or pretend to be a complete database driver.

- `PrepareStreamLoad`: exact ASCII database/table/label names, JSON Lines or CSV append, strict mode, zero filter ratio, 1 MiB UTF-8 body cap, server timeout 1–60s. Does not validate row schema or derive a label; caller owns batch identity/content and durable label reconciliation.
- `DecodeStreamLoadResponse`: raw bounded flat JSON ≤64 KiB, decoded unique keys, exact signed Int64 from original wire lexemes (no DOM precision loss), matching label/terminal status and reconciled row counts. `Success` is clean only if all rows loaded; any filtered/unselected row returns a committed partial result. `Publish Timeout` is committed but not yet visible; **never replay**. `Label Already Exists` requires reconciliation, not proof that the current body was applied. Exact matched `Fail` is known failure. Unknown/malformed status after dispatch is unknown. Two-phase commit is refused.
- `LoadLocal`: synthetic direct BE only, exact numeric `127.0.0.1:port`, one PUT, caller deadline 1–60s and full raw response cap 1–64 KiB. No credentials, redirect following, retry or implicit replay, no logging response body. Invalid local request fails before dispatch. Incomplete transport/307/ambiguous response returns `UnknownOutcome`.

The request uses immediate bounded HTTP/1.1 upload (no `Expect: 100-continue`). Real Doris authenticated FE/BE redirect, TLS and true streaming are **not validated/supported by this diagnostic transport**. These require a verified explicit auth/transport lane. The direct BE request shape and receipt statuses follow [official Apache Doris Stream Load reference](https://doris.apache.org/docs/4.x/data-operate/import/import-way/stream-load-manual/) and [direct BE overview](https://doris.apache.org/docs/4.x/key-features/stream-load/).

## Install and verify

Use `import Doris;` in an ordinary project, with `{ git = "https://github.com/neko233-com/wang-doris", branch = "main" }` and lock exact reviewed commits. This source pins `wang-http` `10438542735efc1cada32c6839fe6da36e35032d`. For this repository use `wang get . --install WangHttp --commit 10438542735efc1cada32c6839fe6da36e35032d --reachable` to provision the exact source cache; never silently repin.

```
wang check . --ownership
wang test tests/StreamLoad.test.wang --strict -j 1
wang test tests/StreamLoad.test.wang --strict --native -j 1
WANG_GATE_COMPILER=wang python3 -B integration/RunLocalPeer.py
```

Actual Mac Wang 1.0.10 compiler SHA256 `b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed`: fresh isolated HTTP source cache, strict package/ordinary fixture, focused VM/native 3/3 each and independent local Python HTTP peer 11/11 each (success, publish timeout, committed partial, known fail, decoded duplicate label, wrong label, exact Int64 overflow, redirect, truncation, cap, deadline), no automatic replay. Git disabled after exact v3 lock. Temporary peer binary and sockets cleaned. No real Doris, external service, TLS, SQL compatibility, throughput, multi-platform or production acceptance claim.

Bilingual API: [English](docs/api/en/index.html) / [简体中文](docs/api/zh-CN/index.html). Compiler inventory9, curated5, structural4. Regenerate or `--check` via `python3 -B tools/GenerateApi.py --wang-root ../wang --wang /path/to/wang`.

Opt-in [native HTTPS direct-BE adapter](https/README.md) reuses root receipt and the reviewed shared TLS HTTP transport. Actual synthetic TLS1.3 Linux x64 peer14/14; no root TLS dependency, direct BE only, no real Doris/cloud or remote production acceptance. Exact cold public package graph strict and unchanged lock verified; prior actual native source gate separate.

Optional [HTTPS child](https/README.md) now has actual bundled stock0 cold native Linux x64 musl synthetic14/14; exact four-row lock, toolchain-free build (Git-only custody), no user archive or real Doris. Historical external-archive receipt remains separate.

## Canonical migration receipt

Current source requires PascalCase aliases `Doris`, `DorisHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 3/3 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/308/47 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
