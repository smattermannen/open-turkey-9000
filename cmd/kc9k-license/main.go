// Command kc9k-license makes KC9K's license keys (SPEC §4.17). Only the
// owner runs it, on their own computer; it is never shipped.
//
//	kc9k-license keygen PRIVATE-FILE
//	    makes the owner's key pair once: the private key goes to
//	    PRIVATE-FILE (keep it safe and secret, never in the repository);
//	    the public key is printed, for internal/license/publickey.go.
//	kc9k-license issue PRIVATE-FILE --from N --count C
//	    prints C lifetime keys, serials N to N+C-1, one per line as
//	    "serial<TAB>key". Keep a record of who got which serial.
//	kc9k-license public PRIVATE-FILE
//	    prints the public key again.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/license"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

const usage = `usage:
  kc9k-license keygen PRIVATE-FILE
  kc9k-license issue PRIVATE-FILE --from N --count C
  kc9k-license public PRIVATE-FILE`

func run(args []string) error {
	if len(args) < 2 {
		return errors.New(usage)
	}
	cmd, file, rest := args[0], args[1], args[2:]
	switch cmd {
	case "keygen":
		if len(rest) > 0 {
			return errors.New(usage)
		}
		return keygen(file)
	case "public":
		if len(rest) > 0 {
			return errors.New(usage)
		}
		priv, err := readPrivate(file)
		if err != nil {
			return err
		}
		fmt.Println(hex.EncodeToString(priv.Public().(ed25519.PublicKey)))
		return nil
	case "issue":
		flags := flag.NewFlagSet("issue", flag.ContinueOnError)
		from := flags.Uint("from", 1, "first serial")
		count := flags.Uint("count", 1, "how many keys")
		if err := flags.Parse(rest); err != nil {
			return err
		}
		if flags.NArg() > 0 || *from == 0 || *count == 0 || uint64(*from)+uint64(*count)-1 > 0xFFFFFFFF {
			return errors.New(usage)
		}
		return issue(file, uint32(*from), uint32(*count))
	}
	return errors.New(usage)
}

func keygen(file string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("%w (an existing private key is never replaced)", err)
	}
	if _, err := fmt.Fprintln(f, hex.EncodeToString(priv.Seed())); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("Private key written to %s: keep it secret and backed up; lost, no new key can be made for this public key.\n", file)
	fmt.Printf("Public key (put it in internal/license/publickey.go):\n%s\n", hex.EncodeToString(pub))
	return nil
}

func readPrivate(file string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is not a kc9k-license private key", file)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func issue(file string, from, count uint32) error {
	priv, err := readPrivate(file)
	if err != nil {
		return err
	}
	pub := priv.Public().(ed25519.PublicKey)
	if license.PublicKeyHex != "" && license.PublicKeyHex != hex.EncodeToString(pub) {
		fmt.Fprintln(os.Stderr, "Warning: this private key does not match the public key in internal/license/publickey.go; the program will refuse these keys.")
	}
	now := time.Now()
	for i := uint32(0); i < count; i++ {
		serial := from + i
		key := license.Issue(priv, license.Lifetime, serial, now)
		if _, err := license.CheckWith(pub, key); err != nil { // never hand out a key the program refuses
			return fmt.Errorf("key %d: %w", serial, err)
		}
		fmt.Printf("%d\t%s\n", serial, key)
	}
	return nil
}
