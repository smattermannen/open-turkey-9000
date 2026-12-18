package db

import (
	"testing"
	"time"
)

// A transaction that reads, then writes after another process wrote,
// waits for the write lock instead of failing at once with "database is
// locked" (ROADMAP §0.2's known gap: the CLI beside the daemon's tick).
func TestTransactionReadThenWriteBesideAnotherWriter(t *testing.T) {
	d, path := openTest(t)
	other, err := OpenDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()

	tx, err := d.conn.Begin()
	if err != nil {
		t.Fatal(err)
	}
	var v string
	_ = tx.QueryRow(`SELECT COALESCE((SELECT value FROM settings WHERE key = 'x'), '')`).Scan(&v)
	wrote := make(chan error, 1)
	go func() { wrote <- other.SetSetting("x", "other") }()
	time.Sleep(200 * time.Millisecond) // the other writer goes first, if it can
	if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES ('x', 'mine')
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`); err != nil {
		tx.Rollback()
		t.Fatalf("write after read beside another writer: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-wrote; err != nil {
		t.Fatalf("the other writer, after: %v", err)
	}
	if got, _ := d.GetSetting("x"); got != "other" {
		t.Errorf("x = %q, want the later write's", got)
	}
}
