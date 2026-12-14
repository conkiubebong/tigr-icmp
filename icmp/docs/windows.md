# Windows without privileges

Raw sockets need an administrator on Windows. `tigr_icmp.winping` uses the system ICMP helper API
(`iphlpapi`: `IcmpSendEcho` for IPv4, `Icmp6SendEcho2` for IPv6) and needs none. It runs in native
Windows builds only.

| Call | Gives |
|---|---|
| `win_echo(ip, ttl, timeout_ms, payload_len) -> WinReply` | one echo; `ttl` 0 means 128 |
| `win_ping(host, count, interval_ms, timeout_ms, payload_len, ttl)`, `win_ping_ip(ip, ...)` | `PingResult` |
| `win_traceroute(host, max_hops, per_hop, timeout_ms, payload_len)`, `win_traceroute_ip(ip, ...)` | `TraceResult` |

`WinReply` has `kind` (an `EV_*` value of the [engine](engine.md)), `err`, `from_addr`, `rtt_us`,
`status` (the Windows `IP_STATUS`), `ip_ttl` (IPv4 replies only, else -1) and `code`. A payload
above 65000 bytes, or below 0, is refused with `err` < 0.

```tigr
from tigr_net import parse_ip
from tigr_icmp.winping import win_echo, win_traceroute, WinReply
from tigr_icmp.engine import TraceResult, EV_REPLY

def main() -> None:
    w: WinReply = win_echo(parse_ip("127.0.0.1"), 0, 1000, 32)
    print(w.kind == EV_REPLY, w.status, w.ip_ttl)                 # True 0 128
    t: TraceResult = win_traceroute("127.0.0.1", 5, 2, 1000, 32)
    print(t.err, t.reached, len(t.hops))                          # 0 True 1

main()
```

## Behaviour to know

- Every call blocks until the answer or the timeout, one probe at a time.
- Round trips have millisecond resolution, reported in microseconds as multiples of 1000, so a
  fast reply can read 0.
- The routers' time exceeded answers come back through the API as `EV_TTL_EXCEEDED`. The tests reach
  only the loopback, so this mapping and the unreachable and packet too big mappings come from the
  `IP_STATUS` table and have not been observed.
- A destination unreachable ends `win_traceroute`; other error answers do not.
- Each `win_echo` call allocates 512 bytes for `WSAStartup` that are never freed. A long running
  monitor grows by that much per probe.
