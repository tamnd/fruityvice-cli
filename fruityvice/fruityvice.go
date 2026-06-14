// Package fruityvice is the library behind the fruityvice command line:
// the HTTP client, request shaping, and typed data models for fruityvice.com.
//
// The Client sets a real User-Agent, paces requests, and retries transient
// failures (429 and 5xx) with exponential backoff. Five operations are
// provided: list all fruits, get by name, list by family, list by genus,
// and list by order.
package fruityvice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Host is the site this client talks to.
const Host = "fruityvice.com"

// Config holds tunable knobs for the HTTP client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns sensible defaults for production use.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://fruityvice.com",
		UserAgent: "fruityvice-cli/0.1.0 (github.com/tamnd/fruityvice-cli)",
		Rate:      100 * time.Millisecond,
		Retries:   3,
		Timeout:   15 * time.Second,
	}
}

// Client talks to fruityvice.com over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Fruit is the output record for all operations. Nutritional fields are
// flattened from the API's nested nutritions object so they are directly
// accessible to --fields, --template, and table rendering.
type Fruit struct {
	ID            int     `kit:"id" json:"id"`
	Name          string  `json:"name"`
	Family        string  `json:"family"`
	Genus         string  `json:"genus"`
	Order         string  `json:"order"`
	Calories      float64 `json:"calories"`
	Fat           float64 `json:"fat"`
	Sugar         float64 `json:"sugar"`
	Carbohydrates float64 `json:"carbohydrates"`
	Protein       float64 `json:"protein"`
}

// wireFruit is the JSON shape the API returns. The nested nutritions object is
// flattened into Fruit by toFruit.
type wireFruit struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Family string `json:"family"`
	Genus  string `json:"genus"`
	Order  string `json:"order"`
	Nutritions struct {
		Calories      float64 `json:"calories"`
		Fat           float64 `json:"fat"`
		Sugar         float64 `json:"sugar"`
		Carbohydrates float64 `json:"carbohydrates"`
		Protein       float64 `json:"protein"`
	} `json:"nutritions"`
}

func (w wireFruit) toFruit() Fruit {
	return Fruit{
		ID: w.ID, Name: w.Name, Family: w.Family, Genus: w.Genus, Order: w.Order,
		Calories: w.Nutritions.Calories, Fat: w.Nutritions.Fat, Sugar: w.Nutritions.Sugar,
		Carbohydrates: w.Nutritions.Carbohydrates, Protein: w.Nutritions.Protein,
	}
}

// ListAll returns all fruits the API knows about.
func (c *Client) ListAll(ctx context.Context) ([]Fruit, error) {
	b, err := c.get(ctx, c.cfg.BaseURL+"/api/fruit/all")
	if err != nil {
		return nil, err
	}
	var wires []wireFruit
	if err := json.Unmarshal(b, &wires); err != nil {
		return nil, fmt.Errorf("decode all fruits: %w", err)
	}
	fruits := make([]Fruit, len(wires))
	for i, w := range wires {
		fruits[i] = w.toFruit()
	}
	return fruits, nil
}

// GetFruit returns the fruit with the given name. The name is lowercased before
// the request because the API accepts any case but lowercase is canonical.
func (c *Client) GetFruit(ctx context.Context, name string) (*Fruit, error) {
	rawURL := c.cfg.BaseURL + "/api/fruit/" + strings.ToLower(name)
	b, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var w wireFruit
	if err := json.Unmarshal(b, &w); err != nil {
		return nil, fmt.Errorf("decode fruit %q: %w", name, err)
	}
	f := w.toFruit()
	return &f, nil
}

// ByFamily returns fruits that belong to the given plant family (e.g. Rosaceae).
func (c *Client) ByFamily(ctx context.Context, family string) ([]Fruit, error) {
	return c.listBy(ctx, "family", family)
}

// ByGenus returns fruits that belong to the given plant genus (e.g. Malus).
func (c *Client) ByGenus(ctx context.Context, genus string) ([]Fruit, error) {
	return c.listBy(ctx, "genus", genus)
}

// ByOrder returns fruits that belong to the given plant order (e.g. Rosales).
func (c *Client) ByOrder(ctx context.Context, order string) ([]Fruit, error) {
	return c.listBy(ctx, "order", order)
}

// listBy fetches /api/fruit/{field}/{value} and decodes the JSON array.
func (c *Client) listBy(ctx context.Context, field, value string) ([]Fruit, error) {
	rawURL := c.cfg.BaseURL + "/api/fruit/" + field + "/" + value
	b, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var wires []wireFruit
	if err := json.Unmarshal(b, &wires); err != nil {
		return nil, fmt.Errorf("decode fruits by %s %q: %w", field, value, err)
	}
	fruits := make([]Fruit, len(wires))
	for i, w := range wires {
		fruits[i] = w.toFruit()
	}
	return fruits, nil
}

// get fetches rawURL and returns the response body. It paces and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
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
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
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
