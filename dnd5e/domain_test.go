package dnd5e

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring (mint, body, resolve), which need no network. The client's
// HTTP behaviour is covered in dnd5e_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "dnd5e" {
		t.Errorf("Scheme = %q, want dnd5e", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "dnd5e" {
		t.Errorf("Identity.Binary = %q, want dnd5e", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in  string
		typ string
		id  string
	}{
		// spell indices (contain hyphens or digits)
		{"fireball", "spell", "fireball"},
		{"cure-wounds", "spell", "cure-wounds"},
		{"acid-arrow", "spell", "acid-arrow"},
		// full URL → extract index, contains hyphen → spell
		{"https://www.dnd5eapi.co/api/2014/spells/magic-missile", "spell", "magic-missile"},
		// class indices (all-letter, known class)
		{"wizard", "class", "wizard"},
		{"barbarian", "class", "barbarian"},
		// /api/ path style
		{"/api/2014/spells/fireball", "spell", "fireball"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestClassifyError(t *testing.T) {
	_, _, err := Domain{}.Classify("")
	if err == nil {
		t.Error("Classify(\"\") expected error, got nil")
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		uriType string
		id      string
		want    string
	}{
		{"spell", "fireball", apiBase + "/spells/fireball"},
		{"monster", "goblin", apiBase + "/monsters/goblin"},
		{"class", "wizard", apiBase + "/classes/wizard"},
	}
	for _, tc := range cases {
		got, err := Domain{}.Locate(tc.uriType, tc.id)
		if err != nil || got != tc.want {
			t.Errorf("Locate(%q, %q) = (%q, %v), want (%q, nil)",
				tc.uriType, tc.id, got, err, tc.want)
		}
	}
}

func TestLocateUnknownType(t *testing.T) {
	_, err := Domain{}.Locate("equipment", "longsword")
	if err == nil {
		t.Error("Locate with unknown type expected error, got nil")
	}
}

func TestExtractID(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"fireball", "fireball"},
		{"/api/2014/spells/fireball", "fireball"},
		{"https://www.dnd5eapi.co/api/2014/spells/fireball", "fireball"},
		{"dnd5e://spell/fireball", "fireball"},
		{"goblin", "goblin"},
	}
	for _, tc := range cases {
		got := extractID(tc.in)
		if got != tc.want {
			t.Errorf("extractID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	s := &Spell{
		Index:  "fireball",
		Name:   "Fireball",
		Level:  3,
		School: "Evocation",
	}
	u, err := h.Mint(s)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if want := "dnd5e://spell/fireball"; u.String() != want {
		t.Errorf("Mint = %q, want %q", u.String(), want)
	}

	got, err := h.ResolveOn("dnd5e", "cure-wounds")
	if err != nil {
		t.Fatalf("ResolveOn: %v", err)
	}
	if got.String() != "dnd5e://spell/cure-wounds" {
		t.Errorf("ResolveOn = %q, want dnd5e://spell/cure-wounds", got.String())
	}
}
