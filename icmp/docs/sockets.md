# Sockets

`tigr_icmp.net` runs the [engine](engine.md) over `tigr-net` sockets. It needs a native build.

## Linux: choose the system layer

`tigr-net` defaults to Windows. For Linux, put a file named `tigr_net_sys.tg` next to your program
with this line, then build with `--target=linux`:

```
from tigr_net.linux.sys import *
```

## Which socket

| Mode | Privilege | Sees |
|---|---|---|
| `MODE_RAW` | root or `CAP_NET_RAW` (Linux); administrator (Windows) | every ICMP message of the host, so routers' errors too: traceroute works. A raw IPv4 socket delivers the IP header, which is stripped and its TTL reported |
| `MODE_DGRAM` | none on Linux when `net.ipv4.ping_group_range` allows your group | echo replies only; the kernel owns the identifier. A traceroute sees the destination but no router |
| `MODE_AUTO` | | datagram first, raw when that is refused |

Windows has no unprivileged ICMP socket: without administrator rights use
[`tigr_icmp.winping`](windows.md).

## Ping and traceroute

| Call | Socket |
|---|---|
| `ping(host, count, interval_ms, timeout_ms, payload_len, ttl)`, `ping_ip(ip, ...)` | opens `MODE_AUTO`, closes it afterwards |
| `ping_with(sock, ip, count, interval_ms, timeout_ms, payload_len, ttl)` | yours |
| `traceroute(host, max_hops, per_hop, timeout_ms, payload_len)`, `traceroute_ip(ip, ...)` | opens `MODE_RAW` |
| `traceroute_with(sock, ip, max_hops, per_hop, timeout_ms, payload_len)` | yours |

`ttl` 0 keeps the socket default. `ping` and `traceroute` resolve the name with the system resolver
and use the first address. The calls block until done. `format_addr(octets)` gives the text of an
address (`""` for none) and `format_rtt(us)` gives `"1.234 ms"` (`"*"` for -1).

Check `err` first: it is 0, or a negative `tigr-net` error (`err_name(err)` names it).

```tigr
from tigr_net import err_name
from tigr_icmp.net import ping, traceroute, format_addr, format_rtt
from tigr_icmp.engine import PingResult, TraceResult

def main() -> None:
    r: PingResult = ping("127.0.0.1", 3, 100, 1000, 56, 0)
    if r.err < 0:
        print("ping failed: " + err_name(r.err))
        return
    print(r.stats.received, "of", r.stats.sent, "avg", format_rtt(r.stats.avg_us()))
    t: TraceResult = traceroute("127.0.0.1", 5, 1, 1000, 32)     # needs a raw socket
    if t.err < 0:
        print("traceroute failed: " + err_name(t.err))
        return
    for h in t.hops:
        print(h.ttl, format_addr(h.addrs[0]), format_rtt(h.rtts_us[0]))

main()
```

## Many targets on one socket

`open_icmp(fam, mode, opts)` returns an `IcmpSocket` for IPv4 (`fam` 4) or IPv6 (6). `opts` is a
`tigr-net` `SockOpts`, for example to bind a `device`. Probes are told apart by address, identifier
and sequence, so one socket serves any number of targets.

| Member | Meaning |
|---|---|
| `err`, `raw`, `fam` | 0 when usable; the kind of socket |
| `engine` | its `Engine`: build packets with `engine.request` |
| `send(out)` | sends an `Out`, setting the TTL when it changes; length or negative error |
| `receive(timeout_ms)` | waits for one datagram and returns its `Event`; on timeout `EV_NONE` with `last_err` set |
| `close()` | |

```tigr
from tigr_net import SockOpts, parse_ip, now_us, err_name
from tigr_icmp.net import open_icmp, IcmpSocket, MODE_AUTO
from tigr_icmp.engine import Event, EV_REPLY

def main() -> None:
    s: IcmpSocket = open_icmp(4, MODE_AUTO, SockOpts())
    if s.err != 0:
        print("no ICMP socket: " + err_name(s.err))
        return
    targets: list[str] = ["127.0.0.1", "127.0.0.2"]
    token: int = 0
    while token < len(targets):
        s.send(s.engine.request(parse_ip(targets[token]).octets(), 0, 1000, now_us(), token, 24))
        token += 1
    while s.engine.outstanding() > 0:
        ev: Event = s.receive(100)
        if ev.kind == EV_REPLY:
            print(targets[ev.token] + " answered")
        for late in s.engine.expire(now_us()):
            print(targets[late.token] + " timed out")
    s.close()

main()
```

With your own readiness loop, call `receive` once per readable event and `expire` when
`engine.next_deadline_us()` passes.
