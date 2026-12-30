---
name: wang-doris
description: Bounded Apache Doris Stream Load request and exact receipt helpers, plus synthetic loopback diagnostic transport in Wang.
---

Read `wang.toml`, `wang.lock`, `src/Lib.wang`, `README.md`, and `PLAN.md`. Dependency wang-http exact `10438542735efc1cada32c6839fe6da36e35032d`; no floating updates. `import Doris;` after exact checked app lock. Canonical Wang const/var, PascalCase, @Test.

- `PrepareStreamLoad` builds strict append JSON Lines or CSV request fields only; ASCII names/label, UTF-8 body ≤1 MiB, server deadline 1–60s. Caller owns labels and reconciliation, not implicit row-schema validation.
- `DecodeStreamLoadResponse` reads exact raw bounded JSON lexemes, unique keys, matching label, exact Int64 and counts. Inspect `Committed`, `Visible`, `UnknownOutcome` separately; `Publish Timeout` committed but not yet visible; partial committed never replay; duplicate label requires reconciliation; unknown status not successful.
- `LoadLocal` only explicit synthetic loopback, one direct BE PUT, no credentials, redirect/retry, response logging or replay. No Expect/continue, TLS, live Doris, real SQL compatibility or large bulk streaming claims. Do not send production credentials or connect externally.
- `wang check . --ownership`; `wang test tests/StreamLoad.test.wang --strict -j 1` and `--strict --native -j 1`; independent `WANG_GATE_COMPILER=wang python3 -B integration/RunLocalPeer.py`. Exact local proof in README, use tiny owned temporary fixtures and cleanup. No GitHub Actions.

- Compiler-backed bilingual API docs: `docs/Metadata.json`, `tools/GenerateApi.py --check`; structural entries not claimed curated.
- Optional `wang-doris/https` child `LoadVerified` uses separately trusted native TLS1.3 HTTP transport, no root TLS dependency, verified local synthetic peer14/14. Read `https/.agents/skills/wang-doris-https/SKILL.md` for exact four-row lock and safety/limits. No live Doris or remote production claim.

- Official optional HTTPS child actual stock0 native cold14/14 synthetic on amd64 guest, compiler-owned TLS; no external archive/toolchain, Git-only custody. See child exact receipt.

- Exact canonical current source 9e56b02c99c382f7d29d0470bedb6e524302dd1e, HTTP efa2511; CWANG=0 strict retirement19f primary root 3/3 local VM actual and HTTPS local graph 10/308/47 ownership clean. Historical native/cloud/service proofs stay version-scoped.
