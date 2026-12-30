# wang-doris-https (optional native transport)

The root package remains TLS-free. This explicitly imported child reuses the existing verified `wang-http/https` native TLS1.3 HTTP/1.1 byte transport and the root request/receipt decoder (`PrepareStreamLoad`, `DecodeStreamLoadResponse`). `LoadVerified` takes explicit separate HTTPS origin, exact numeric IPv4 dial endpoint/port, trusted DNS/IP SAN, one DER CA, bounded Basic credentials, database/table/label/format and body/deadlines. Credentials are never in the URL, logs or result; no application request before a verified handshake, no insecure fallback, redirects or retries. Only direct BE, no `Expect:100-continue`, FE redirect following, TLS1.2, system roots, DNS discovery, stream upload, or real production Doris acceptance. Unknown/partial/committed visibility cases retain root contract. Caller must reconcile label/unknown outcomes, never infer safe replay.

Install root and child from one exact reviewed public Git snapshot, HTTP root and HTTPS child at `10438542735efc1cada32c6839fe6da36e35032d` in the same exact four-row application v3 lock. Root/child same-repository dependency has no impossible self-referential tracked child lock. Default explicit `CWANG=0` uses compiler-shipped Linux x64 musl TLS provider, no user archives/toolchain. VM/WBC/other target TLS not established by this gate. `CWANG=0 WANG_GATE_CHECK_ONLY=1 WANG_GATE_COMPILER=/absolute/wang bash scripts/RunNativeGate.sh <reviewed source>` validates cold graph/strict consumer without Docker. Full gate requires exact prebuilt independent amd64 peer (`WANG_GATE_PEER` absolute path + `WANG_GATE_PEER_SHA256`), cached idle Kiri, synthetic certificate fixture tooling; only explicit maintainer `WANG_GATE_PREPARE_PEER=1` builds the peer offline. Git permitted for exact source custody, check/build have Git-only PATH. Explicit external archive `CWANG=1` is historical transitional only, no fallback.

Historical transitional external-archive native gate: actual local staged source graph (exact public HTTP tree, only temporary path manifests; no source import rewrite) strict12 modules/369 functions/54 structs, static ELF `62925812e4586322569662f48b373e64d61ba25f1ff2e83b655d10da8a5a50bc` with Wang1.0.10 compiler `b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed` and archive `9bda5bfc1e5182466f9e6c549024d1f9ea379581528a81cf1ae3f8aca7ab0292`. Actual independent Go TLS1.3 HTTP/1.1 peer14/14 Linux x64 Kiri, network-none, 1CPU/256MiB. Success, committed visibility pending, wrong CA/name before request, insecure/invalid credentials/invalid table no dial, redirect, exact overflow and duplicate key, HTTP failure, coding, truncation and deadline; no replay. Synthetic Basic only, no external credentials or real Doris. Cold exact public graph passed below.

Bilingual API: [English](docs/api/en/index.html) / [简体中文](docs/api/zh-CN/index.html). Generate from reviewed installed/staged child source with `python3 -B tools/GenerateApi.py --wang-root ../../wang --wang /path/to/wang --project /path/to/reviewed/child`, then repeat with `--check`.

Cold exact public source `6d315c7569e5ec9349e26e58db328db7e86d6edd` and HTTP source `10438542735efc1cada32c6839fe6da36e35032d`: fresh isolated four-row v3 same-snapshot root+child pairs, Git disabled after install, strict 12 modules/369 functions/54 structs, unchanged lock SHA256 `5f5df6512d1eab67d4eb8b1c827b11c055abdc1204b3dae091a7abd0c2f1cfa7`, frozen Wang1.0.10 b0f1664c. Owned cold cache removed. This was strict source check, not a repeated cold native TLS execution; previous local exact staged source native14/14 above.


## Official bundled stock0 cold native receipt

Same-snapshot public Doris source `ba23c0e5a4f509ce3210bb29e2870155fc010999`
and HTTP `10438542735efc1cada32c6839fe6da36e35032d`, four-row exact v3 lock
SHA256 `a6d8368e0741b852476caf36380d728ab2fdc14c3c32f21ee4e8585935a7402b`
unchanged. Frozen Wang1.0.10 `13d2b4c4cded37d5eb0b22e5f315c7496b8c3f7ef8d158d824357cf8a46dfec4`:
cold strict 12 modules / 375 functions / 54 structs. Native build clean HOME,
Git-only PATH, networking disabled for Git after install, explicit CWANG0, no
operator archive/foreign compiler. Static ELF x64 SHA256
`84b34de937513d88aca3b2676389bd7b26ce29947785042b3491291a9aa03017`.
Separate offline maintainer-prepared independent Go peer SHA256
`9bd2a0e18b62d299972234c4c2860cd3b2b1d8618a3f9dc7ca5320fd6dd79efc`.
Actual cached Ubuntu24.04 amd64 guest on AArch64 Kiri host, network-none,
1CPU/256MiB, TLS1.3 + ALPN HTTP/1.1 all **14/14** modes (ok, pending,
wrong CA/name, insecure/auth/table refusal, redirect, overflow, duplicate,
status/coding/truncated/timeout), no replay. Synthetic credentials only, no
real Doris or external service. This is stock0 acceptance for the exact native
consumer, not historical external archive or physical x64 throughput proof.

## Canonical migration receipt

Current source requires PascalCase aliases `Doris`, `DorisHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 3/3 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/308/47 ownership clean. No actual cloud/service or new native/TLS peer acceptance.

## Exact canonical installed receipt

Current immutable public source 9e56b02c99c382f7d29d0470bedb6e524302dd1e, exact application v3 lock 4eccfd7f2db0a1d1bad192fb44ab3ca2cf743093b86ba23f303560f628a58b96 unchanged, strict retirement19f2689 CWANG=0 Git-only PATH with network denied after acquisition: ok: 11 module(s), 309 function(s), 47 struct(s); ownership: ok (single-owner model). No actual live service/new native claim.
Locked direct package API regenerated: {"curated": 1, "entries": 3, "omittedGlobalDeclarations": 0, "structuralOnly": 2}.
