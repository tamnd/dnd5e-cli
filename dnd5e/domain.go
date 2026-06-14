package dnd5e

import (
	"context"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes the D&D 5e API as a kit Domain: a driver that a multi-domain
// host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/dnd5e-cli/dnd5e"
//
// exactly as a database/sql program enables a driver with `import _
// "github.com/lib/pq"`. The init below registers it; the host then dereferences
// dnd5e:// URIs by routing to the operations Register installs. The same
// Domain also builds the standalone dnd5e binary (see cli.NewApp), so the
// binary and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the dnd5e driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against, and
// the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "dnd5e",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "dnd5e",
			Short:  "A command line for the D&D 5th Edition API.",
			Long: `A command line for the D&D 5th Edition API (www.dnd5eapi.co).

dnd5e reads public D&D 5e data over plain HTTPS, shapes it into
clean records, and prints output that pipes into the rest of your tools. No API
key, nothing to run alongside it.`,
			Site: Host,
			Repo: "https://github.com/tamnd/dnd5e-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// spells: list all spells
	kit.Handle(app, kit.OpMeta{Name: "spells", Group: "read", List: true,
		Summary: "List D&D 5e spells"}, listSpells)

	// spell: single spell by index
	kit.Handle(app, kit.OpMeta{Name: "spell", Group: "read", Single: true,
		Summary: "Fetch a spell by index", URIType: "spell", Resolver: true,
		Args: []kit.Arg{{Name: "index", Help: "spell index (e.g. fireball, cure-wounds)"}}}, getSpell)

	// monsters: list all monsters
	kit.Handle(app, kit.OpMeta{Name: "monsters", Group: "read", List: true,
		Summary: "List D&D 5e monsters"}, listMonsters)

	// monster: single monster by index
	kit.Handle(app, kit.OpMeta{Name: "monster", Group: "read", Single: true,
		Summary: "Fetch a monster by index", URIType: "monster", Resolver: true,
		Args: []kit.Arg{{Name: "index", Help: "monster index (e.g. goblin, dragon)"}}}, getMonster)

	// classes: list all character classes
	kit.Handle(app, kit.OpMeta{Name: "classes", Group: "read", List: true,
		Summary: "List D&D 5e character classes"}, listClasses)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := NewClient()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.HTTP.Timeout = cfg.Timeout
	}
	return c, nil
}

// --- inputs ---

type spellsInput struct {
	Limit  int     `kit:"flag,inherit" help:"max results" default:"20"`
	Client *Client `kit:"inject"`
}

type spellInput struct {
	Index  string  `kit:"arg" help:"spell index (e.g. fireball, cure-wounds)"`
	Client *Client `kit:"inject"`
}

type monstersInput struct {
	Limit  int     `kit:"flag,inherit" help:"max results" default:"20"`
	Client *Client `kit:"inject"`
}

type monsterInput struct {
	Index  string  `kit:"arg" help:"monster index (e.g. goblin, dragon)"`
	Client *Client `kit:"inject"`
}

type classesInput struct {
	Client *Client `kit:"inject"`
}

// --- handlers ---

func listSpells(ctx context.Context, in spellsInput, emit func(ListItem) error) error {
	items, err := in.Client.ListSpells(ctx, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func getSpell(ctx context.Context, in spellInput, emit func(*Spell) error) error {
	s, err := in.Client.GetSpell(ctx, in.Index)
	if err != nil {
		return mapErr(err)
	}
	return emit(s)
}

func listMonsters(ctx context.Context, in monstersInput, emit func(ListItem) error) error {
	items, err := in.Client.ListMonsters(ctx, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func getMonster(ctx context.Context, in monsterInput, emit func(*Monster) error) error {
	m, err := in.Client.GetMonster(ctx, in.Index)
	if err != nil {
		return mapErr(err)
	}
	return emit(m)
}

func listClasses(ctx context.Context, in classesInput, emit func(ListItem) error) error {
	items, err := in.Client.ListClasses(ctx)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver: the URI-native string functions, pure and network-free ---

// Classify turns any accepted input into the canonical (type, id), so `ant
// resolve` and `ant url` need no network.
//
// Heuristic: if the id matches a known class name → class; otherwise → spell
// (spells are far more numerous and include both all-letter names like
// "fireball" and hyphenated names like "cure-wounds").
func (Domain) Classify(input string) (uriType, id string, err error) {
	id = extractID(input)
	if id == "" {
		return "", "", errs.Usage("unrecognized dnd5e reference: %q", input)
	}
	if looksLikeClass(id) {
		return "class", id, nil
	}
	return "spell", id, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "spell":
		return apiBase + "/spells/" + id, nil
	case "monster":
		return apiBase + "/monsters/" + id, nil
	case "class":
		return apiBase + "/classes/" + id, nil
	default:
		return "", errs.Usage("dnd5e has no resource type %q", uriType)
	}
}

// --- helpers ---

// extractID pulls the bare index out of any accepted reference:
// a full dnd5eapi.co URL, a dnd5e:// URI, or a bare index.
func extractID(input string) string {
	input = strings.TrimSpace(input)
	// Full https URL
	if strings.HasPrefix(input, "https://") || strings.HasPrefix(input, "http://") {
		// strip everything up to last "/"
		parts := strings.Split(input, "/")
		if len(parts) > 0 {
			last := parts[len(parts)-1]
			if last != "" {
				return last
			}
		}
		return ""
	}
	// dnd5e:// URI
	if strings.HasPrefix(input, "dnd5e://") {
		input = strings.TrimPrefix(input, "dnd5e://")
		// type/id form
		if idx := strings.Index(input, "/"); idx >= 0 {
			return input[idx+1:]
		}
		return input
	}
	// /api/2014/spells/fireball style
	if strings.HasPrefix(input, "/api/") {
		parts := strings.Split(strings.Trim(input, "/"), "/")
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
	}
	return strings.Trim(input, "/")
}

// knownClasses is the set of D&D 5e class indices for Classify heuristics.
var knownClasses = map[string]bool{
	"barbarian": true, "bard": true, "cleric": true, "druid": true,
	"fighter": true, "monk": true, "paladin": true, "ranger": true,
	"rogue": true, "sorcerer": true, "warlock": true, "wizard": true,
}

// looksLikeClass returns true if the id matches a known class index.
func looksLikeClass(id string) bool {
	return knownClasses[strings.ToLower(id)]
}

// mapErr converts a library error into the kit error kind that carries the right
// exit code.
func mapErr(err error) error {
	return err
}
