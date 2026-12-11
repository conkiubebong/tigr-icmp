# tigr-icmp

ICMPv4 and ICMPv6 for Tigr: a sans-IO message codec (a port of Go `golang.org/x/net/icmp`), the
Internet checksum, a ping and traceroute engine (the reply matching of Rust `surge-ping`), and
thin adapters that run it over `tigr-net` raw and datagram sockets (Linux and Windows) or over
Windows' unprivileged `IcmpSendEcho`.

## Install

```sh
daomai install tigr-icmp
```

Imports: `tigr_icmp` (codec, checksum, engine; no I/O), `tigr_icmp.net` (sockets), `tigr_icmp.winping`
(Windows ICMP helper API). Direct dependency: `tigr-net` v0.2.1 (the socket and Windows adapters; the codec
and engine import nothing). Verified targets: windows-x64 and linux-x64 (see Tests for what ran where).
macOS and Android: not built and untested (tigr-net has no layer for them yet).

## Quick start

```python
from tigr_icmp import echo_request, marshal, parse_message, ipv6_pseudo_header

wire = marshal(echo_request(1, 0x1234, 7, [1, 2, 3, 4]), []).data   # ICMPv4 echo request, list[int]
r = parse_message(1, wire)                                           # Parsed(msg, err)
print(r.err == "", r.msg.id, r.msg.seq)                              # True 4660 7
```

ICMPv6 needs the pseudo header for the checksum when you build the packet yourself
(`marshal(m, ipv6_pseudo_header(src16, dst16))`); with an empty `psh` the checksum field stays zero
and the kernel fills it in on raw and datagram ICMPv6 sockets (what the adapters do).

Ping and traceroute (native build; on Linux put the one-line `tigr_net_sys.tg` that selects the Linux layer
next to the program, see tigr-net):

```python
from tigr_icmp.net import ping, traceroute, format_addr, format_rtt

r = ping("127.0.0.1", 4, 1000, 2000, 56, 0)     # host, count, interval ms, timeout ms, payload bytes, ttl (0 = default)
print(r.stats.received, "of", r.stats.sent, "avg", format_rtt(r.stats.avg_us()))

t = traceroute("192.0.2.1", 30, 3, 1000, 32)    # host, max hops, probes per hop, timeout ms, payload
for h in t.hops:
    print(h.ttl, format_addr(h.addrs[0]), format_rtt(h.rtts_us[0]))
```

## API

| Layer | Calls |
| --- | --- |
| Checksum | `checksum(b, off, n)`, `checksum6(src, dst, msg)`, `ipv6_pseudo_header(src, dst)`, `verify4`, `verify6` |
| Messages | `Message` (`proto`, `mtype`, `code`, `checksum`, `body` = `BODY_*`, `id`, `seq`, `data`, `pointer`, `mtu`, `exts` ...), `echo_request`, `echo_reply`, `marshal(m, psh) -> Marshaled(data, err)`, `parse_message(proto, bytes) -> Parsed(msg, err)`, `body_len` |
| Bodies | echo, destination unreachable, time exceeded, parameter problem, packet too big, extended echo request and reply (RFC 8335), any other type as opaque bytes |
| Extensions | RFC 4884 structure, `mpls_ext` / `MplsLabel` (RFC 4950), interface information (RFC 5837), interface identification (RFC 8335), `raw_ext` |
| IP helpers | `ipv4_header_len`, `parse_quoted` (the original datagram an error quotes, IPv6 extension headers skipped), `same_addr` |
| Engine (sans-IO) | `Engine(proto, ident, kernel_ident)`: `request(target, ttl, timeout_ms, now_us, token, payload_len) -> Out`, `on_message(msg, from, ip_ttl, now_us) -> Event`, `expire(now_us)`, `next_deadline_us()`, `cancel(token)`; `Tracer`; `PingStats` (min / avg / max / mdev / loss) |
| Sockets (`tigr_icmp.net`) | `open_icmp(fam, MODE_RAW / MODE_DGRAM / MODE_AUTO, SockOpts) -> IcmpSocket` (`send`, `receive`), `ping`, `ping_ip`, `ping_with`, `traceroute`, `traceroute_ip`, `traceroute_with`, `format_addr`, `format_rtt` |
| Windows (`tigr_icmp.winping`) | `win_echo`, `win_ping`, `win_ping_ip`, `win_traceroute`, `win_traceroute_ip` |

