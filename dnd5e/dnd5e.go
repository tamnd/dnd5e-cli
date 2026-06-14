// Package dnd5e is the library behind the dnd5e command line:
// the HTTP client, request shaping, and the typed data models for the
// D&D 5th Edition API (www.dnd5eapi.co).
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries the
// transient failures (429 and 5xx) that any public API throws under load.
// Build your endpoint calls and JSON decoding on top of it.
package dnd5e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to the D&D 5e API.
const DefaultUserAgent = "dnd5e/dev (+https://github.com/tamnd/dnd5e-cli)"

// Host is the site this client talks to.
const Host = "www.dnd5eapi.co"

// BaseURL is the root every request is built from.
const BaseURL = "https://" + Host

// apiBase is the versioned API path prefix.
const apiBase = BaseURL + "/api/2014"

// Client talks to the D&D 5e API over HTTP.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	// Rate is the minimum gap between requests. Zero means no pacing.
	Rate    time.Duration
	Retries int

	last time.Time
}

// NewClient returns a Client with sensible defaults: a 30s timeout, a 200ms
// minimum gap between requests, and five retries on transient errors.
func NewClient() *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   5,
	}
}

// Get fetches url and returns the response body. It paces and retries according
// to the client's settings. The caller owns nothing extra; the body is read
// fully and closed here.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace blocks until at least Rate has passed since the previous request.
func (c *Client) pace() {
	if c.Rate <= 0 {
		return
	}
	if wait := c.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// --- output types ---

// ListItem is a brief record returned by list endpoints.
type ListItem struct {
	Index string `kit:"id" json:"index"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

// Spell holds the details for a single D&D 5e spell.
type Spell struct {
	Index       string   `kit:"id" json:"index"`
	Name        string   `json:"name"`
	Level       int      `json:"level"`
	School      string   `json:"school_name"`
	CastingTime string   `json:"casting_time"`
	Range       string   `json:"range"`
	Duration    string   `json:"duration"`
	Description []string `json:"desc"`
	Components  []string `json:"components"`
	Classes     []string `json:"class_names"`
}

// Monster holds the stat block for a single D&D 5e monster.
type Monster struct {
	Index           string  `kit:"id" json:"index"`
	Name            string  `json:"name"`
	Size            string  `json:"size"`
	Type            string  `json:"type"`
	Alignment       string  `json:"alignment"`
	HitPoints       int     `json:"hit_points"`
	ArmorClass      int     `json:"armor_class"`
	ChallengeRating float64 `json:"challenge_rating"`
	Strength        int     `json:"strength"`
	Dexterity       int     `json:"dexterity"`
	Constitution    int     `json:"constitution"`
	Intelligence    int     `json:"intelligence"`
	Wisdom          int     `json:"wisdom"`
	Charisma        int     `json:"charisma"`
}

// Class holds the brief record for a D&D 5e character class.
type Class struct {
	Index  string `kit:"id" json:"index"`
	Name   string `json:"name"`
	HitDie int    `json:"hit_die"`
}

// --- wire types ---

type wireListResponse struct {
	Count   int        `json:"count"`
	Results []ListItem `json:"results"`
}

type wireSpell struct {
	Index  string `json:"index"`
	Name   string `json:"name"`
	Level  int    `json:"level"`
	School struct {
		Name string `json:"name"`
	} `json:"school"`
	CastingTime string   `json:"casting_time"`
	Range       string   `json:"range"`
	Duration    string   `json:"duration"`
	Desc        []string `json:"desc"`
	Components  []string `json:"components"`
	Classes     []struct {
		Name string `json:"name"`
	} `json:"classes"`
}

type wireMonster struct {
	Index      string `json:"index"`
	Name       string `json:"name"`
	Size       string `json:"size"`
	Type       string `json:"type"`
	Alignment  string `json:"alignment"`
	HitPoints  int    `json:"hit_points"`
	ArmorClass []struct {
		Value int `json:"value"`
	} `json:"armor_class"`
	ChallengeRating float64 `json:"challenge_rating"`
	Strength        int     `json:"strength"`
	Dexterity       int     `json:"dexterity"`
	Constitution    int     `json:"constitution"`
	Intelligence    int     `json:"intelligence"`
	Wisdom          int     `json:"wisdom"`
	Charisma        int     `json:"charisma"`
}

// --- client methods ---

// ListSpells returns a list of all spells, truncated to limit items.
func (c *Client) ListSpells(ctx context.Context, limit int) ([]ListItem, error) {
	body, err := c.Get(ctx, apiBase+"/spells")
	if err != nil {
		return nil, err
	}
	var resp wireListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse spells list: %w", err)
	}
	items := resp.Results
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

// GetSpell fetches full details for a single spell by its index.
func (c *Client) GetSpell(ctx context.Context, index string) (*Spell, error) {
	index = strings.TrimSpace(index)
	body, err := c.Get(ctx, apiBase+"/spells/"+index)
	if err != nil {
		return nil, err
	}
	var ws wireSpell
	if err := json.Unmarshal(body, &ws); err != nil {
		return nil, fmt.Errorf("parse spell: %w", err)
	}
	s := &Spell{
		Index:       ws.Index,
		Name:        ws.Name,
		Level:       ws.Level,
		School:      ws.School.Name,
		CastingTime: ws.CastingTime,
		Range:       ws.Range,
		Duration:    ws.Duration,
		Description: ws.Desc,
		Components:  ws.Components,
	}
	for _, cls := range ws.Classes {
		s.Classes = append(s.Classes, cls.Name)
	}
	return s, nil
}

// ListMonsters returns a list of all monsters, truncated to limit items.
func (c *Client) ListMonsters(ctx context.Context, limit int) ([]ListItem, error) {
	body, err := c.Get(ctx, apiBase+"/monsters")
	if err != nil {
		return nil, err
	}
	var resp wireListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse monsters list: %w", err)
	}
	items := resp.Results
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

// GetMonster fetches full stats for a single monster by its index.
func (c *Client) GetMonster(ctx context.Context, index string) (*Monster, error) {
	index = strings.TrimSpace(index)
	body, err := c.Get(ctx, apiBase+"/monsters/"+index)
	if err != nil {
		return nil, err
	}
	var wm wireMonster
	if err := json.Unmarshal(body, &wm); err != nil {
		return nil, fmt.Errorf("parse monster: %w", err)
	}
	ac := 0
	if len(wm.ArmorClass) > 0 {
		ac = wm.ArmorClass[0].Value
	}
	return &Monster{
		Index:           wm.Index,
		Name:            wm.Name,
		Size:            wm.Size,
		Type:            wm.Type,
		Alignment:       wm.Alignment,
		HitPoints:       wm.HitPoints,
		ArmorClass:      ac,
		ChallengeRating: wm.ChallengeRating,
		Strength:        wm.Strength,
		Dexterity:       wm.Dexterity,
		Constitution:    wm.Constitution,
		Intelligence:    wm.Intelligence,
		Wisdom:          wm.Wisdom,
		Charisma:        wm.Charisma,
	}, nil
}

// ListClasses returns all character classes.
func (c *Client) ListClasses(ctx context.Context) ([]ListItem, error) {
	body, err := c.Get(ctx, apiBase+"/classes")
	if err != nil {
		return nil, err
	}
	var resp wireListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse classes list: %w", err)
	}
	return resp.Results, nil
}
