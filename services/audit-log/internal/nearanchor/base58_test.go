package nearanchor

import (
	"bytes"
	"testing"
)

func TestBase58RoundTrip(t *testing.T) {
	cases := [][]byte{
		{},
		{0},
		{0, 0, 1},
		{1, 2, 3, 4, 5},
		bytes.Repeat([]byte{0xff}, 32),
	}
	for _, c := range cases {
		encoded := base58Encode(c)
		decoded, err := base58Decode(encoded)
		if err != nil {
			t.Fatalf("decode(%q): %v", encoded, err)
		}
		if !bytes.Equal(decoded, c) {
			t.Fatalf("round trip mismatch: got %x, want %x (via %q)", decoded, c, encoded)
		}
	}
}

// TestBase58KnownVectors checks against values independently produced
// by near-api-js's own baseEncode/baseDecode (see keys_test.go's doc
// comment for how these were generated) rather than only trusting this
// file's own round trip.
func TestBase58KnownVectors(t *testing.T) {
	cases := []struct {
		hex string
		b58 string
	}{
		{"00", "1"},
		{"0000", "11"},
		{"61", "2g"},
		{"626262", "a3gV"},
		{"68656c6c6f20776f726c64", "StV1DL6CwTryKyV"},
	}
	for _, c := range cases {
		raw := mustHexDecode(t, c.hex)
		if got := base58Encode(raw); got != c.b58 {
			t.Errorf("base58Encode(%s) = %q, want %q", c.hex, got, c.b58)
		}
		decoded, err := base58Decode(c.b58)
		if err != nil {
			t.Fatalf("base58Decode(%q): %v", c.b58, err)
		}
		if !bytes.Equal(decoded, raw) {
			t.Errorf("base58Decode(%q) = %x, want %x", c.b58, decoded, raw)
		}
	}
}

func mustHexDecode(t *testing.T, s string) []byte {
	t.Helper()
	b := make([]byte, len(s)/2)
	for i := 0; i < len(b); i++ {
		hi := hexNibble(t, s[i*2])
		lo := hexNibble(t, s[i*2+1])
		b[i] = hi<<4 | lo
	}
	return b
}

func hexNibble(t *testing.T, c byte) byte {
	t.Helper()
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		t.Fatalf("invalid hex char %q", c)
		return 0
	}
}