Events (`EV_*`): `EV_REPLY`, `EV_TTL_EXCEEDED` (a router; `from_addr` is the hop), `EV_UNREACHABLE` (`code`),
`EV_TOO_BIG` (`value` = next hop MTU), `EV_PARAM_PROBLEM`, `EV_TIMEOUT`, `EV_NONE` (not ours). Every
event carries the caller's `token`, the responder, the round trip in microseconds and the IP TTL of the
reply when the socket exposes it. Bytes are `list[int]` (values 0..255); the adapters convert to the
`list[u8]` of tigr-net.

### Which socket

| Mode | Privilege | Sees |
| --- | --- | --- |
| `MODE_RAW` (`ip4:icmp`, `ip6:ipv6-icmp`) | root / `CAP_NET_RAW`; administrator on Windows | every ICMP message of the host, so routers' Time Exceeded and Destination Unreachable too: traceroute works. IPv4 raw sockets deliver the IP header (stripped; its TTL is reported) |
| `MODE_DGRAM` (Linux ping socket) | none, when `net.ipv4.ping_group_range` allows the group | echo replies only; the kernel rewrites the identifier (`kernel_ident`, replies are matched by sequence and address). A traceroute over it sees the destination but no router |
| `MODE_AUTO` | | datagram first, raw when refused (the order `surge-ping` uses) |
| `tigr_icmp.winping` | none | `IcmpSendEcho` / `Icmp6SendEcho2`: replies, Time Exceeded (`IP_TTL_EXPIRED_TRANSIT`), unreachable; blocking, millisecond resolution |

One `IcmpSocket` serves any number of targets: probes are keyed by (address, identifier, sequence) like
`surge-ping`'s `ReplyToken`, so a monitor can ping a whole LAN from one raw socket (the use of the router
project this module was written for).

## Design

* **Sans-IO first.** The codec and the engine never touch a socket or a clock: bytes in, bytes out, time a
  parameter (`now_us`). The same engine is driven by the blocking helpers, by a `Poller` loop (one
  `receive()` per readable event) or by a test script. Test equivalence is at the boundary: same wire
  bytes and same decisions as Go and Rust.
