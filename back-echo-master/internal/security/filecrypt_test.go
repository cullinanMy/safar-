package security

import (
	"bytes"
	"strings"
	"testing"
)

func TestFileCipherRoundTrip(t *testing.T) {
	c, err := NewFileCipher(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("\xff\xd8\xff driver licence")
	sealed, err := c.Seal(plain)
	if err != nil || bytes.Contains(sealed, []byte("licence")) {
		t.Fatalf("seal: %v leaked=%v", err, bytes.Contains(sealed, []byte("licence")))
	}
	got, err := c.Open(sealed)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("open: %v %q", err, got)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := c.Open(sealed); err == nil {
		t.Fatal("tampered blob must fail")
	}
	other, _ := NewFileCipher(strings.Repeat("cd", 32))
	if _, err := other.Open(sealed); err == nil {
		t.Fatal("wrong key must fail")
	}
	if _, err := NewFileCipher("short"); err == nil {
		t.Fatal("short key must fail")
	}
}
