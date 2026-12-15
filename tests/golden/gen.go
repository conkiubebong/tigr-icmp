// Golden vectors for tigr_icmp from golang.org/x/net/icmp (BSD-3-Clause, v0.65.0).
//
// Every row is   proto <TAB> input-hex <TAB> summary <TAB> remarshal
//
//	proto     4 (ICMPv4), 6 (ICMPv6 with the pseudo header of 2001:db8::1 -> 2001:db8::2)
//	input     bytes handed to icmp.ParseMessage
//	summary   canonical text of the parsed message, or "ERR <go error>"
//	remarshal hex of Message.Marshal() of the parsed message, "ERR" when Marshal fails, "-" when
//	          there is nothing to marshal (parse error) or Marshal panics
//
// Rows come from messages built here (every body type, with and without extensions), every
// truncation of them, flipped bytes and deterministic garbage.
//
// Run: go run gen.go > ../vectors/codec.tsv   (see regen.ps1)
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strings"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

var (
	src6 = net.ParseIP("2001:db8::1")
	dst6 = net.ParseIP("2001:db8::2")
	out  *bufio.Writer
)

func hx(b []byte) string {
	if len(b) == 0 {
		return "."
	}
	return hex.EncodeToString(b)
}

func extText(e icmp.Extension) string {
	switch x := e.(type) {
	case *icmp.MPLSLabelStack:
		var ls []string
		for _, l := range x.Labels {
			s := 0
			if l.S {
				s = 1
			}
			ls = append(ls, fmt.Sprintf("%d/%d/%d/%d", l.Label, l.TC, s, l.TTL))
		}
		return fmt.Sprintf("mpls(%d,%d,[%s])", x.Class, x.Type, strings.Join(ls, " "))
	case *icmp.InterfaceInfo:
		idx, name, mtu, addr := "-", "-", "-", "-"
		if x.Interface != nil {
			idx = fmt.Sprint(x.Interface.Index)
			name = hx([]byte(x.Interface.Name))
			mtu = fmt.Sprint(x.Interface.MTU)
		}
		if x.Addr != nil {
			addr = fmt.Sprintf("%s|%s", x.Addr.IP.String(), hx([]byte(x.Addr.Zone)))
		}
		return fmt.Sprintf("ifi(%d,%d,idx=%s,name=%s,mtu=%s,addr=%s)", x.Class, x.Type, idx, name, mtu, addr)
	case *icmp.InterfaceIdent:
		return fmt.Sprintf("ident(%d,%d,name=%s,idx=%d,afi=%d,addr=%s)", x.Class, x.Type, hx([]byte(x.Name)), x.Index, x.AFI, hx(x.Addr))
	case *icmp.RawExtension:
		return "raw(" + hx(x.Data) + ")"
	}
	return "?"
}

func exts(es []icmp.Extension) string {
	var s []string
	for _, e := range es {
		s = append(s, extText(e))
	}
	return "[" + strings.Join(s, ";") + "]"
}

func bodyText(b icmp.MessageBody) string {
	switch x := b.(type) {
	case nil:
		return "NIL"
	case *icmp.Echo:
		return fmt.Sprintf("ECHO id=%d seq=%d d=%s", x.ID, x.Seq, hx(x.Data))
	case *icmp.DstUnreach:
		return fmt.Sprintf("DU d=%s x=%s", hx(x.Data), exts(x.Extensions))
	case *icmp.TimeExceeded:
		return fmt.Sprintf("TE d=%s x=%s", hx(x.Data), exts(x.Extensions))
	case *icmp.ParamProb:
		return fmt.Sprintf("PP ptr=%d d=%s x=%s", x.Pointer, hx(x.Data), exts(x.Extensions))
	case *icmp.PacketTooBig:
		return fmt.Sprintf("PTB mtu=%d d=%s", x.MTU, hx(x.Data))
	case *icmp.ExtendedEchoRequest:
		return fmt.Sprintf("EER id=%d seq=%d local=%v x=%s", x.ID, x.Seq, x.Local, exts(x.Extensions))
	case *icmp.ExtendedEchoReply:
		return fmt.Sprintf("EEP id=%d seq=%d state=%d active=%v v4=%v v6=%v", x.ID, x.Seq, x.State, x.Active, x.IPv4, x.IPv6)
	case *icmp.RawBody:
		return "RAW d=" + hx(x.Data)
	}
	return "?"
}

