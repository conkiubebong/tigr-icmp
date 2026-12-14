# Messages and checksums

The codec is a port of Go `golang.org/x/net/icmp`. It takes bytes and returns bytes: no socket, no
clock. Bytes are `list[int]` with values 0 to 255. The protocol argument is `PROTO_ICMP4` (1) or
`PROTO_ICMP6` (58).

## Build and parse

```tigr
from tigr_icmp import echo_request, marshal, parse_message, verify4, Message, Marshaled, Parsed, PROTO_ICMP4

def main() -> None:
    m: Message = echo_request(PROTO_ICMP4, 0x1234, 7, [1, 2, 3, 4])   # identifier, sequence, payload
    w: Marshaled = marshal(m, [])
    print(w.err == "", len(w.data), verify4(w.data, 0, len(w.data)))   # True 12 True
    r: Parsed = parse_message(PROTO_ICMP4, w.data)
    print(r.err == "", r.msg.id, r.msg.seq, r.msg.is_echo_request())   # True 4660 7 True
    bad: Parsed = parse_message(PROTO_ICMP4, [8, 0])
    print(bad.err)                                                    # message too short

main()
```

`marshal(m, psh) -> Marshaled(data, err)` and `parse_message(proto, bytes) -> Parsed(msg, err)`
report failures in `err`, with the text of Go's errors (`message too short`, `invalid protocol`,
`invalid extension`, `invalid body`); `""` is success. `parse_message` does not verify the
checksum: use `verify4` or `verify6`.

## Message fields

`Message(proto, mtype, code, body)` has `checksum` plus the fields its `body` uses:

| `body` | Fields | Built from |
|---|---|---|
| `BODY_ECHO` | `id`, `seq`, `data` | echo request and reply (`echo_request`, `echo_reply`) |
| `BODY_DEST_UNREACH` | `data` (the original datagram), `exts` | destination unreachable |
| `BODY_TIME_EXCEEDED` | `data`, `exts` | time exceeded |
| `BODY_PARAM_PROBLEM` | `pointer`, `data`, `exts` (ICMPv4 only) | parameter problem |
| `BODY_PACKET_TOO_BIG` | `mtu`, `data` | ICMPv6 packet too big |
| `BODY_EXT_ECHO_REQUEST` | `id`, `seq` (0 to 255), `local`, `exts` | extended echo request (RFC 8335) |
| `BODY_EXT_ECHO_REPLY` | `id`, `seq`, `state` (0 to 7), `active`, `has_v4`, `has_v6` | extended echo reply |
| `BODY_RAW` | `data` | any other type: the bytes after the 4 byte header |
| `BODY_NIL` | none | a message with no body |

Methods: `is_echo_request()`, `is_echo_reply()`, `is_time_exceeded()`, `is_dest_unreachable()`.
`body_len(m)` is the length of the marshaled body. Type and code constants are `ICMP4_*` and
`ICMP6_*`; `tigr_icmp` exports the common ones, `icmp` exports all of them.

## Checksums and ICMPv6

| Call | Gives |
|---|---|
| `checksum(b, off, n)` | the Internet checksum (RFC 1071) of `b[off:off+n]` |
| `checksum6(src, dst, msg)` | the ICMPv6 checksum; the checksum field of `msg` must hold 0 |
| `ipv6_pseudo_header(src, dst)` | the 40 byte pseudo header; empty if an address is not 16 bytes |
| `verify4(msg, off, n)`, `verify6(src, dst, msg)` | True when a received checksum is correct |

For ICMPv4 `marshal` always computes the checksum. For ICMPv6 it computes it when `psh` is the
pseudo header and leaves it zero when `psh` is empty; raw and datagram ICMPv6 sockets fill it in,
which is what the adapters rely on.

```tigr
from tigr_icmp import echo_request, marshal, ipv6_pseudo_header, verify6, Message, PROTO_ICMP6

def main() -> None:
    src: list[int] = [32, 1, 13, 184, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1]
    dst: list[int] = [32, 1, 13, 184, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2]
    m: Message = echo_request(PROTO_ICMP6, 1, 1, [9, 9])
    wire: list[int] = marshal(m, ipv6_pseudo_header(src, dst)).data
    print(verify6(src, dst, wire))                        # True
    zero: list[int] = marshal(m, []).data
    print(zero[2], zero[3])                               # 0 0

main()
```

## Extensions (RFC 4884)

Error messages and extended echo requests carry a list of `Ext` objects in `exts`.

| Kind | Fields | RFC |
|---|---|---|
| `EXT_MPLS` | `labels`: `MplsLabel(label, tc, s, ttl)`; build with `mpls_ext(labels)` | 4950 |
| `EXT_IFI` | `has_if`, `if_index`, `if_name`, `if_mtu`, `has_addr`, `addr`, `zone`; `sub` is a set of `IFI_*` bits | 5837 |
| `EXT_IDENT` | `ident_name`, `ident_index`, `afi`, `ident_addr`; `sub` is `IDENT_BY_*` | 8335 |
| `EXT_RAW` | `data`, the whole object with its header; build with `raw_ext(data)` | |

Destination unreachable, time exceeded and parameter problem accept MPLS, interface information
and raw objects. An extended echo request takes one interface identification object, or only raw ones.

```tigr
from tigr_icmp import Message, Parsed, MplsLabel, marshal, parse_message, mpls_ext, PROTO_ICMP4, ICMP4_TIME_EXCEEDED, BODY_TIME_EXCEEDED

def main() -> None:
    m: Message = Message(PROTO_ICMP4, ICMP4_TIME_EXCEEDED, 0, BODY_TIME_EXCEEDED)
    m.data = [69, 0, 0, 28, 0, 1, 0, 0, 1, 1, 0, 0, 10, 0, 0, 1, 10, 0, 0, 2]   # the quoted datagram
    m.exts = [mpls_ext([MplsLabel(16014, 4, True, 255)])]
    r: Parsed = parse_message(PROTO_ICMP4, marshal(m, []).data)
    print(r.err == "", len(r.msg.exts), r.msg.exts[0].labels[0].label)          # True 1 16014
    print(len(r.msg.data))                                                      # 128

main()
```

The original datagram field is padded to at least 128 bytes when extensions follow, so `data` comes
back longer than it went in.
