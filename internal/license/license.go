// Package license reads and checks KC9K's license keys (SPEC §4.17).
//
// A key is signed by the owner's private key (Ed25519), which never leaves
// the owner's computer (cmd/kc9k-license); the program holds only the
// public key, so a key is checked on the device, offline, and nothing is
// sent anywhere (principle 6).
//
// Before its text form a key is 72 bytes:
//
//	version (1) = 1
//	kind    (1) = 'L' lifetime
//	serial  (4, big endian)  the key's number, for withdrawing a leaked one
//	issued  (2, big endian)  days since 1970-01-01 (UTC)
//	signature (64) over "kc9k-license-v1" and the 8 bytes above
//
// Its text form is "KC9K-" and the bytes in base32 (no padding), in groups
// of six joined by dashes. Reading forgives case, spaces, line breaks and
// a missing or doubled prefix, as keys are pasted from emails.
package license

import (
	"crypto/ed25519"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PublicKeyHex is the owner's public key (hex, publickey.go), checked
// against every key; a variable so tests can use their own pair. Empty:
// this build can check no key.
var PublicKeyHex = ownerPublicKey

// withdrawn are the serials of keys that leaked (published, sold on):
// they stop counting from the build that lists them.
var withdrawn = map[uint32]bool{}

// Kind is what a key gives.
type Kind byte

// Lifetime keys never end (the beta testers' keys, §4.17).
const Lifetime Kind = 'L'

const (
	version   = 1
	bodyLen   = 8
	keyLen    = bodyLen + ed25519.SignatureSize
	prefix    = "KC9K"
	signedTag = "kc9k-license-v1"
	groupLen  = 6
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Key is a checked license key.
type Key struct {
	Kind   Kind
	Serial uint32
	Issued time.Time // the day it was made (UTC midnight)
}

// The ways a key is refused, as said to the person.
var (
	ErrNotAKey   = errors.New("that is not a Killer Chicken 9000 license key: check it was copied whole")
	ErrWrongKey  = errors.New("that license key is not valid: check it was copied whole")
	ErrWithdrawn = errors.New("that license key was withdrawn (it was shared publicly); ask for a new one")
	ErrNoChecker = errors.New("this build of Killer Chicken 9000 can't check license keys")
)

// Words says what a key gives, in one sentence.
func (k Key) Words() string {
	kind := "License"
	if k.Kind == Lifetime {
		kind = "Lifetime license"
	}
	return fmt.Sprintf("%s (key %d, issued %s).", kind, k.Serial, k.Issued.Format("2 January 2006"))
}

// Issue makes a key's text form; only cmd/kc9k-license and tests call it.
func Issue(priv ed25519.PrivateKey, kind Kind, serial uint32, issued time.Time) string {
	body := make([]byte, bodyLen, keyLen)
	body[0] = version
	body[1] = byte(kind)
	binary.BigEndian.PutUint32(body[2:6], serial)
	binary.BigEndian.PutUint16(body[6:8], uint16(issued.UTC().Unix()/86400))
	raw := append(body, ed25519.Sign(priv, signed(body))...)
	text := encoding.EncodeToString(raw)
	groups := []string{prefix}
	for len(text) > 0 {
		n := min(groupLen, len(text))
		groups = append(groups, text[:n])
		text = text[n:]
	}
	return strings.Join(groups, "-")
}

// Check reads a key's text and checks it against the owner's public key
// and the withdrawn serials.
func Check(text string) (Key, error) {
	pub, err := publicKey()
	if err != nil {
		return Key{}, err
	}
	return check(pub, text)
}

// CheckWith checks a key against a given public key (cmd/kc9k-license
// checks the keys it makes).
func CheckWith(pub ed25519.PublicKey, text string) (Key, error) { return check(pub, text) }

func check(pub ed25519.PublicKey, text string) (Key, error) {
	raw, ok := decode(text)
	if !ok || len(raw) != keyLen || raw[0] != version {
		return Key{}, ErrNotAKey
	}
	body, sig := raw[:bodyLen], raw[bodyLen:]
	if !ed25519.Verify(pub, signed(body), sig) {
		return Key{}, ErrWrongKey
	}
	k := Key{
		Kind:   Kind(body[1]),
		Serial: binary.BigEndian.Uint32(body[2:6]),
		Issued: time.Unix(int64(binary.BigEndian.Uint16(body[6:8]))*86400, 0).UTC(),
	}
	if k.Kind != Lifetime {
		return Key{}, ErrNotAKey // a kind a newer build gives
	}
	if withdrawn[k.Serial] {
		return Key{}, ErrWithdrawn
	}
	return k, nil
}

func signed(body []byte) []byte { return append([]byte(signedTag), body...) }

// decode takes a pasted key apart: case, spaces, dashes and the prefix
// don't matter.
func decode(text string) ([]byte, bool) {
	s := strings.ToUpper(strings.Join(strings.Fields(text), ""))
	s = strings.ReplaceAll(s, "-", "")
	for strings.HasPrefix(s, prefix) && len(s) > encoding.EncodedLen(keyLen) {
		s = strings.TrimPrefix(s, prefix)
	}
	raw, err := encoding.DecodeString(s)
	return raw, err == nil
}

func publicKey() (ed25519.PublicKey, error) {
	if PublicKeyHex == "" {
		return nil, ErrNoChecker
	}
	raw, err := hex.DecodeString(PublicKeyHex)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, ErrNoChecker
	}
	return ed25519.PublicKey(raw), nil
}

// Checker says whether this build can check keys at all.
func Checker() bool {
	_, err := publicKey()
	return err == nil
}
