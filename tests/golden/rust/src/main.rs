// Second oracle for tigr_icmp: Rust pnet_packet 0.35 (MIT OR Apache-2.0).
// Prints rows for tests/vectors/pnet.tsv:
//   E4  <id> <seq> <payload-hex>            full ICMPv4 echo request built by pnet (checksum included)
//   R4  <id> <seq> <payload-hex>            echo reply
//   E6  <src> <dst> <id> <seq> <payload-hex> ICMPv6 echo request with the pseudo header checksum
//   C4  <message-hex, checksum field zero> <checksum>   pnet::icmp::checksum of an arbitrary message
//   C6  <src> <dst> <message-hex> <checksum>            pnet::icmpv6::checksum
use pnet_packet::icmp::echo_reply::MutableEchoReplyPacket;
use pnet_packet::icmp::echo_request::MutableEchoRequestPacket;
use pnet_packet::icmp::{checksum as csum4, IcmpPacket, IcmpTypes};
use pnet_packet::icmpv6::echo_request::MutableEchoRequestPacket as Echo6;
use pnet_packet::icmpv6::{checksum as csum6, Icmpv6Packet, Icmpv6Types};
use std::net::Ipv6Addr;

fn hex(b: &[u8]) -> String {
    if b.is_empty() {
        return ".".to_string();
    }
    b.iter().map(|x| format!("{:02x}", x)).collect()
}

struct Lcg(u64);
impl Lcg {
    fn next(&mut self) -> u64 {
        self.0 = self.0.wrapping_mul(6364136223846793005).wrapping_add(1442695040888963407);
        self.0 >> 33
    }
    fn bytes(&mut self, n: usize) -> Vec<u8> {
        (0..n).map(|_| self.next() as u8).collect()
    }
}

fn main() {
    let mut rng = Lcg(20261212);
    let lens = [0usize, 1, 2, 3, 4, 7, 8, 55, 56, 57, 64, 99, 100, 255, 256, 513, 1000];
    for &n in lens.iter() {
        for k in 0..4u16 {
            let id = (rng.next() & 0xffff) as u16 ^ k;
            let seq = (rng.next() & 0xffff) as u16;
            let payload = rng.bytes(n);
            // echo request v4
            let mut buf = vec![0u8; 8 + n];
            {
                let mut p = MutableEchoRequestPacket::new(&mut buf).unwrap();
                p.set_icmp_type(IcmpTypes::EchoRequest);
                p.set_icmp_code(pnet_packet::icmp::IcmpCode::new(0));
                p.set_identifier(id);
                p.set_sequence_number(seq);
                p.set_payload(&payload);
            }
            let c = csum4(&IcmpPacket::new(&buf).unwrap());
            buf[2] = (c >> 8) as u8;
            buf[3] = c as u8;
            println!("E4\t{}\t{}\t{}\t{}", id, seq, hex(&payload), hex(&buf));
            // echo reply v4
            let mut rb = vec![0u8; 8 + n];
            {
                let mut p = MutableEchoReplyPacket::new(&mut rb).unwrap();
                p.set_icmp_type(IcmpTypes::EchoReply);
                p.set_icmp_code(pnet_packet::icmp::IcmpCode::new(0));
                p.set_identifier(id);
                p.set_sequence_number(seq);
                p.set_payload(&payload);
            }
            let c = csum4(&IcmpPacket::new(&rb).unwrap());
            rb[2] = (c >> 8) as u8;
            rb[3] = c as u8;
            println!("R4\t{}\t{}\t{}\t{}", id, seq, hex(&payload), hex(&rb));
            // echo request v6
            let src = Ipv6Addr::new(0x2001, 0xdb8, 0, 0, 0, 0, 0, (rng.next() & 0xffff) as u16);
            let dst = Ipv6Addr::new(0xfe80, 0, 0, 0, 0x1234, 0x5678, 0x9abc, (rng.next() & 0xffff) as u16);
            let mut b6 = vec![0u8; 8 + n];
            {
                let mut p = Echo6::new(&mut b6).unwrap();
                p.set_icmpv6_type(Icmpv6Types::EchoRequest);
                p.set_icmpv6_code(pnet_packet::icmpv6::Icmpv6Code::new(0));
                p.set_identifier(id);
                p.set_sequence_number(seq);
                p.set_payload(&payload);
            }
            let c = csum6(&Icmpv6Packet::new(&b6).unwrap(), &src, &dst);
            b6[2] = (c >> 8) as u8;
            b6[3] = c as u8;
            println!("E6\t{}\t{}\t{}\t{}\t{}\t{}", src, dst, id, seq, hex(&payload), hex(&b6));
        }
    }
    // arbitrary messages: the checksum of random bytes (type/code/body), both families
    for i in 0..300usize {
        let n = 4 + (rng.next() as usize % 200);
        let mut m = rng.bytes(n);
        m[2] = 0;
        m[3] = 0;
        let c = csum4(&IcmpPacket::new(&m).unwrap());
        println!("C4\t{}\t{}", hex(&m), c);
        let src = Ipv6Addr::new(0x2001, 0xdb8, 0, (i as u16), 0, 0, 0, 1);
        let dst = Ipv6Addr::new(0x2001, 0xdb8, 0, 0, 0, 0, 0, (i as u16) | 0x8000);
        let c6 = csum6(&Icmpv6Packet::new(&m).unwrap(), &src, &dst);
        println!("C6\t{}\t{}\t{}\t{}", src, dst, hex(&m), c6);
    }
}