func typeNum(t icmp.Type) int {
	switch x := t.(type) {
	case ipv4.ICMPType:
		return int(x)
	case ipv6.ICMPType:
		return int(x)
	}
	return -1
}

func summary(m *icmp.Message) string {
	return fmt.Sprintf("T=%d C=%d S=%d %s", typeNum(m.Type), m.Code, m.Checksum, bodyText(m.Body))
}

func marshal(m *icmp.Message, proto int) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = "-"
		}
	}()
	var psh []byte
	if proto == 6 {
		psh = icmp.IPv6PseudoHeader(src6, dst6)
	}
	b, err := m.Marshal(psh)
	if err != nil {
		return "ERR"
	}
	return hx(b)
}

func row(proto int, in []byte) {
	p := 1
	if proto == 6 {
		p = 58
	}
	m, err := icmp.ParseMessage(p, in)
	if err != nil {
		fmt.Fprintf(out, "%d\t%s\tERR %s\t-\n", proto, hx(in), err)
		return
	}
	fmt.Fprintf(out, "%d\t%s\t%s\t%s\n", proto, hx(in), summary(m), marshal(m, proto))
}

// emit marshals m (ICMPv4 or ICMPv6 by its type) and writes it, its truncations and mutations.
func emit(m *icmp.Message, rng *rand.Rand, mutate bool) {
	proto := 4
	if m.Type.Protocol() == 58 {
		proto = 6
	}
	var psh []byte
	if proto == 6 {
		psh = icmp.IPv6PseudoHeader(src6, dst6)
	}
	b, err := m.Marshal(psh)
	if err != nil {
		fmt.Fprintf(out, "# marshal error %v for %s\n", err, summary(m))
		return
	}
	// what Go itself produced: record the construction as a row of its own
	row(proto, b)
	if !mutate {
		return
	}
	for n := 0; n < len(b) && n < 140; n++ {
		row(proto, b[:n])
	}
	for k := 0; k < 6 && len(b) > 0; k++ {
		c := append([]byte(nil), b...)
		c[rng.Intn(len(c))] ^= byte(1 + rng.Intn(255))
		row(proto, c)
	}
}

func data(n int, seed byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7) + seed
	}
	return b
}

// an IPv4 header plus 8 bytes of UDP, like the original datagram of a real error message
func quoted4(n int) []byte {
	h := []byte{0x45, 0, 0, 0x1c, 0x12, 0x34, 0, 0, 1, 17, 0, 0, 10, 0, 0, 1, 192, 0, 2, 9, 0x30, 0x39, 0x82, 0x9a, 0, 8, 0, 0}
	for len(h) < n {
		h = append(h, byte(len(h)))
	}
	return h
}

