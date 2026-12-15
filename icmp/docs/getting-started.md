# Getting started

## Install

```sh
daomai install tigr_net
daomai install tigr_icmp
```

`tigr_net` (v0.2.1) is needed by the two adapters only. The codec and the engine import nothing
outside this module.

If `daomai install tigr_icmp` answers `update.json has no valid latest release asset`, no release is
published yet: clone the repository and add `--path <clone>` to `daomai run` or `daomai build`.

## Pick an import

| Import | Contents | Needs | Runs under |
|---|---|---|---|
| `tigr_icmp` | checksum, messages, extensions | nothing | `daomai run`, native builds |
| `tigr_icmp.engine` | [engine](engine.md), traceroute state machine, statistics | nothing | `daomai run`, native builds |
| `tigr_icmp.ip` | `ipv4_header_len`, `parse_quoted`, `Quoted`, `same_addr` | nothing | `daomai run`, native builds |
| `icmp` | all of the three rows above (not in the v0.1.0 tag; comes with the next release) | nothing | `daomai run`, native builds |
| `tigr_icmp.net` | [sockets](sockets.md) | `tigr_net` | native builds |
| `tigr_icmp.winping` | [Windows ICMP helper API](windows.md) | `tigr_net` | native Windows builds |

`tigr_icmp` itself does not re-export the engine or the IP helpers: import those from
`tigr_icmp.engine` and `tigr_icmp.ip`, or use `icmp`.

## First program

This pings the local machine on Windows, without administrator rights.

```tigr
from tigr_icmp.winping import win_ping
from tigr_icmp.engine import PingResult

def main() -> None:
    r: PingResult = win_ping("127.0.0.1", 3, 100, 1000, 32, 0)   # host, count, interval ms, timeout ms, payload bytes, ttl
    print(r.err, r.stats.sent, r.stats.received)                  # 0 3 3

main()
```

```sh
daomai build app.tg -o app.exe
```

Sockets and FFI need a native build; `daomai run` has no FFI. On Linux use
[`tigr_icmp.net`](sockets.md).
