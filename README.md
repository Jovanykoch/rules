> # rules

[中文](README.zh-CN.md)

An automated rule-generation repository for proxy and network tools. The project fetches `domain-list-community` and `GFWList`, parses the upstream data, and generates unified outputs for Surge, Clash, Quantumult X, sing-box, and V2Ray GeoSite.

## Update Schedule

- Automated build daily at 00:00 UTC (skipped when generated output is unchanged)
- Automatic build on pushes to `main` (documentation-only changes are ignored)
- Manual workflow dispatch is supported

## Local Build

Prerequisites:

- Python 3.12+
- [uv](https://github.com/astral-sh/uv)
- sing-box (the `sing-box` executable must be available in `PATH`)

```bash
uv sync
uv run generate
```

`uv run generate` can be invoked from any directory; all paths are anchored to the repository root.

Run tests:

```bash
uv run python -m unittest discover -s tests
```

## Rule Tags

- `reject`: Advertising and blocked-domain rules
- `loc-cn`: Rules for direct connections in mainland China
- `loc-!cn`: Rules for destinations outside mainland China
- `gfw`: Proxy rules from GFWList
- `gfw-skip`: Direct-connection allowlist rules from GFWList
- `ai`: Non-mainland-China AI service domains (OpenAI, Anthropic, Gemini, …)
- `streaming-cn`: Mainland-China streaming/media service domains (hand-maintained, for back-to-China routing)
- `school`: School and education service domains (hand-maintained: jjc.edu, lanecc.edu, Microsoft 365, Google accounts, Duo Security, Mimecast, …)
- `apple`: Apple service domains (App Store, iCloud, Apple Music, software updates, …)
- `apple-lite`: Lightweight Apple service domains (hand-maintained, 33 rules vs the full `apple` tag's ~1.6k; core Apple/iCloud/CDN suffixes, Akamai edge keywords, and Apple IP ranges — built for Loon, also published in every other format)
- `douyin`: Douyin (TikTok China) service domains (douyin.com, snssdk.com, Douyin Lite/Huoshan, Qishui Music, Douyin Pay/E-commerce, …)
- `china`: Mainland-China domain list — v2fly `cn` merged with felixonmars dnsmasq-china-list (~110k domains, same recipe as Loyalsoldier's `geosite:china-list`)
- `ads`: Ad/tracker blocklist — hagezi Multi PRO (~230k domains, recommended)
- `ads-mini`: Lightweight ad/tracker blocklist — hagezi Multi PRO mini (~60k domains)

## Artifacts in the `rel` Branch

Main artifacts include:

- `*.list`: Surge DOMAIN-SET files (domain-only)
- `*.yaml`: Clash `behavior: domain` payload files
- `*-ipcidr.yaml`: Clash `behavior: ipcidr` payload files, published only when a tag contains IP rules
- `*.quanx`: Quantumult X `filter_remote` files (block tags `reject` / `ads` / `ads-mini` use the `reject` policy, `gfw` uses `proxy`, other tags default to `direct`)
- `*.lsr`: Loon remote-rule files, published for every tag (`TYPE,value` lines with no embedded policy; the policy is assigned where the file is subscribed)
- `apple-lite.list`: The one exception to the Surge rule above — the `apple-lite` tag's `.list` is its Loon remote-rule file (`TYPE,value` lines with no embedded policy; the policy is assigned where the file is subscribed). It also works as a Surge RULE-SET (`RULE-SET,<url>,DIRECT`); it just can't be used as a DOMAIN-SET. The same Loon content is also published under the standard name `apple-lite.lsr`; `.list` is kept for existing subscriptions.
- `*.srs`: sing-box binary rule-set files
- `geosite.dat` / `geosite-cn.dat` / `geosite-gfw.dat`: V2Ray GeoSite data (domain-only)
- `ext/*`: Extension files maintained under `source/`

> **Note:** `rel` is an automatically published branch. The workflow force-pushes generated content, so do not edit it manually.

### IP Rules

Upstream data occasionally contains IP literals (e.g. from GFWList). They are extracted from the domain lists and published where the format natively supports them:

- sing-box: `ip_cidr` in the compiled `.srs`
- Quantumult X: `ip-cidr` lines in `*.quanx`
- Clash: `*-ipcidr.yaml` with `behavior: ipcidr`

Surge DOMAIN-SET files and V2Ray GeoSite data are domain-only by design, so IP rules are not included there.

## Common Download URLs

- https://raw.githubusercontent.com/Jovanykoch/rules/rel/reject.list
- https://raw.githubusercontent.com/Jovanykoch/rules/rel/loc-cn.list
- https://raw.githubusercontent.com/Jovanykoch/rules/rel/loc-!cn.list
- https://raw.githubusercontent.com/Jovanykoch/rules/rel/gfw.list
- https://raw.githubusercontent.com/Jovanykoch/rules/rel/reject.srs
- https://raw.githubusercontent.com/Jovanykoch/rules/rel/geosite.dat

## Client Usage Examples

- Surge: `DOMAIN-SET,https://raw.githubusercontent.com/Jovanykoch/rules/rel/reject.list,REJECT`
- Clash: Set `rule-providers` to `https://raw.githubusercontent.com/Jovanykoch/rules/rel/reject.yaml` with `behavior: domain`. When a `{tag}-ipcidr.yaml` file exists (e.g. `gfw-ipcidr.yaml`), add a second provider with `behavior: ipcidr`:

```yaml
rule-providers:
  gfw:
    type: http
    behavior: domain
    url: https://raw.githubusercontent.com/Jovanykoch/rules/rel/gfw.yaml
    path: ./gfw.yaml
    interval: 86400
  gfw-ipcidr:
    type: http
    behavior: ipcidr
    url: https://raw.githubusercontent.com/Jovanykoch/rules/rel/gfw-ipcidr.yaml
    path: ./gfw-ipcidr.yaml
    interval: 86400
```

- Quantumult X: Set `filter_remote` to `https://raw.githubusercontent.com/Jovanykoch/rules/rel/reject.quanx`
- Loon: Add remote rules with `.lsr` files (policy is set at subscription time), e.g. the lightweight Apple set: `https://raw.githubusercontent.com/Jovanykoch/rules/rel/apple-lite.lsr, policy=DIRECT, tag=Apple, enabled=true` — or import the ready-made lazy configuration [`example/Loon.lcf`](example/Loon.lcf), which wires up every tag plus `.lpx` plugins
- Surge: The same file works as a RULE-SET (not a DOMAIN-SET): `RULE-SET,https://raw.githubusercontent.com/Jovanykoch/rules/rel/apple-lite.list,DIRECT`
- sing-box: Set the remote rule-set URL to `https://raw.githubusercontent.com/Jovanykoch/rules/rel/reject.srs`

## Generation Pipeline

1. Download DLC/GFWList data
2. Parse and clean rules, including deduplication, parent-domain consolidation, IP-literal extraction, and dropping URL-only regexes
3. Generate files in multiple formats in parallel
4. Compile sing-box `.srs` files
5. Generate GeoSite protobuf data
6. Validate formats and publish the results to `rel`

## License and Upstream Attribution

The original code in this repository (generator scripts, CI workflows, tests, and the hand-maintained files under `source/`) is released under the MIT License (see `LICENSE`).

This is an independent project. It is not affiliated with, endorsed by, or a fork of any of the upstream projects listed below. Rule data is fetched from public upstream sources at build time, then cleaned, converted, and republished in proxy-tool formats. All upstream data remains subject to the licenses and terms of its respective project:

- [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) — MIT License, Copyright (c) 2018-2019 V2Ray. Primary domain data for most tags (`apple`, `douyin`, `ai`, `geolocation-cn`, …).
- [gfwlist/gfwlist](https://github.com/gfwlist/gfwlist) — data for the `gfw` / `gfw-skip` tags.
- [felixonmars/dnsmasq-china-list](https://github.com/felixonmars/dnsmasq-china-list) — WTFPL, merged with v2fly `cn` for the `china` tag.
- [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip) — `cn.txt` used by the `tools/mmdb` China-only MMDB generator (`chnroutes.mmdb`).
- [hagezi/dns-blocklists](https://github.com/hagezi/dns-blocklists) — GNU General Public License v3.0 (GPL-3.0). Multi PRO / PRO mini lists used for the `ads` / `ads-mini` tags.
