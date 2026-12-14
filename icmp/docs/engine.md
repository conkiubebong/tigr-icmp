# Engine

`tigr_icmp.engine` builds echo requests and decides what each received ICMP message means. It has no
socket and no clock: you pass the bytes, and the time in microseconds (`now_us`). The
[socket adapter](sockets.md) drives it, and so can your own event loop or a test.

Addresses are lists of octets: 4 for IPv4, 16 for IPv6.

## Engine

`Engine(proto, ident, kernel_ident)` holds the outstanding probes of one socket. `ident` is the
16 bit identifier of every request. Set `kernel_ident` for an unprivileged datagram socket, where
the kernel rewrites the identifier: replies are then matched by address and sequence only.

| Method | Does |
|---|---|
| `request(target, ttl, timeout_ms, now_us, token, payload_len) -> Out` | builds the next echo request and remembers it. `Out` has `target`, `ttl` (0 = socket default), `data`, `token` |
| `on_message(msg, from_addr, ip_ttl, now_us) -> Event` | one received ICMP message, IP header removed. `EV_NONE` when it answers no probe |
| `expire(now_us) -> list[Event]` | removes overdue probes and returns their `EV_TIMEOUT` events |
| `next_deadline_us()` | the earliest deadline, -1 when none |
| `cancel(token)` | forgets the probes of a token |
| `outstanding()` | number of probes waiting |

An `Event` has `kind`, `token` (your value from `request`), `from_addr` (the target, or a router),
`rtt_us`, `code`, `value`, `ip_ttl` (-1 when unknown), `size`, `seq` and `target`.

| `kind` | Meaning |
|---|---|
| `EV_REPLY` | echo reply from the target |
| `EV_TTL_EXCEEDED` | a router dropped the probe; `from_addr` is that hop |
| `EV_UNREACHABLE` | destination unreachable; `code` |
| `EV_TOO_BIG` | ICMPv6 packet too big; `value` is the next hop MTU |
| `EV_PARAM_PROBLEM` | parameter problem; `value` is the pointer |
| `EV_TIMEOUT` | the deadline passed |
| `EV_NONE` | not for this engine: another program's message, a late duplicate, or unparseable bytes |

Errors are matched to their probe by reading the original datagram they quote, including IPv6
extension headers. A reply is accepted only from the probed address (an IPv4-mapped IPv6 address
equals its IPv4 form), so answers to multicast or broadcast pings are ignored.

```tigr
from tigr_icmp.engine import Engine, Event, Out, EV_REPLY, EV_TIMEOUT
from tigr_icmp import echo_reply, marshal, PROTO_ICMP4

def main() -> None:
    e: Engine = Engine(PROTO_ICMP4, 0x4242, False)
    target: list[int] = [192, 0, 2, 1]
    out: Out = e.request(target, 0, 1000, 0, 5, 8)        # timeout 1000 ms, sent at time 0, token 5
    # Here your code sends out.data. This answer stands in for the network.
    answer: list[int] = marshal(echo_reply(PROTO_ICMP4, 0x4242, 0, [0, 1, 2, 3, 4, 5, 6, 7]), []).data
    ev: Event = e.on_message(answer, target, 60, 2500)
    print(ev.kind == EV_REPLY, ev.token, ev.rtt_us, ev.ip_ttl)   # True 5 2500 60
    e.request(target, 0, 1000, 3000, 6, 8)
    late: list[Event] = e.expire(2000000)
    print(len(late), late[0].kind == EV_TIMEOUT, late[0].token)  # 1 True 6

main()
```

## Tracer

`Tracer(engine, target, first_ttl, max_ttl, per_hop, timeout_ms, payload_len)` is a hop by hop
traceroute with echo probes, as a state machine:

1. `begin(now_us)` returns the packets of the first hop.
2. Give every event from `engine.on_message` and `engine.expire` to `feed(event)`.
3. When `hop_done()`, `advance(now_us)` records the hop and returns the packets of the next one.
4. Stop when `finished`. `hops` holds the result.

The trace ends when the target answers, when a destination unreachable, packet too big or parameter
problem arrives (`reached` is then true), or at `max_ttl`. `unreachable_code` is -1 unless the
destination was reported unreachable. Each `Hop` has `ttl` and, per probe, `addrs`, `rtts_us`
(-1 after a timeout), `kinds` and `codes`. The tracer numbers probes `ttl * 1000 + index`, so do
not mix its tokens with your own on the same engine.

```tigr
from tigr_icmp.engine import Engine, Event, Out, Tracer, EV_TIMEOUT
from tigr_icmp import PROTO_ICMP4

def main() -> None:
    e: Engine = Engine(PROTO_ICMP4, 1, False)
    t: Tracer = Tracer(e, [192, 0, 2, 1], 1, 3, 1, 100, 8)
    now: int = 0
    outs: list[Out] = t.begin(now)
    while not t.finished:
        now += 200000                  # nobody answers: every probe times out
        for ev in e.expire(now):
            t.feed(ev)
        if t.hop_done():
            outs = t.advance(now)
    print(len(t.hops), t.reached, t.hops[0].kinds[0] == EV_TIMEOUT)   # 3 False True

main()
```

## Results and statistics

`PingStats` counts with `add_sent()` and `add_reply(rtt_us)` and reports `loss_percent()`,
`min_us()`, `avg_us()`, `max_us()` and `mdev_us()` (standard deviation, integer square root). The
time values are -1 when there was no reply. `PingResult` (`err`, `stats`, `replies`, `others`,
`raw`) and `TraceResult` (`err`, `hops`, `reached`, `unreachable_code`, `raw`) are what the
adapters return.
