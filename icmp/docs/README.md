# tigr-icmp documentation

ICMPv4 and ICMPv6 for Tigr: a message codec, the Internet checksum, a ping and traceroute engine,
and two adapters that do the I/O.

| Page | Read it to |
|---|---|
| [Getting started](getting-started.md) | install, pick an import, run a first program |
| [Messages and checksums](codec.md) | build, send and parse ICMP messages and extensions |
| [Engine](engine.md) | match replies and errors to probes with your own I/O or in tests |
| [Sockets](sockets.md) | ping and traceroute over raw and datagram sockets |
| [Windows without privileges](windows.md) | ping and traceroute through `IcmpSendEcho` |
| [Platforms and limits](platforms.md) | what was tested where, what is not provided |
| [Troubleshooting](troubleshooting.md) | error codes and common surprises |
| [Development](development.md) | design, tests, performance, origin |

[Module map](../MODULE_MAP.md)
