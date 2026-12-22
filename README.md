<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/header-dark.png">
    <img src="docs/assets/header-light.png" alt="x1la-core — graffiti street header" width="100%">
  </picture>
</div>

<div align="center">

[![Latest release](https://img.shields.io/github/v/release/0x04A1A430/x1la-core?style=for-the-badge&label=RELEASE&color=b6ff00&labelColor=0b0b0b)](https://github.com/0x04A1A430/x1la-core/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/0x04A1A430/x1la-core/test.yml?branch=main&style=for-the-badge&label=CI&color=ff2d95&labelColor=0b0b0b)](https://github.com/0x04A1A430/x1la-core/actions/workflows/test.yml)
[![License: MPL 2.0](https://img.shields.io/badge/LICENSE-MPL--2.0-00d9ff?style=for-the-badge&labelColor=0b0b0b)](LICENSE)
[![Go 1.27.3](https://img.shields.io/badge/GO-1.27.3-ffe600?style=for-the-badge&labelColor=0b0b0b)](go.mod)

</div>

> **XRAY CORE // CUSTOM BUILD**
> **STRAIGHT OUTTA LOOPBACK.**
> Real client IP behind local nginx — no `127.0.0.1` tags on the wall, no ghost users in the panel.

## // WHAT'S IN THE CAN

**x1la-core** is a server-focused custom Xray-core for Remnawave nodes where nginx terminates TLS locally and forwards traffic to Xray over loopback.

| Tag | What it does |
| --- | --- |
| `x1la` flavor | `core.Version()` ships as `26.11.10-2112.x1la` and the codename carries `(x1la-custom)` — you can see whose build is running. |
| `X-Forwarded-For` | Loopback peers are trusted for `X-Forwarded-For` automatically. No `sockopt.trustedXForwardedFor` needed from the panel. |
| `PROXY v1` | The system listener detects an nginx PROXY protocol v1 header on loopback peers and preserves the physical peer address. |
| Real presence | When the physical peer is loopback, presence falls back to the inbound source address (the real client from XFF) instead of recording `127.0.0.1`. |
| Loopback-safe map | The online map no longer silently rejects `127.0.0.1` / `::1` entries; the presence layer still refuses to save bare loopback as a client address. |
| Dead-carrier detection | SMUX keepalive and H2MUX HTTP/2 ping health checks close silent/half-open mux carriers and evict them from the pool. |
| Server backbone | Inherits the full [Jolymmiles/Xray-core](https://github.com/Jolymmiles/Xray-core) server hardening and features: in-tree sing-mux/H2MUX, exact online presence, REALITY controls, XDNS hardening, expanded sniffing, Hysteria/Realm extensions and more. |

## // THE PATCH LIST

The full x1la delta against the base commit lives in [`patches/x1la.patch`](patches/x1la.patch). Notes: [`X1LA.md`](X1LA.md).

| File | Change |
| --- | --- |
| `core/core.go` | `x1la` build flavor and codename. |
| `common/protocol/http/headers.go` | Trust `X-Forwarded-For` from loopback peers. |
| `app/stats/online_map.go` | Stop dropping loopback keys in the online map. |
| `app/dispatcher/presence.go` | `validPresenceIP` accepts loopback. |
| `app/dispatcher/presence_provider.go` | Loopback peer → inbound source IP; never record loopback as a client address. |
| `common/session/presence.go` | `NewPresenceScope` accepts loopback. |
| `transport/internet/system_listener.go` | Auto-detect nginx PROXY protocol v1 on loopback peers; preserve the physical peer. |
| `common/singmux/carrier_health.go` | SMUX keepalive + H2MUX ping health checks for dead/half-open carriers. |

## // HOW THE WALL IS WIRED

```text
  client
    │  TLS :443
    ▼
  nginx (local front)
    │  loopback + PROXY v1 / X-Forwarded-For
    ▼
  xray x1la-core ──► real client IP in stats, online map, panel presence
```

The panel never has to expose low-level sockopt knobs for this to work. Put nginx in front on the same host, keep the real client address in XFF or the PROXY header, and x1la-core takes care of the rest.

## // QUICK START

Build locally (CGO off, Linux/amd64 example):

```sh
mkdir -p build
docker run --rm -v "$PWD":/src -w /src \
  -e CGO_ENABLED=0 -e HOME=/tmp golang:1.27 \
  /usr/local/go/bin/go build -tags http2legacy -trimpath \
  -ldflags "-s -w" -o /src/build/xray ./main
```

Or straight with Go 1.27.3+:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -tags http2legacy -trimpath \
  -ldflags "-s -w" -o build/xray-x1la-linux-amd64 ./main

./build/xray-x1la-linux-amd64 version
# Xray 26.11.10-2112.x1la (Xray, Penetrates Everything.(x1la-custom)) ...
```

Install on a node:

```sh
install -m 0755 xray-x1la-linux-amd64 /usr/local/bin/xray
xray version
```

## // RELEASE DROP

Grab the latest build from the [Releases page](https://github.com/0x04A1A430/x1la-core/releases).

Every release ships Linux **amd64** and **arm64**:

| Asset | What's inside |
| --- | --- |
| `xray-x1la-linux-amd64.zip` | Static `xray` binary, `README.md`, `LICENSE`, `X1LA.md`, `geoip.dat`, `geosite.dat` |
| `xray-x1la-linux-arm64.zip` | Same package for `linux/arm64` |
| bare binaries | Ready-to-drop `xray` binaries for the same arches |
| `*.sha256` | Checksums |

Verify before you deploy:

```sh
sha256sum -c xray-x1la-linux-amd64.zip.sha256
```

## // CI / CD

The pipeline is intentionally boring so the wall stays clean:

- **`test.yml`** — runs on push/PR: format check, protobuf check, `go vet` (including integration tags), and the full test suite with `http2legacy`. Geodata is cached and hash-verified on miss.
- **`release.yml`** — runs when a GitHub Release is published: verifies the x1la patch markers, builds Linux amd64/arm64, smoke-tests the amd64 binary (`version` + `run -test`), packs zips, generates checksums and uploads every asset to the release.
- **`pre-release-validation.yml`** — optional manual heavyweight release gate for full structural presence/soak validation.
- **`docker.yml`** — builds and pushes the multi-arch container image to GHCR on release or manual dispatch.

## // REPO MAP

```text
.
├── app/                    core apps (dispatcher, stats, ...)
├── common/                 shared protocol and session code
├── core/                   version + build identity (x1la flavor)
├── main/                   xray CLI entrypoint
├── patches/x1la.patch      x1la diff against base commit
├── proxy/                  proxy protocols
├── testing/                test tiers and release gates
├── transport/              internet transports and system listener
├── docs/assets/header-*.png this README's wall art
├── X1LA.md                 x1la patch notes and build instructions
└── .github/workflows/      CI, release, validation, docker
```

## // CREDITS & LICENSE

- Base fork: [Jolymmiles/Xray-core](https://github.com/Jolymmiles/Xray-core) `main` @ `e4b6136b`.
- Upstream: [XTLS/Xray-core](https://github.com/XTLS/Xray-core) and its contributors.
- x1la patches: real client IP presence behind local nginx, PROXY/XFF handling, x1la build flavor.
- License: [Mozilla Public License 2.0](LICENSE). Keep the notices, keep the wall clean.

<div align="center">

**X1LA // STAY UNSEEN // KEEP THE PACKETS MOVING**

</div>
