---
name: wang-doris-https
description: Optional verified native Linux x64 TLS1.3 direct-BE Doris Stream Load adapter; bounded one-dispatch with explicit trust, no redirect/replay.
---
Read `https/README.md`, `https/wang.toml`, `https/src/Lib.wang`, root skill. Exact same-snapshot installed Doris root+https and HTTP root+https source `10438542735efc1cada32c6839fe6da36e35032d`; explicit four-row v3 lock. Native Linux x64 musl explicit stock0 with compiler-shipped TLS provider; root remains TLS-free.

- `LoadVerified` requires explicit trusted HTTPS origin/hostname, exact numeric IPv4 dial target, one trusted DER CA and bounded Basic credentials. Root validates database/table/label/body/format. No credentials in URL/log, no app bytes before verified handshake, no redirects/replay/fallback.
- Inspect `Committed`, `Visible`, `UnknownOutcome`; `Publish Timeout` not visible yet but committed; unknown/duplicate label require reconciliation, never auto replay. No raw error body or credential return.
- Direct BE only, no Expect/continue/FE redirect, real Doris/remote service or other platform proof. Actual native synthetic local peer14/14, see README exact hashes. `CWANG=0 WANG_GATE_CHECK_ONLY=1 WANG_GATE_COMPILER=/absolute/wang bash scripts/RunNativeGate.sh <reviewed source>` for cold strict graph; full fixture only with exact prebuilt peer/hash, idle cached Kiri, synthetic cert and credentials (explicit maintainer prep only; archive1 historical, never fallback). Never use real credentials or user service.

Exact cold public graph strict source proof passed, lock/source in README. Native execution proof remains the reviewed staged-source actual14/14.

- Actual bundled stock0 exact cold source ba23c0e5 + HTTP1043854, v3 four-row immutable lock, strict12/375/54, native static amd64 guest on AArch64 Kiri all14/14 synthetic TLS1.3/ALPN. No external archive or compiler/toolchain. Historical archive receipt separate.

- Exact canonical current source 9e56b02c99c382f7d29d0470bedb6e524302dd1e, HTTP efa2511; CWANG=0 strict retirement19f primary root 3/3 local VM actual and HTTPS local graph 10/308/47 ownership clean. Historical native/cloud/service proofs stay version-scoped.
