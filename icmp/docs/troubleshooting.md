# Troubleshooting

## Error values

| Where | Value | Meaning |
|---|---|---|
| `marshal`, `parse_message` | `err` string | `""` is success; else `message too short`, `invalid protocol`, `invalid extension`, `invalid body` |
| `ping`, `traceroute`, `open_icmp`, `send` | negative `int` | a `tigr_net` error; `err_name(err)` names it |

## Common cases

| Symptom | Cause and fix |
|---|---|
| `ACCESS` when opening a socket | raw sockets need root or `CAP_NET_RAW` (administrator on Windows). On Linux use `MODE_DGRAM` with `net.ipv4.ping_group_range`; on Windows use [`winping`](windows.md) |
| `traceroute` fails but `ping` works | `traceroute` needs a raw socket; `ping` can use a datagram socket |
| Traceroute shows only the last hop | the socket is a datagram socket; use `MODE_RAW` |
| Some probes of a hop are missing | the router's ICMP rate limit; use fewer probes per hop or a longer interval |
| Sockets or `extern` errors under `daomai run` | the adapters need `daomai build` |
| A Linux build fails on Winsock calls | the `tigr_net_sys.tg` file is missing, see [Sockets](sockets.md) |
| `Engine` cannot be imported from `tigr_icmp` | import it from `tigr_icmp.engine` or `icmp` |
| `ip_ttl` is -1 | IPv6 replies and datagram sockets do not report it |
| ICMPv6 checksum is zero | `marshal` got an empty pseudo header, see [Messages](codec.md) |