* **The codec is a literal port** of x/net/icmp including its odd corners (extension header found by the
  announced length and again at 128 bytes, the 128 byte minimum of the original datagram field when
  extensions follow, `marshal` writing MPLS class and type itself, the all-zero ICMPv6 checksum when no
  pseudo header is given, Go's error strings). 16,206 checks against 4,218 Go rows confirm it.
* **Better than the originals where Tigr differs.** No threads or async: `receive(timeout_ms)` is the only
  blocking call and the engine hands out the nearest deadline. Traceroute is a state machine (`Tracer`), not
  a callback loop. Error messages are matched to their probe by reading the quoted original datagram (IPv4
  or IPv6 with extension headers), which `x/net/icmp` leaves to the caller; late and foreign messages are
  ignored (`EV_NONE`) instead of failing a ping.
* **No hidden global state, no float:** round trips are integer microseconds (`tigr_net.now_us`), the
  standard deviation uses an integer square root. The code stays inside the subset the Linux back end
  compiles.
* **Checksum:** the 16 bit one's complement sum over the message (`checksum`), with the 40 byte IPv6 pseudo
  header for ICMPv6. `verify4` / `verify6` check received messages (the parser itself, like Go's, does not).

## Limits

* IPv6 raw sockets receive no IP header, so the hop limit of an ICMPv6 reply is not reported (-1).
  Hop limit and `IP_RECVERR` need `recvmsg`, which tigr-net does not expose yet.
* Over a datagram socket a traceroute cannot see routers (the kernel delivers their errors through the
  error queue, not as data); use `MODE_RAW`.
* Routers rate-limit ICMP errors (Linux: about one per second per peer after a burst of five, `icmp_ratelimit`),
  so `per_hop` probes in a burst may be answered only in part; the namespace tests turn the limit off in the
  router namespace.
* A reply is accepted only from the probed address (`same_addr`); multicast and broadcast pings and
  replies from another address of a multi-homed target are ignored.
* Windows: raw sockets need an administrator (not tested here: the shell used was not elevated; the
  refusal path is tested in tigr-net); `winping` blocks per probe, has millisecond resolution and cannot
  produce Time Exceeded on the loopback, so its TTL-exceeded mapping is verified by reading the IP_STATUS
  table, not by an observed answer.
* Not implemented: ICMP timestamp, address mask and router discovery messages are parsed as opaque
  bodies (`BODY_RAW`) like Go; MLD and neighbour discovery likewise; no IPv6 flow label or traffic class
  options; macOS and Android untested.

## Performance (DaoMai 0.2.4)

`tests/bench.tg`, native builds on the same machine:

| | windows-x64 | linux-x64 (WSL2) |
| --- | --- | --- |
| checksum, 1400 byte message | 666 MB/s | 430 MB/s |
| echo marshal + parse, 64 byte message | 160,000 per second | 219,000 per second |
| echo marshal + parse, 1.4 KB (ICMPv6) | 60 MB/s of message bytes | 19 MB/s |
| time exceeded with MPLS extension, parse | 168,000 per second (25 MB/s) | 290,000 per second (43 MB/s) |

Ping traffic is a few packets per second per host; a monitor pinging thousands of hosts per second
spends its time in the system calls, not in the codec.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 [-Daomai PATH] [-NoLinux] [-NetPath DIR]
```

The script installs tigr-net into a temporary folder (or uses `-NetPath`) and runs:

* `tests/test_codec.tg`: **16,206 checks**, under `daomai run` and as a linux-x64 build. 4,218 rows of
  `tests/vectors/codec.tsv` produced by running Go `golang.org/x/net/icmp` v0.65.0 (`tests/golden/gen.go`):
  every body type with and without MPLS / interface / raw extensions, each message truncated at every
  length, flipped bytes and 700 deterministic garbage messages. A row holds the input, Go's parsed
  summary (or its error string) and the bytes Go's `Marshal` produces for the parsed message; the
  Tigr result must equal all three (3,725 re-marshaled messages, 493 parse errors). 804 rows of
  `tests/vectors/pnet.tsv` produced by Rust `pnet_packet` 0.35 (`tests/golden/rust`): echo request and reply
  v4, echo request v6 with the pseudo header checksum, and 300 random messages' checksums for both
  families.
* `tests/test_engine.tg`: 88 checks of the engine on scripted messages (reply, foreign identifier,
  sequence and address ignored, shared socket, datagram mode, errors found through the quoted datagram,
  IPv6 extension headers, hop by hop traceroute, statistics).
* `tests/test_winping.tg`: 20 checks, native Windows build: ping 127.0.0.1 and ::1, 1400 byte payloads,
  traceroute to the loopback, host name `localhost`.
* `tests/run_netns.ps1` + `tests/test_netns.tg`: **55 checks over real sockets as root in WSL Debian**,
  three network namespaces (`tn-a` -- `tn-r` forwarding -- `tn-b`, IPv4 and IPv6, a 1280 byte MTU link; nothing
  leaves the machine): raw and datagram ICMP sockets, ping through the router (reply TTL 63), IPv6 ping,
  silent targets (100 percent loss), net unreachable from the router, IPv6 Packet Too Big with the MTU,
  IPv4 and IPv6 traceroute (hop addresses, TTL exceeded then reply), traceroute ending on unreachable and
  at the maximum TTL, four probes to two targets on one socket, a socket bound to an interface (`a0` works,
  `lo` cannot reach the router).

Regenerate the vectors with `tests/golden/regen.ps1` (needs `go`; the Rust part needs `cargo`).

## Origin

The message codec is a port of Go `golang.org/x/net/icmp` v0.65.0 (`message.go`, `messagebody.go`,
`echo.go`, `dstunreach.go`, `timeexceeded.go`, `paramprob.go`, `packettoobig.go`, `multipart.go`,
`extension.go`, `mpls.go`, `interface.go`), BSD-3-Clause, Copyright 2009 The Go Authors (`LICENSE-UPSTREAM`).
The engine's reply keying and shared-socket design follow Rust `surge-ping` 0.8.4 (MIT, Copyright (c) 2021
kolapapa, https://github.com/kolapapa/surge-ping): the design only, no code. `pnet_packet` 0.35 (MIT OR
Apache-2.0, https://github.com/libpnet/libpnet) is used as a second oracle for the checksum and echo
bytes. The Windows adapter calls the system `iphlpapi` ICMP helper API.

License: MIT or Apache-2.0 for the new code (`LICENSE-MIT`, `LICENSE-APACHE`); the ported parts keep the
BSD-3-Clause terms of `LICENSE-UPSTREAM`.
