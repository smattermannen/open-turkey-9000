package db

import (
	"slices"
	"strings"
	"testing"

	"github.com/smattermannen/kc9k/internal/blocker"
)

// §3.9 ad trigger: every shipped network is a valid domain, in one
// industry only, and an industry name in an ads list stands for them.
func TestAdIndustries(t *testing.T) {
	seen := map[string]string{}
	for industry, networks := range AdIndustries {
		for _, n := range networks {
			if blocker.NormalizeDomain(n) != n || !blocker.IsValidDomain(n) {
				t.Errorf("%s: %q is not a plain domain", industry, n)
			}
			if other, ok := seen[n]; ok {
				t.Errorf("%q is in %s and %s", n, other, industry)
			}
			seen[n] = industry
		}
	}
	l := WebList{Where: Where{Ads: true}, Entries: []string{"Crypto", "example-ads.com"}}
	got := l.AdNetworks()
	if len(got) != len(AdIndustries["crypto"])+1 {
		t.Errorf("crypto plus one network = %v", got)
	}
	// An ad group's name is only an ad group, never a term or a URL word.
	l.Where.Text, l.Where.URL = true, true
	if got := l.PageEntries(); !slices.Equal(got, []string{"example-ads.com"}) || slices.Contains(l.URLTerms(), "Crypto") {
		t.Errorf("page entries %v, URL terms %v", got, l.URLTerms())
	}
	l.Where.Ads = false
	if got := l.PageEntries(); len(got) != 2 {
		t.Errorf("without ads, every entry is matched in pages: %v", got)
	}
}

// §3.9: the ad hosts real pages loaded (2026-11-21, Chrome, ROADMAP 2.2)
// are their industry's networks.
func TestAdIndustriesSeenLive(t *testing.T) {
	seen := map[string][]string{
		"adult": {"ads.exoclick.com", "a.magsrv.com", "s.magsrv.com", "a.pemsrv.com", "a.orbsrv.com",
			"cdn.tsyndicate.com", "ad.twinrdengine.com", "as.sexad.net", "a.adspector.io"},
		"crypto": {"cdn.coinzilla.com", "coinzillatag.com", "request-global.czilladx.com"},
	}
	for industry, hosts := range seen {
		networks := AdIndustries[industry]
		for _, host := range hosts {
			if !slices.ContainsFunc(networks, func(d string) bool {
				return host == d || strings.HasSuffix(host, "."+d)
			}) {
				t.Errorf("%s: %s is no network of it", industry, host)
			}
		}
	}
}

// Owner 2026-12-15: retired industry names (dating; adult until 12-16) are written out as their
// domains in lists and list presets that look at ads; the same word in a
// list that doesn't look at ads stays.
func TestMigrateRetiredAdGroups(t *testing.T) {
	d, _ := openTest(t)
	if err := d.CreateBlock("b"); err != nil {
		t.Fatal(err)
	}
	ads, err := d.CreateList("b", ListBlacklist, "Ads", Where{Ads: true})
	if err != nil {
		t.Fatal(err)
	}
	words, err := d.CreateList("b", ListBlacklist, "Words", Where{Text: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{ads, words} {
		if _, err := d.conn.Exec("INSERT INTO web_list_entries (list_id, entry) VALUES (?, 'adult'), (?, 'dating')", id, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrateRetiredAdGroups(d.conn); err != nil {
		t.Fatal(err)
	}
	got, err := d.GetList(ads)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(got.Entries, "dating") || !slices.Contains(got.Entries, "adultfriendfinder.com") {
		t.Errorf("ads list after migration: %v", got.Entries)
	}
	// Owner 2026-12-16: Adult is a group again; it stays a group name.
	if !slices.Contains(got.Entries, "adult") {
		t.Errorf("the adult group was written out: %v", got.Entries)
	}
	if networks := got.AdNetworks(); !slices.Contains(networks, "trafficjunky.net") || !slices.Contains(networks, "adultfriendfinder.com") {
		t.Errorf("networks after migration: %v", networks)
	}
	if got, _ = d.GetList(words); !slices.Contains(got.Entries, "adult") {
		t.Errorf("a list not looking at ads changed: %v", got.Entries)
	}
}

