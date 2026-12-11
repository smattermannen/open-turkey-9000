package license

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"
)

func testPair(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	old := PublicKeyHex
	PublicKeyHex = hex.EncodeToString(pub)
	t.Cleanup(func() { PublicKeyHex = old })
	return priv
}

// §4.17: a key made with the owner's private key is read back whole, and
// pasting it sloppily (case, spaces, line breaks, no prefix) still works.
func TestIssuedKeyChecks(t *testing.T) {
	priv := testPair(t)
	day := time.Date(2026, 12, 11, 15, 4, 0, 0, time.UTC)
	text := Issue(priv, Lifetime, 17, day)
	if !strings.HasPrefix(text, "KC9K-") {
		t.Fatalf("key %q", text)
	}
	want := Key{Kind: Lifetime, Serial: 17, Issued: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)}
	for _, pasted := range []string{
		text,
		strings.ToLower(text),
		"  " + strings.ReplaceAll(text, "-", " ") + "\n",
		strings.TrimPrefix(text, "KC9K-"),
		text[:40] + "\r\n" + text[40:],
	} {
		got, err := Check(pasted)
		if err != nil {
			t.Fatalf("%q: %v", pasted, err)
		}
		if got != want {
			t.Errorf("%q: %+v, want %+v", pasted, got, want)
		}
	}
	if w := want.Words(); w != "Lifetime license (key 17, issued 11 December 2026)." {
		t.Errorf("words %q", w)
	}
}

// A key signed by anyone else, a changed key, a cut key and nonsense are
// refused; a withdrawn serial too.
func TestBadKeysRefused(t *testing.T) {
	priv := testPair(t)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	good := Issue(priv, Lifetime, 3, time.Now())
	if _, err := Check(Issue(other, Lifetime, 3, time.Now())); !errors.Is(err, ErrWrongKey) {
		t.Errorf("someone else's key: %v", err)
	}
	// A different serial with the old signature: change the serial's bytes.
	raw, _ := decode(good)
	raw[5] ^= 1
	if _, err := Check(encoding.EncodeToString(raw)); !errors.Is(err, ErrWrongKey) {
		t.Errorf("changed key: %v", err)
	}
	for _, bad := range []string{"", "KC9K-", good[:len(good)-6], "hello world", good + "AAAAAA"} {
		if _, err := Check(bad); !errors.Is(err, ErrNotAKey) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	withdrawn[3] = true
	defer delete(withdrawn, 3)
	if _, err := Check(good); !errors.Is(err, ErrWithdrawn) {
		t.Errorf("withdrawn: %v", err)
	}
}

// Without the owner's public key no key counts.
func TestNoPublicKey(t *testing.T) {
	priv := testPair(t)
	key := Issue(priv, Lifetime, 1, time.Now())
	PublicKeyHex = ""
	if Checker() {
		t.Error("no public key, yet a checker")
	}
	if _, err := Check(key); !errors.Is(err, ErrNoChecker) {
		t.Errorf("no public key: %v", err)
	}
	PublicKeyHex = "abcd"
	if _, err := Check(key); !errors.Is(err, ErrNoChecker) {
		t.Errorf("short public key: %v", err)
	}
}
