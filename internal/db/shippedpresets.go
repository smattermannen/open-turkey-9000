// shippedpresets.go — list presets that ship with KC9K (§4.4; owner
// 2026-12-18): Gambling, Shopping, AI, Social media. Each is written once
// into the clusters table as an ordinary list preset (url only), then it is
// the user's own: edited, renamed or deleted like any other, and never
// written again (settings key shippedPresetsKey names those written). A
// user preset with the same name is left alone. Presets are never
// enforced (R-LIST-2); a block uses one only by copying it.
package db

import (
	"database/sql"
	"fmt"
	"strings"
)

const shippedPresetsKey = "shipped_list_presets"

// ShippedListPreset is a list preset KC9K ships.
type ShippedListPreset struct {
	Name    string
	Entries []string
}

// ShippedListPresets are written in this order; entries are normalized
// sites (no scheme, no www.) or site paths.
var ShippedListPresets = []ShippedListPreset{
	{"Gambling", []string{
		"bet365.com", "betfair.com", "williamhill.com", "paddypower.com",
		"skybet.com", "ladbrokes.com", "coral.co.uk", "betfred.com",
		"betvictor.com", "boylesports.com", "betway.com", "unibet.com",
		"unibet.se", "888.com", "888casino.com", "888sport.com",
		"pokerstars.com", "partypoker.com", "bwin.com", "pinnacle.com",
		"betsson.com", "betsafe.com", "nordicbet.com", "leovegas.com",
		"mrgreen.com", "casumo.com", "comeon.com", "expekt.com",
		"svenskaspel.se", "atg.se", "betano.com", "1xbet.com",
		"mostbet.com", "draftkings.com", "fanduel.com", "betmgm.com",
		"betrivers.com", "espnbet.com", "hardrock.bet",
		"sportsbook.fanatics.com", "sportsbook.caesars.com", "bovada.lv",
		"prizepicks.com", "underdogfantasy.com", "chumbacasino.com",
		"luckylandslots.com", "pulsz.com", "stake.com", "stake.us",
		"roobet.com", "bc.game", "rollbit.com", "gamdom.com",
		"duelbits.com", "csgoroll.com", "polymarket.com", "kalshi.com",
	}},
	{"Shopping", []string{
		"amazon.com", "amazon.co.uk", "amazon.de", "amazon.se",
		"ebay.com", "ebay.co.uk", "ebay.de", "aliexpress.com",
		"alibaba.com", "temu.com", "shein.com", "wish.com", "etsy.com",
		"walmart.com", "target.com", "costco.com", "bestbuy.com",
		"newegg.com", "wayfair.com", "ikea.com", "zalando.com",
		"zalando.se", "asos.com", "boozt.com", "hm.com", "zara.com",
		"uniqlo.com", "nike.com", "adidas.com", "vinted.com",
		"depop.com", "poshmark.com", "craigslist.org",
		"facebook.com/marketplace", "tradera.com", "blocket.se",
		"cdon.se", "elgiganten.se", "mediamarkt.com", "komplett.se",
		"webhallen.com", "inet.se", "prisjakt.nu", "pricerunner.se",
	}},
	{"AI", []string{
		"chatgpt.com", "chat.openai.com", "sora.com", "claude.ai",
		"gemini.google.com", "aistudio.google.com",
		"notebooklm.google.com", "copilot.microsoft.com", "meta.ai",
		"grok.com", "perplexity.ai", "deepseek.com", "chat.mistral.ai",
		"chat.qwen.ai", "kimi.com", "poe.com", "you.com", "pi.ai",
		"phind.com", "lmarena.ai", "huggingface.co/chat",
		"character.ai", "janitorai.com", "chub.ai", "midjourney.com",
		"leonardo.ai", "ideogram.ai", "civitai.com", "runwayml.com",
		"suno.com", "udio.com", "elevenlabs.io",
	}},
	{"Social media", []string{
		"facebook.com", "instagram.com", "threads.net", "threads.com",
		"x.com", "twitter.com", "tiktok.com", "snapchat.com",
		"reddit.com", "redd.it", "tumblr.com", "pinterest.com",
		"linkedin.com", "bsky.app", "mastodon.social", "quora.com",
		"9gag.com", "vk.com", "weibo.com",
	}},
}

// seedShippedListPresets writes each shipped list preset not written
// before. Runs at every open; one settings read when nothing is new.
func seedShippedListPresets(conn *sql.DB) error {
	var done string
	err := conn.QueryRow("SELECT value FROM settings WHERE key = ?", shippedPresetsKey).Scan(&done)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to read setting %s: %w", shippedPresetsKey, err)
	}
	written := map[string]bool{}
	for _, n := range strings.Split(done, "\n") {
		if n != "" {
			written[n] = true
		}
	}
	var names []string
	changed := false
	for _, p := range ShippedListPresets {
		names = append(names, p.Name)
		if written[p.Name] {
			continue
		}
		changed = true
		if err := seedListPreset(conn, p); err != nil {
			return err
		}
	}
	if !changed {
		return nil
	}
	// Names written earlier stay recorded, even ones no longer shipped.
	for n := range written {
		found := false
		for _, m := range names {
			found = found || m == n
		}
		if !found {
			names = append(names, n)
		}
	}
	_, err = conn.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, shippedPresetsKey, strings.Join(names, "\n"))
	return err
}

func seedListPreset(conn *sql.DB, p ShippedListPreset) error {
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow("SELECT COUNT(*) FROM clusters WHERE name = ? COLLATE NOCASE", p.Name).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return tx.Commit() // the user's own preset keeps the name
	}
	res, err := tx.Exec("INSERT INTO clusters (name, in_url, in_title, in_text, in_ads, phrases) VALUES (?, 1, 0, 0, 0, 0)", p.Name)
	if err != nil {
		return fmt.Errorf("failed to create list preset '%s': %w", p.Name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for _, e := range p.Entries {
		if _, err := tx.Exec("INSERT INTO cluster_entries (cluster_id, entry) VALUES (?, ?)", id, e); err != nil {
			return err
		}
	}
	return tx.Commit()
}
