package tls_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/protocol"
	. "github.com/xtls/xray-core/common/protocol/tls"
)

func buildClientHello(sni string, padLen int) []byte {
	var exts []byte
	if padLen > 0 {
		exts = binary.BigEndian.AppendUint16(exts, 0x0015) // padding
		exts = binary.BigEndian.AppendUint16(exts, uint16(padLen))
		exts = append(exts, make([]byte, padLen)...)
	}
	if sni != "" {
		listLen := 3 + len(sni)
		exts = binary.BigEndian.AppendUint16(exts, 0x0000)
		exts = binary.BigEndian.AppendUint16(exts, uint16(2+listLen))
		exts = binary.BigEndian.AppendUint16(exts, uint16(listLen))
		exts = append(exts, 0x00)
		exts = binary.BigEndian.AppendUint16(exts, uint16(len(sni)))
		exts = append(exts, sni...)
	}

	var body []byte
	body = append(body, 0x03, 0x03)             // legacy_version
	body = append(body, make([]byte, 32)...)    // random
	body = append(body, 0x00)                   // session_id len
	body = append(body, 0x00, 0x02, 0x13, 0x01) // cipher_suites
	body = append(body, 0x01, 0x00)             // compression_methods
	body = binary.BigEndian.AppendUint16(body, uint16(len(exts)))
	body = append(body, exts...)

	hs := make([]byte, 4+len(body))
	hs[0] = 0x01
	hs[1] = byte(len(body) >> 16)
	hs[2] = byte(len(body) >> 8)
	hs[3] = byte(len(body))
	copy(hs[4:], body)
	return hs
}

func frameRecords(hs []byte, splits ...int) []byte {
	var out []byte
	appendRec := func(chunk []byte) {
		out = append(out, 0x16, 0x03, 0x01)
		out = binary.BigEndian.AppendUint16(out, uint16(len(chunk)))
		out = append(out, chunk...)
	}
	if len(splits) == 1 && splits[0] < 0 {
		step := -splits[0]
		for len(hs) > 0 {
			n := min(step, len(hs))
			appendRec(hs[:n])
			hs = hs[n:]
		}
		return out
	}
	for _, sz := range splits {
		if len(hs) == 0 {
			break
		}
		n := min(sz, len(hs))
		appendRec(hs[:n])
		hs = hs[n:]
	}
	if len(hs) > 0 {
		appendRec(hs)
	}
	return out
}

func TestSniffTLSMultiRecord(t *testing.T) {
	small := buildClientHello("a.test", 0)
	large := buildClientHello("example.com", 3200)
	sniSplit := len(large) - len("example.com") + 4

	cases := []struct {
		name   string
		input  []byte
		domain string
	}{
		{"two records", frameRecords(small, 32), "a.test"},
		{"three records across SNI", frameRecords(large, 1400, sniSplit-1400), "example.com"},
		{"1-byte records (Xray fragment)", frameRecords(small, -1), "a.test"},
		{"3-byte records (split handshake header & version)", frameRecords(large, -3), "example.com"},
		{"trailing ChangeCipherSpec", append(frameRecords(large, 1200, 1200), 0x14, 0x03, 0x03, 0x00, 0x01, 0x01), "example.com"},
		{"coalesced trailing handshake message", frameRecords(append(append([]byte(nil), small...), 0x04, 0x00, 0x00, 0x02, 0xaa, 0xbb)), "a.test"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := append([]byte(nil), tc.input...)
			h, err := SniffTLS(tc.input)
			if err != nil {
				t.Fatalf("SniffTLS: %v", err)
			}
			if h.Protocol() != "tls" || h.Domain() != tc.domain {
				t.Fatalf("got (%q, %q), want (tls, %q)", h.Protocol(), h.Domain(), tc.domain)
			}
			if !bytes.Equal(tc.input, orig) {
				t.Fatal("SniffTLS mutated input slice")
			}
		})
	}
}

