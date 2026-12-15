# Platforms and limits

## Tested

| Part | windows-x64 | linux-x64 (WSL Debian) |
|---|---|---|
| Codec and engine | `daomai run` | native build |
| `tigr_icmp.winping` | native build, loopback only | not applicable |
| `tigr_icmp.net` | not tested | native build, as root in network namespaces |

The `verified_targets` list in `update.json` is filled by a release. macOS and Android are not built
and untested (`tigr_net` has no layer for them).

## Not tested

- Raw sockets on Windows: they need an administrator, and the tests run without.
- `ping` and `traceroute` of `tigr_icmp.net` on Windows.
- Windows time exceeded, unreachable and packet too big answers (see [Windows](windows.md)).

## Limits

- IPv6 raw sockets deliver no IP header, so the hop limit of an ICMPv6 reply is not reported (-1).
  Datagram sockets report none either. Reading it needs `recvmsg`, which `tigr_net` does not expose.
- A traceroute over a datagram socket cannot see routers: the kernel delivers their errors through
  the error queue, not as data.
- Routers rate limit ICMP errors (Linux: `icmp_ratelimit`), so with several probes per hop only
  some may be answered.
- A reply is accepted only from the probed address: multicast and broadcast pings and replies from
  another address of a multi-homed target are ignored.
- Not implemented: ICMP timestamp, address mask and router discovery messages parse as opaque
  bodies (`BODY_RAW`), as in Go; MLD and neighbour discovery likewise. No IPv6 flow label or traffic
  class options.
