# Development

## Layout

| Path | Contents |
|---|---|
| `tigr_icmp/checksum.tg`, `ext.tg`, `message.tg`, `ip.tg`, `engine.tg` | portable, no imports outside the module |
| `tigr_icmp/net.tg`, `winping.tg` | adapters over `tigr_net` |
| `tigr_icmp/__init__.tg` | the `tigr_icmp` import |
| `icmp/__init__.tg` | the `icmp` import: re-exports the portable part |
| `tests/` | tests, benchmark, golden vector generators |

See also the [module map](../MODULE_MAP.md).

## Design

- **Sans-IO first.** The codec and the engine never touch a socket or a clock: bytes in, bytes out,
  time a parameter. The blocking helpers, a poll loop and a test script drive the same engine. The
  equivalence tests are at this boundary: same wire bytes and same decisions as Go and Rust.
- **The codec is a literal port** of `x/net/icmp`, odd corners included: the extension header is found
  by the announced length and again at 128 bytes, the original datagram field is at least 128 bytes
  when extensions follow, `marshal` writes the MPLS class and type itself, an empty pseudo header
  leaves the ICMPv6 checksum zero, and the error strings are Go's.
- **Where it differs.** No threads or async: `receive(timeout_ms)` is the only blocking call of the
  socket adapter and the engine hands out the nearest deadline. Traceroute is a state machine
  (`Tracer`), not a callback loop. Errors are matched to their probe through the quoted datagram,
  which `x/net/icmp` leaves to the caller; late and foreign messages are ignored (`EV_NONE`).
- **No global state, no float.** Round trips are integer microseconds and the standard deviation uses
  an integer square root.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 [-Daomai PATH] [-NoLinux] [-NetPath DIR]
```

The script uses the `tigr_net` checkout beside this repository (or `-NetPath`) and runs:

| Test | Checks | Where |
|---|---|---|
| `tests/test_codec.tg` | 16,206 | `daomai run` and linux-x64 build |
| `tests/test_engine.tg` | 88 | `daomai run` and linux-x64 build |
| `tests/test_winping.tg` | 20 | native Windows build, loopback only |
| `tests/test_netns.tg` (`tests/run_netns.ps1`) | 55 | real sockets as root in WSL Debian |

- `tests/vectors/codec.tsv`: 4,218 rows from Go `golang.org/x/net/icmp` v0.65.0 (`tests/golden/gen.go`):
  every body type with and without MPLS, interface and raw extensions, truncations, flipped bytes and
  700 deterministic garbage messages. Each row holds the input, Go's parsed summary or error and the
  bytes Go's `Marshal` produces.
- `tests/vectors/pnet.tsv`: 804 rows from Rust `pnet_packet` 0.35 (`tests/golden/rust`): echo request
  and reply, the ICMPv6 checksum, and checksums of 300 random messages for both families.
- The namespace test builds three network namespaces (two hosts and a forwarding router, IPv4 and
  IPv6, a 1280 byte MTU link); nothing leaves the machine. It turns the router's ICMP rate limit off.

Regenerate the vectors with `tests/golden/regen.ps1` (needs `go`; the Rust part needs `cargo`).

## Performance

`tests/bench.tg`, native builds on one machine, measured with DaoMai 0.2.4:

| | windows-x64 | linux-x64 (WSL2) |
|---|---|---|
| checksum, 1400 byte message | 666 MB/s | 430 MB/s |
| echo marshal and parse, 64 byte message | 160,000 per second | 219,000 per second |
| echo marshal and parse, 1.4 KB (ICMPv6) | 60 MB/s of message bytes | 19 MB/s |
| time exceeded with MPLS extension, parse | 168,000 per second (25 MB/s) | 290,000 per second (43 MB/s) |

Build it with the command at the top of the file.

## Origin and licences

The codec is a port of Go `golang.org/x/net/icmp` v0.65.0 (`message.go`, `messagebody.go`, `echo.go`,
`dstunreach.go`, `timeexceeded.go`, `paramprob.go`, `packettoobig.go`, `multipart.go`, `extension.go`,
`mpls.go`, `interface.go`), BSD-3-Clause, Copyright 2009 The Go Authors
([LICENSE-UPSTREAM](../LICENSE-UPSTREAM)). The engine's reply keying and shared socket design follow
Rust `surge-ping` 0.8.4 (MIT, Copyright (c) 2021 kolapapa, <https://github.com/kolapapa/surge-ping>):
design only, no code. `pnet_packet` 0.35 (MIT OR Apache-2.0, <https://github.com/libpnet/libpnet>)
is a second oracle for the checksum and echo bytes. The Windows adapter calls the system `iphlpapi`
ICMP helper API.

New code is MIT or Apache-2.0 ([LICENSE-MIT](../LICENSE-MIT), [LICENSE-APACHE](../LICENSE-APACHE));
the ported parts keep the BSD-3-Clause terms of [LICENSE-UPSTREAM](../LICENSE-UPSTREAM).
