package dnd5e_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/dnd5e-cli/dnd5e"
)

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := dnd5e.NewClient()
	c.Rate = 0 // no pacing in tests

	body, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want %q", body, "ok")
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("recovered"))
	}))
	defer srv.Close()

	c := dnd5e.NewClient()
	c.Rate = 0
	c.Retries = 5

	start := time.Now()
	body, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "recovered" {
		t.Errorf("body = %q after retries", body)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestListSpells(t *testing.T) {
	payload := map[string]interface{}{
		"count": 3,
		"results": []map[string]interface{}{
			{"index": "acid-arrow", "name": "Acid Arrow", "url": "/api/2014/spells/acid-arrow"},
			{"index": "fireball", "name": "Fireball", "url": "/api/2014/spells/fireball"},
			{"index": "cure-wounds", "name": "Cure Wounds", "url": "/api/2014/spells/cure-wounds"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := dnd5e.NewClient()
	c.Rate = 0
	// Override the HTTP client to point at test server by using a transport
	c.HTTP = &http.Client{
		Timeout: 5 * time.Second,
		Transport: &prefixTransport{base: srv.URL},
	}

	items, err := c.ListSpells(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Errorf("ListSpells limit=2 returned %d items, want 2", len(items))
	}
	if items[0].Index != "acid-arrow" {
		t.Errorf("items[0].Index = %q, want acid-arrow", items[0].Index)
	}
}

func TestGetSpell(t *testing.T) {
	payload := map[string]interface{}{
		"index":        "fireball",
		"name":         "Fireball",
		"level":        3,
		"school":       map[string]interface{}{"index": "evocation", "name": "Evocation"},
		"casting_time": "1 action",
		"range":        "150 feet",
		"duration":     "Instantaneous",
		"desc":         []string{"A bright streak flashes..."},
		"components":   []string{"V", "S", "M"},
		"classes": []map[string]interface{}{
			{"index": "sorcerer", "name": "Sorcerer"},
			{"index": "wizard", "name": "Wizard"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := dnd5e.NewClient()
	c.Rate = 0
	c.HTTP = &http.Client{
		Timeout:   5 * time.Second,
		Transport: &prefixTransport{base: srv.URL},
	}

	spell, err := c.GetSpell(context.Background(), "fireball")
	if err != nil {
		t.Fatal(err)
	}
	if spell.Name != "Fireball" {
		t.Errorf("Name = %q, want Fireball", spell.Name)
	}
	if spell.Level != 3 {
		t.Errorf("Level = %d, want 3", spell.Level)
	}
	if spell.School != "Evocation" {
		t.Errorf("School = %q, want Evocation", spell.School)
	}
	if len(spell.Classes) != 2 || spell.Classes[0] != "Sorcerer" {
		t.Errorf("Classes = %v, want [Sorcerer Wizard]", spell.Classes)
	}
}

func TestGetMonster(t *testing.T) {
	payload := map[string]interface{}{
		"index":     "goblin",
		"name":      "Goblin",
		"size":      "Small",
		"type":      "humanoid",
		"alignment": "neutral evil",
		"hit_points": 7,
		"armor_class": []map[string]interface{}{
			{"type": "dex", "value": 15},
		},
		"challenge_rating": 0.25,
		"strength":         8,
		"dexterity":        14,
		"constitution":     10,
		"intelligence":     10,
		"wisdom":           8,
		"charisma":         8,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := dnd5e.NewClient()
	c.Rate = 0
	c.HTTP = &http.Client{
		Timeout:   5 * time.Second,
		Transport: &prefixTransport{base: srv.URL},
	}

	m, err := c.GetMonster(context.Background(), "goblin")
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "Goblin" {
		t.Errorf("Name = %q, want Goblin", m.Name)
	}
	if m.ArmorClass != 15 {
		t.Errorf("ArmorClass = %d, want 15", m.ArmorClass)
	}
	if m.ChallengeRating != 0.25 {
		t.Errorf("ChallengeRating = %v, want 0.25", m.ChallengeRating)
	}
	if m.HitPoints != 7 {
		t.Errorf("HitPoints = %d, want 7", m.HitPoints)
	}
}

func TestListClasses(t *testing.T) {
	payload := map[string]interface{}{
		"count": 2,
		"results": []map[string]interface{}{
			{"index": "barbarian", "name": "Barbarian", "url": "/api/2014/classes/barbarian"},
			{"index": "wizard", "name": "Wizard", "url": "/api/2014/classes/wizard"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := dnd5e.NewClient()
	c.Rate = 0
	c.HTTP = &http.Client{
		Timeout:   5 * time.Second,
		Transport: &prefixTransport{base: srv.URL},
	}

	classes, err := c.ListClasses(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(classes) != 2 {
		t.Errorf("ListClasses returned %d items, want 2", len(classes))
	}
	if classes[1].Name != "Wizard" {
		t.Errorf("classes[1].Name = %q, want Wizard", classes[1].Name)
	}
}

// prefixTransport rewrites every request's host to point at a test server.
type prefixTransport struct {
	base string
}

func (p *prefixTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// rewrite the URL to use test server
	req2 := req.Clone(req.Context())
	req2.URL.Scheme = "http"
	req2.URL.Host = req.URL.Host // keep path; strip scheme+host via base

	// simplest: build a new URL from base + path
	import_url := p.base + req.URL.Path
	if req.URL.RawQuery != "" {
		import_url += "?" + req.URL.RawQuery
	}
	parsed, err := http.NewRequest(req.Method, import_url, req.Body)
	if err != nil {
		return nil, err
	}
	parsed.Header = req.Header
	return http.DefaultTransport.RoundTrip(parsed)
}