func TestSniffTLSIncompleteAndMalformed(t *testing.T) {
	hello := buildClientHello("example.com", 1600)
	single := frameRecords(hello)
	multi := frameRecords(hello, 800, 800)
	tiny := frameRecords(hello, 2, 2, 2)

	for n := 0; n < 5; n++ {
		if _, err := SniffTLS(single[:n]); !errors.Is(err, common.ErrNoClue) {
			t.Fatalf("single[:%d]: err=%v, want ErrNoClue", n, err)
		}
	}
	for _, cut := range []int{5, 6, 9, 11, 100, len(single) - 1} {
		if _, err := SniffTLS(single[:cut]); !errors.Is(err, protocol.ErrProtoNeedMoreData) {
			t.Fatalf("single[:%d]: err=%v, want ErrProtoNeedMoreData", cut, err)
		}
	}
	rec1End := 5 + 800
	for _, cut := range []int{5, 11, rec1End, rec1End + 1, rec1End + 2, rec1End + 3, rec1End + 4, rec1End + 5, len(multi) - 1} {
		if _, err := SniffTLS(multi[:cut]); !errors.Is(err, protocol.ErrProtoNeedMoreData) {
			t.Fatalf("multi[:%d]: err=%v, want ErrProtoNeedMoreData", cut, err)
		}
	}
	for cut := 5; cut < len(tiny); cut++ {
		if _, err := SniffTLS(tiny[:cut]); !errors.Is(err, protocol.ErrProtoNeedMoreData) {
			t.Fatalf("tiny[:%d]: err=%v, want ErrProtoNeedMoreData", cut, err)
		}
	}

	rec1 := multi[:rec1End]
	malformed := []struct {
		name  string
		input []byte
	}{
		{"not handshake", []byte{0x17, 0x03, 0x01, 0x00, 0x50, 0x01, 0x00, 0x00, 0x4c, 0x03, 0x03}},
		{"bad record version", []byte{0x16, 0x03, 0x00, 0x00, 0x50, 0x01, 0x00, 0x00, 0x4c, 0x03, 0x03}},
		{"zero record len", []byte{0x16, 0x03, 0x01, 0x00, 0x00}},
		{"record len > 16384", []byte{0x16, 0x03, 0x01, 0x40, 0x01, 0x01, 0x00, 0x00, 0x4c, 0x03, 0x03}},
		{"not ClientHello", []byte{0x16, 0x03, 0x01, 0x00, 0x50, 0x02}},
		{"bad handshake version", []byte{0x16, 0x03, 0x01, 0x00, 0x50, 0x01, 0x00, 0x00, 0x4c, 0x03, 0x05}},
		{"handshake len too small", []byte{0x16, 0x03, 0x01, 0x00, 0x20, 0x01, 0x00, 0x00, 0x10}},
		{"handshake len too large", []byte{0x16, 0x03, 0x01, 0x00, 0x50, 0x01, 0xff, 0xff, 0xff}},
		{"bad 2nd record type", append(append([]byte(nil), rec1...), 0x15)},
		{"bad 2nd record major", append(append([]byte(nil), rec1...), 0x16, 0x02)},
		{"bad 2nd record minor", append(append([]byte(nil), rec1...), 0x16, 0x03, 0x00)},
		{"zero 2nd record len", append(append([]byte(nil), rec1...), 0x16, 0x03, 0x01, 0x00, 0x00)},
		{"2nd record len > 16384", append(append([]byte(nil), rec1...), 0x16, 0x03, 0x01, 0x40, 0x01)},
		{"ClientHello without SNI", frameRecords(buildClientHello("", 64))},
	}
	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			h, err := SniffTLS(tc.input)
			if h != nil || err == nil || errors.Is(err, common.ErrNoClue) || errors.Is(err, protocol.ErrProtoNeedMoreData) {
				t.Fatalf("got h=%v err=%v, want non-retryable error", h, err)
			}
		})
	}
}
