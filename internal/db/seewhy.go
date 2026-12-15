package db

import "fmt"

// See why (§4.10 Blocked page): whether the block page may name a block,
// its list and what was found on a page it took away. On by default.

// SeeWhy reports whether a block's block page may say why.
func (d *DB) SeeWhy(name string) (bool, error) {
	id, err := d.getBlockID(name)
	if err != nil {
		return false, err
	}
	var on bool
	if err := d.conn.QueryRow("SELECT see_why FROM blocks WHERE id = ?", id).Scan(&on); err != nil {
		return false, fmt.Errorf("failed to read see why of '%s': %w", name, err)
	}
	return on, nil
}

// SetSeeWhy turns a block's see why on or off.
func (d *DB) SetSeeWhy(name string, on bool) error {
	id, err := d.getBlockID(name)
	if err != nil {
		return err
	}
	if _, err := d.conn.Exec("UPDATE blocks SET see_why = ? WHERE id = ?", on, id); err != nil {
		return fmt.Errorf("failed to save see why of '%s': %w", name, err)
	}
	return nil
}