func main() {
	out = bufio.NewWriter(os.Stdout)
	defer out.Flush()
	rng := rand.New(rand.NewSource(20261212))
	fmt.Fprintln(out, "# generated by tests/golden/gen.go from golang.org/x/net/icmp v0.65.0; proto, input hex, Go summary, Go remarshal")

	mpls1 := &icmp.MPLSLabelStack{Class: 1, Type: 1, Labels: []icmp.MPLSLabel{{Label: 16014, TC: 0x4, S: true, TTL: 255}}}
	mpls3 := &icmp.MPLSLabelStack{Class: 1, Type: 1, Labels: []icmp.MPLSLabel{{Label: 1048575, TC: 7, S: false, TTL: 1}, {Label: 0, TC: 0, S: false, TTL: 0}, {Label: 24000, TC: 3, S: true, TTL: 64}}}
	ifiFull := &icmp.InterfaceInfo{Class: 2, Type: 0x0f, Interface: &net.Interface{Index: 15, Name: "en101", MTU: 8192}, Addr: &net.IPAddr{IP: net.ParseIP("203.0.113.9")}}
	ifiIdx := &icmp.InterfaceInfo{Class: 2, Type: 0x08, Interface: &net.Interface{Index: 7}}
	ifiName := &icmp.InterfaceInfo{Class: 2, Type: 0x0a, Interface: &net.Interface{Index: 3, Name: "eth0"}}
	ifi6 := &icmp.InterfaceInfo{Class: 2, Type: 0x0f, Interface: &net.Interface{Index: 15, Name: "en101", MTU: 8192}, Addr: &net.IPAddr{IP: net.ParseIP("2001:db8::7")}}
	rawExt := &icmp.RawExtension{Data: []byte{0, 8, 9, 1, 1, 2, 3, 4}}
	extSets4 := [][]icmp.Extension{nil, {mpls1}, {mpls3}, {ifiFull}, {ifiIdx, ifiName}, {mpls1, ifiFull}, {rawExt}, {mpls1, rawExt}}
	extSets6 := [][]icmp.Extension{nil, {mpls1}, {ifi6}, {mpls3, ifi6}}

	// echo
	for _, ln := range []int{0, 1, 2, 3, 8, 55, 56, 57, 64, 513} {
		for _, id := range []int{0, 1, 0x1234, 0xffff} {
			emit(&icmp.Message{Type: ipv4.ICMPTypeEcho, Code: 0, Body: &icmp.Echo{ID: id, Seq: id ^ 0x55aa, Data: data(ln, 1)}}, rng, ln <= 8)
			emit(&icmp.Message{Type: ipv4.ICMPTypeEchoReply, Code: 0, Body: &icmp.Echo{ID: id, Seq: 7, Data: data(ln, 2)}}, rng, false)
			emit(&icmp.Message{Type: ipv6.ICMPTypeEchoRequest, Code: 0, Body: &icmp.Echo{ID: id, Seq: id ^ 0x55aa, Data: data(ln, 3)}}, rng, ln <= 8)
			emit(&icmp.Message{Type: ipv6.ICMPTypeEchoReply, Code: 0, Body: &icmp.Echo{ID: id, Seq: 9, Data: data(ln, 4)}}, rng, false)
		}
	}
	// empty body
	emit(&icmp.Message{Type: ipv4.ICMPTypeEcho, Code: 0}, rng, true)
	emit(&icmp.Message{Type: ipv6.ICMPTypeEchoRequest, Code: 0}, rng, true)
	// errors
	for _, code := range []int{0, 1, 2, 3, 13, 15} {
		for ei, es := range extSets4 {
			for _, dl := range []int{0, 28, 60, 128, 130, 200} {
				d := quoted4(dl)
				if dl == 0 {
					d = nil
				}
				mut := code == 3 && dl == 28
				emit(&icmp.Message{Type: ipv4.ICMPTypeDestinationUnreachable, Code: code, Body: &icmp.DstUnreach{Data: d, Extensions: es}}, rng, mut)
				if code <= 1 {
					emit(&icmp.Message{Type: ipv4.ICMPTypeTimeExceeded, Code: code, Body: &icmp.TimeExceeded{Data: d, Extensions: es}}, rng, mut && ei < 3)
				}
				if code <= 2 {
					emit(&icmp.Message{Type: ipv4.ICMPTypeParameterProblem, Code: code, Body: &icmp.ParamProb{Pointer: uintptr(8 + code), Data: d, Extensions: es}}, rng, mut && ei < 3)
				}
			}
		}
	}
	for code := 0; code <= 6; code++ {
		for _, es := range extSets6 {
			for _, dl := range []int{0, 40, 48, 128, 136, 200} {
				d := data(dl, 9)
				if dl == 0 {
					d = nil
				}
				mut := code == 4 && dl == 48
				emit(&icmp.Message{Type: ipv6.ICMPTypeDestinationUnreachable, Code: code, Body: &icmp.DstUnreach{Data: d, Extensions: es}}, rng, mut)
				if code <= 1 {
					emit(&icmp.Message{Type: ipv6.ICMPTypeTimeExceeded, Code: code, Body: &icmp.TimeExceeded{Data: d, Extensions: es}}, rng, mut)
				}
			}
		}
		emit(&icmp.Message{Type: ipv6.ICMPTypeParameterProblem, Code: code % 3, Body: &icmp.ParamProb{Pointer: uintptr(40 + code), Data: data(48, 5)}}, rng, code == 1)
		emit(&icmp.Message{Type: ipv6.ICMPTypePacketTooBig, Code: 0, Body: &icmp.PacketTooBig{MTU: 1280 + code*100, Data: data(48+code, 6)}}, rng, code == 1)
	}
	emit(&icmp.Message{Type: ipv6.ICMPTypePacketTooBig, Code: 0, Body: &icmp.PacketTooBig{MTU: 0xffffffff}}, rng, true)
	// extended echo (RFC 8335)
	idents := [][]icmp.Extension{
		{&icmp.InterfaceIdent{Class: 3, Type: 1, Name: "eth0"}},
		{&icmp.InterfaceIdent{Class: 3, Type: 1, Name: "a-rather-long-interface-name"}},
		{&icmp.InterfaceIdent{Class: 3, Type: 2, Index: 4096}},
		{&icmp.InterfaceIdent{Class: 3, Type: 3, AFI: 1, Addr: []byte{192, 0, 2, 33}}},
		{&icmp.InterfaceIdent{Class: 3, Type: 3, AFI: 2, Addr: net.ParseIP("2001:db8::33")}},
		{rawExt},
	}
	for i, es := range idents {
		emit(&icmp.Message{Type: ipv4.ICMPTypeExtendedEchoRequest, Code: 0, Body: &icmp.ExtendedEchoRequest{ID: 0x3a3a, Seq: 5, Local: i%2 == 0, Extensions: es}}, rng, i == 0)
		emit(&icmp.Message{Type: ipv6.ICMPTypeExtendedEchoRequest, Code: 0, Body: &icmp.ExtendedEchoRequest{ID: 0x3a3a, Seq: 5, Local: i%2 == 1, Extensions: es}}, rng, i == 0)
	}
	for st := 0; st < 8; st++ {
		emit(&icmp.Message{Type: ipv4.ICMPTypeExtendedEchoReply, Code: st % 5, Body: &icmp.ExtendedEchoReply{ID: 99, Seq: 200, State: st, Active: st&1 == 1, IPv4: st&2 == 2, IPv6: st&4 == 4}}, rng, false)
		emit(&icmp.Message{Type: ipv6.ICMPTypeExtendedEchoReply, Code: st % 5, Body: &icmp.ExtendedEchoReply{ID: 99, Seq: 200, State: st, Active: st&2 == 2, IPv4: st&1 == 1, IPv6: st&4 == 4}}, rng, false)
	}
	// every other message type: opaque bodies
	for _, t := range []int{4, 5, 6, 9, 10, 13, 14, 15, 16, 17, 18, 30, 31, 40, 41, 42, 43, 200, 255} {
		emit(&icmp.Message{Type: ipv4.ICMPType(t), Code: t % 7, Body: &icmp.RawBody{Data: data(t%13+4, byte(t))}}, rng, false)
		row(4, append([]byte{byte(t), byte(t % 7), 0, 0}, data(t%13+4, byte(t))...))
	}
	for _, t := range []int{0, 7, 8, 100, 127, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 155, 200, 255} {
		emit(&icmp.Message{Type: ipv6.ICMPType(t), Code: t % 7, Body: &icmp.RawBody{Data: data(t%29+4, byte(t))}}, rng, false)
		row(6, append([]byte{byte(t), byte(t % 7), 0, 0}, data(t%29+4, byte(t))...))
	}
	// deterministic garbage, both protocols, lengths 0..159
	for i := 0; i < 700; i++ {
		n := rng.Intn(160)
		b := make([]byte, n)
		rng.Read(b)
		if n > 0 && i%3 == 0 {
			// make it look like a message of a type with a body parser
			ts4 := []byte{0, 3, 5, 8, 11, 12, 42, 43}
			ts6 := []byte{1, 2, 3, 4, 128, 129, 160, 161}
			if i%2 == 0 {
				b[0] = ts4[rng.Intn(len(ts4))]
			} else {
				b[0] = ts6[rng.Intn(len(ts6))]
			}
		}
		if i%2 == 0 {
			row(4, b)
		} else {
			row(6, b)
		}
	}
	// extension header found by the 128 byte rule and by the length field
	for _, l := range []int{0, 1, 4, 8, 16, 31, 32, 33, 64, 127} {
		for _, wrong := range []bool{false, true} {
			d := data(l*4, 1)
			body := append([]byte{0, byte(l), 0, 0}, d...)
			for len(body) < 4+128 {
				body = append(body, 0)
			}
			ext := []byte{0x20, 0, 0, 0, 0, 8, 1, 1, 0, 0, 0x3e, 0x80}
			body = append(body, ext...)
			if wrong {
				body[len(body)-12] = 0x10
			}
			row(4, append([]byte{3, 1, 0, 0}, body...))
		}
	}
}
