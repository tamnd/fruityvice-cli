package fruityvice

import (
	"context"
	"fmt"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the fruityvice kit driver. It carries no state; the per-run
// client is built by the factory Register hands to kit.
type Domain struct{}

// Info describes the scheme, hostnames, and the identity used in help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "fruityvice",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "fruityvice",
			Short:  "A command line for Fruityvice.",
			Long: `A command line for Fruityvice.

fruityvice reads public fruit data from fruityvice.com over plain HTTPS,
shapes it into clean records, and prints output that pipes into the rest of your
tools. No API key, nothing to run alongside it.

List all 49 fruits, fetch one by name, or filter by plant family, genus, or order.`,
			Site: Host,
			Repo: "https://github.com/tamnd/fruityvice-cli",
		},
	}
}

// Register installs the client factory and all operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "all", Group: "read", List: true,
		Summary: "List all fruits"}, allOp)

	kit.Handle(app, kit.OpMeta{Name: "fruit", Group: "read", Single: true,
		Summary: "Get a fruit by name", URIType: "fruit", Resolver: true,
		Args: []kit.Arg{{Name: "name", Help: "fruit name (e.g. apple, banana)"}}}, fruitOp)

	kit.Handle(app, kit.OpMeta{Name: "family", Group: "read", List: true,
		Summary: "List fruits by plant family",
		Args: []kit.Arg{{Name: "family", Help: "plant family (e.g. Rosaceae)"}}}, familyOp)

	kit.Handle(app, kit.OpMeta{Name: "genus", Group: "read", List: true,
		Summary: "List fruits by plant genus",
		Args: []kit.Arg{{Name: "genus", Help: "plant genus (e.g. Malus)"}}}, genusOp)

	kit.Handle(app, kit.OpMeta{Name: "order", Group: "read", List: true,
		Summary: "List fruits by plant order",
		Args: []kit.Arg{{Name: "order", Help: "plant order (e.g. Rosales)"}}}, orderOp)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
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
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- input structs ---

type allInput struct {
	Client *Client `kit:"inject"`
}

type fruitInput struct {
	Name   string  `kit:"arg" help:"fruit name (e.g. apple, banana)"`
	Client *Client `kit:"inject"`
}

type familyInput struct {
	Family string  `kit:"arg" help:"plant family (e.g. Rosaceae)"`
	Client *Client `kit:"inject"`
}

type genusInput struct {
	Genus  string  `kit:"arg" help:"plant genus (e.g. Malus)"`
	Client *Client `kit:"inject"`
}

type orderInput struct {
	Order  string  `kit:"arg" help:"plant order (e.g. Rosales)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func allOp(ctx context.Context, in allInput, emit func(*Fruit) error) error {
	fruits, err := in.Client.ListAll(ctx)
	if err != nil {
		return err
	}
	for i := range fruits {
		if err := emit(&fruits[i]); err != nil {
			return err
		}
	}
	return nil
}

func fruitOp(ctx context.Context, in fruitInput, emit func(*Fruit) error) error {
	f, err := in.Client.GetFruit(ctx, in.Name)
	if err != nil {
		if strings.Contains(err.Error(), "http 404") {
			return errs.NotFound("fruit %q not found", in.Name)
		}
		return err
	}
	return emit(f)
}

func familyOp(ctx context.Context, in familyInput, emit func(*Fruit) error) error {
	fruits, err := in.Client.ByFamily(ctx, in.Family)
	if err != nil {
		return err
	}
	for i := range fruits {
		if err := emit(&fruits[i]); err != nil {
			return err
		}
	}
	return nil
}

func genusOp(ctx context.Context, in genusInput, emit func(*Fruit) error) error {
	fruits, err := in.Client.ByGenus(ctx, in.Genus)
	if err != nil {
		return err
	}
	for i := range fruits {
		if err := emit(&fruits[i]); err != nil {
			return err
		}
	}
	return nil
}

func orderOp(ctx context.Context, in orderInput, emit func(*Fruit) error) error {
	fruits, err := in.Client.ByOrder(ctx, in.Order)
	if err != nil {
		return err
	}
	for i := range fruits {
		if err := emit(&fruits[i]); err != nil {
			return err
		}
	}
	return nil
}

// Classify turns a reference string into (type, id) without touching the network.
// A word-like string (fruit name) becomes ("fruit", input).
// A full fruityvice.com URL extracts the name from the path.
func (Domain) Classify(input string) (string, string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("empty fruityvice reference")
	}
	// Full URL: https://fruityvice.com/api/fruit/{name}
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		// Extract the last path segment as the fruit name.
		parts := strings.Split(strings.TrimRight(input, "/"), "/")
		name := parts[len(parts)-1]
		if name == "" {
			return "", "", errs.Usage("cannot determine fruit name from URL %q", input)
		}
		return "fruit", name, nil
	}
	return "fruit", input, nil
}

// Locate returns the live API URL for a (type, id) pair.
func (Domain) Locate(t, id string) (string, error) {
	switch t {
	case "fruit":
		return fmt.Sprintf("https://%s/api/fruit/%s", Host, id), nil
	default:
		return "", errs.Usage("fruityvice has no resource type %q", t)
	}
}
