# x1la custom Xray-core patches

Repo: [`0x04A1A430/x1la-core`](https://github.com/0x04A1A430/x1la-core)

Base: [Jolymmiles/Xray-core](https://github.com/Jolymmiles/Xray-core) `main` @ `e4b6136b` (2026-11-19).
Version string: `Xray 26.11.10-2112.x1la (Xray, Penetrates Everything.(x1la-custom))`.

What the patches do (for Remnawave nodes where nginx terminates TLS locally on loopback):

1. `core/core.go` — flavour `x1la` in `Version()`/codename.
2. `common/protocol/http/headers.go` — trust `X-Forwarded-For` from loopback peers.
3. `app/stats/online_map.go` — stop dropping `127.0.0.1`/`::1` keys.
4. `app/dispatcher/presence.go` — `validPresenceIP` accepts loopback.
5. `app/dispatcher/presence_provider.go` — for loopback peer use inbound source (XFF) IP; never record loopback as a client address.
6. `common/session/presence.go` — `NewPresenceScope` allows loopback.
7. `transport/internet/system_listener.go` — auto-detect nginx PROXY protocol v1 on loopback peers, preserve physical peer.
8. `common/singmux/` — SMUX keepalive and H2MUX ping health checks close silent/half-open carriers and remove them from the pool.
9. Upstream bug fixes — dual-stack DNS partial failure (`app/dns`), readv error propagation (`common/buf`), 30 s TLS/REALITY handshake bound on TCP (`transport/internet/tcp`), `burstObservatory` probe timestamps/failure delay (`app/observatory/burst`), and XHTTP fixes: h2flow stuck-download/stopped-reader accounting, joined 32 KiB stream uploads, and bounded HTTP/1.1 packet-up upload pools (`transport/internet/splithttp`).
10. Additional upstream fixes — TUN TCP half-close when the outbound completes (Moonlight/RTSP), Hysteria BBR STARTUP app-limited and sampler byte-accounting fixes, VLESS Encryption 0-RTT wall-clock ticket expiry and retry on refused 0-RTT tickets, and multi-record TLS ClientHello sniffing (`common/protocol/tls`, `proxy/tun`, `proxy/vless`, `transport/internet/hysteria`).
11. iOS/mobile memory — XHTTP servers default `h2Params.MaxReadFrameSize` to 16 KiB when unset (overridable), bounding Go HTTP/2 clients' per-stream upload scratch buffers under the iOS NetworkExtension 50 MiB limit; H2MUX inbound caps stay configurable via `smux.h2muxMaxReadFrameSize`.

The full unified diff against the base commit is in `docs/fork/x1la.patch`.

## Build

CGO off; the `golang:1.27` image keeps `go` outside `PATH`:

```sh
docker run --rm -v "$PWD":/src -w /src \
  -e CGO_ENABLED=0 -e HOME=/tmp golang:1.27 \
  /usr/local/go/bin/go build -tags http2legacy -trimpath \
  -ldflags "-s -w" -o /src/build/xray ./main
```

Native build:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -tags http2legacy -trimpath \
  -ldflags "-s -w" -o build/xray-x1la-linux-amd64 ./main
```

Verify:

```sh
./build/xray-x1la-linux-amd64 version
# Xray 26.11.10-2112.x1la (Xray, Penetrates Everything.(x1la-custom)) ...
```

## Release

1. Make sure `main` is green in `Tests and Checkings`.
2. Create a GitHub Release for the tag `v26.11.10-2112.x1la` (or the current version string) and publish it.
3. `.github/workflows/release.yml` builds `linux/amd64` and `linux/arm64`, smoke-tests the amd64 build, and uploads zipped packages, bare binaries and `.sha256` checksums to the release.

Assets:

- `xray-x1la-linux-amd64.zip`
- `xray-x1la-linux-arm64.zip`
- `xray-x1la-linux-amd64`, `xray-x1la-linux-arm64`
- matching `.sha256` files
