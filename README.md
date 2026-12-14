# tigr-icmp

ICMPv4 and ICMPv6 for Tigr: a sans-IO message codec (a port of Go `golang.org/x/net/icmp`), the
Internet checksum, a ping and traceroute engine, and adapters that run it over `tigr-net` raw and
datagram sockets or over the unprivileged Windows `IcmpSendEcho` API. Tested on Windows x64 and
Linux x64 ([which part where](icmp/docs/platforms.md)).

## Install

```sh
daomai install tigr-net
daomai install tigr-icmp
```

`tigr-net` is needed by the adapters only. If the second command finds no release, see
[Getting started](icmp/docs/getting-started.md).

## Quick start

```tigr
from tigr_icmp import echo_request, marshal, parse_message, Parsed, PROTO_ICMP4

def main() -> None:
    wire: list[int] = marshal(echo_request(PROTO_ICMP4, 0x1234, 7, [1, 2, 3, 4]), []).data
    r: Parsed = parse_message(PROTO_ICMP4, wire)
    print(r.err == "", r.msg.id, r.msg.seq)     # True 4660 7

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `tigr_icmp` | checksum, messages, extensions | [Messages and checksums](icmp/docs/codec.md) |
| `tigr_icmp.engine` | ping and traceroute engine without I/O | [Engine](icmp/docs/engine.md) |
| `tigr_icmp.net` | ping and traceroute over sockets | [Sockets](icmp/docs/sockets.md) |
| `tigr_icmp.winping` | ping and traceroute on Windows without privileges | [Windows](icmp/docs/windows.md) |
| `icmp` | the portable part under the main name (not in the v0.1.0 tag; comes with the next release) | [Getting started](icmp/docs/getting-started.md) |

Full index: [icmp/docs/README.md](icmp/docs/README.md). Licence: MIT or Apache-2.0
([LICENSE-MIT](icmp/LICENSE-MIT), [LICENSE-APACHE](icmp/LICENSE-APACHE)); the ported codec keeps the
BSD-3-Clause terms of [LICENSE-UPSTREAM](icmp/LICENSE-UPSTREAM).
