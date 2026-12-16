// adnetworks.go — the ad trigger (§3.9): a list that looks at "ads"
// matches a page that loads one of its ad networks. Its entries are ad
// network domains, or industry names standing for the networks shipped
// here (AdIndustries).
package db

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/smattermannen/kc9k/internal/blocker"
)

// AdIndustries are ad networks by kind, chosen in a list's ad network
// choices: the domains their ad requests go to (a page's requests to a
// subdomain count). "general" is the largest ad exchanges and networks,
// on most sites; the others serve mostly one industry's ads. Checked
// 2026-11-21 (industries) and 2026-12-15 (general, each in StevenBlack's
// hosts list): each is named as an ad host by EasyList, AdGuard DNS, Peter
// Lowe's or StevenBlack's list, or was seen in a real page's requests
// (coinzilla.com); those seen live are in TestAdIndustriesSeenLive. Left
// out: affiliate platforms whose tracking runs on the operator's own
// domains (Income Access, Cellxpert, Referon, RavenTrack, CrakRevenue), a
// game maker (Playtech), and domains no list names and no page loaded.
var AdIndustries = map[string][]string{
	"general": {"doubleclick.net", "googlesyndication.com", "googleadservices.com", "adnxs.com", "criteo.com",
		"criteo.net", "taboola.com", "outbrain.com", "amazon-adsystem.com", "pubmatic.com", "rubiconproject.com",
		"openx.net", "adsrvr.org", "media.net", "smartadserver.com"},
	"gambling": {"netrefer.com", "myaffiliates.com", "gambling-affiliation.com"},
	"crypto": {"coinzilla.com", "coinzilla.io", "coinzillatag.com", "czilladx.com", "bitmedia.io", "a-ads.com",
		"cointraffic.io", "adshares.net", "mellowads.com", "blockchain-ads.com", "hypelab.com"},
	// Adult (owner 2026-12-16: a group again, under this name).
	"adult": {"exoclick.com", "exosrv.com", "trafficjunky.net", "trafficjunky.com", "juicyads.com",
		"ero-advertising.com", "adxpansion.com", "plugrush.com", "trafficstars.com", "tsyndicate.com",
		"trafficfactory.biz", "adspyglass.com", "realsrv.com", "magsrv.com", "pemsrv.com", "orbsrv.com",
		"twinrdsrv.com", "twinrdengine.com", "adsco.re", "clickadu.com", "hilltopads.net", "tubecorporate.com",
		"traffichaus.com", "trafficshop.com", "clickadilla.com", "sexad.net", "adspector.io"},
}

// retiredAdGroups were industry names until 2026-12-15. Lists that named
// one get its domains instead (migrateRetiredAdGroups), so they keep
// matching what they matched. (Adult was one from 2026-12-15 to 12-16;
// lists migrated then keep its domains, which match the same.)
var retiredAdGroups = map[string][]string{
	"dating": {"adultfriendfinder.com", "sexsearchcom.com"},
}

// migrateRetiredAdGroups writes out the retired industry names of lists
// and list presets that look at ads as their domains.
func migrateRetiredAdGroups(conn *sql.DB) error {
	for _, t := range []struct{ entries, lists, key string }{
		{"web_list_entries", "web_lists", "list_id"},
		{"cluster_entries", "clusters", "cluster_id"},
	} {
		for name, domains := range retiredAdGroups {
			// Only the entries of lists looking at ads, through the list
			// index: it runs at every open (principle 9: huge lists).
			rows, err := conn.Query(fmt.Sprintf(`SELECT e.id, e.%[3]s FROM %[1]s e
				WHERE e.%[3]s IN (SELECT id FROM %[2]s WHERE in_ads = 1) AND lower(trim(e.entry)) = ?`, t.entries, t.lists, t.key), name)
			if err != nil {
				return err
			}
			type hit struct{ id, owner int }
			var hits []hit
			for rows.Next() {
				var h hit
				if err := rows.Scan(&h.id, &h.owner); err != nil {
					rows.Close()
					return err
				}
				hits = append(hits, h)
			}
			rows.Close()
			for _, h := range hits {
				for _, d := range domains {
					if _, err := conn.Exec(fmt.Sprintf("INSERT INTO %s (%s, entry) VALUES (?, ?)", t.entries, t.key), h.owner, d); err != nil {
						return err
					}
				}
				if _, err := conn.Exec(fmt.Sprintf("DELETE FROM %s WHERE id = ?", t.entries), h.id); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// AdIndustryNames lists the industries, sorted.
func AdIndustryNames() []string {
	out := make([]string, 0, len(AdIndustries))
	for name := range AdIndustries {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// PageEntries are the entries matched in pages: in a list that looks at
// ads, an ad group's name (general, gambling, crypto, adult) is only an ad group,
// never a term.
func (l WebList) PageEntries() []string {
	if !l.Where.Ads {
		return l.Entries
	}
	out := []string{}
	for _, e := range l.Entries {
		if _, group := AdIndustries[strings.ToLower(e)]; !group {
			out = append(out, e)
		}
	}
	return out
}

// AdNetworks returns the ad network domains a list stands for when it
// looks at ads: its domain entries, and its industry names' networks.
func (l WebList) AdNetworks() []string {
	if !l.Where.Ads {
		return nil
	}
	var out []string
	for _, e := range l.Entries {
		if networks, ok := AdIndustries[strings.ToLower(e)]; ok {
			out = append(out, networks...)
		} else if blocker.IsValidDomain(blocker.NormalizeDomain(e)) {
			out = append(out, blocker.NormalizeDomain(e))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
