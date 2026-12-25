// Package vehicleimagery gets car images from the Vehicle Imagery API: by
// brand, model and year, in factory paint colors and from every exterior angle.
//
//	client := vehicleimagery.New(os.Getenv("VI_API_KEY"))
//	image, err := client.ModelImage(ctx, "Volkswagen", "Golf", nil)
//	fmt.Println(image.ImageURL)
//
// The documentation of the API is at https://vehicleimagery.com/documentation.
package vehicleimagery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Version of this module, sent in the User-Agent header.
const Version = "1.0.0"

const defaultBaseURL = "https://api.vehicleimagery.com"

// Client talks to the API. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int
	wait       func(context.Context, time.Duration) error
}

// Option changes a setting of a [Client].
type Option func(*Client)

// WithBaseURL sends all requests to another address, for example a mock server.
func WithBaseURL(address string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(address, "/") }
}

// WithHTTPClient replaces the default client, which has a timeout of 30 seconds.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) { c.httpClient = client }
}

// WithMaxRetries sets how often a request is repeated after a network problem,
// status 429 or status 5xx. The default is 2.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// New returns a client that uses the given API key.
func New(apiKey string, options ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		maxRetries: 2,
		wait:       sleep,
	}
	for _, option := range options {
		option(c)
	}
	return c
}

// Car names one car of the catalog.
type Car struct {
	Brand   string
	Model   string
	Year    int
	Variant string // body variant, for example "Hatchback"
	Trim    string
}

func (c Car) path(rest ...string) []string {
	return append([]string{c.Brand, c.Model, strconv.Itoa(c.Year), c.Variant, c.Trim}, rest...)
}

// Brands lists all brands.
func (c *Client) Brands(ctx context.Context) ([]string, error) {
	return list[string](ctx, c, "brands", "brands")
}

// Models lists the models of a brand.
func (c *Client) Models(ctx context.Context, brand string) ([]string, error) {
	return list[string](ctx, c, "models", brand)
}

// Years lists the first year of every generation of a model.
func (c *Client) Years(ctx context.Context, brand, model string) ([]int, error) {
	return list[int](ctx, c, "years", brand, model)
}

// Variants lists the body variants of a model year, for example "Hatchback" and "Estate".
func (c *Client) Variants(ctx context.Context, brand, model string, year int) ([]string, error) {
	return list[string](ctx, c, "variants", brand, model, strconv.Itoa(year))
}

// Trims lists the trims of a body variant.
func (c *Client) Trims(ctx context.Context, brand, model string, year int, variant string) ([]string, error) {
	return list[string](ctx, c, "trims", brand, model, strconv.Itoa(year), variant)
}

// Colors lists the names of the paint colors of a car.
func (c *Client) Colors(ctx context.Context, car Car) ([]string, error) {
	return list[string](ctx, c, "colors", car.path("colors")...)
}

// Views reports which camera views exist for a car.
func (c *Client) Views(ctx context.Context, car Car) (map[string]bool, error) {
	var answer struct {
		Views map[string]bool `json:"views"`
	}
	err := c.get(ctx, &answer, nil, car.path()...)
	return answer.Views, err
}

// SearchResult is one hit of [Client.Search].
type SearchResult struct {
	Brand string  `json:"brand"`
	Model string  `json:"model"`
	Score float64 `json:"score"` // 1 is an exact match
}

// Search finds brands and models that match a text, best match first.
// A limit of 0 leaves the number of results to the API.
func (c *Client) Search(ctx context.Context, text string, limit int) ([]SearchResult, error) {
	query := url.Values{"q": {text}}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	var answer struct {
		Results []SearchResult `json:"results"`
	}
	err := c.get(ctx, &answer, query, "search")
	return answer.Results, err
}

// Do sends a GET request to any path of the API, for example "/api/options",
// and decodes the JSON answer into out.
func (c *Client) Do(ctx context.Context, path string, query url.Values, out any) error {
	address := c.baseURL + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	for attempt := 0; ; attempt++ {
		body, err := c.send(ctx, address)
		if err == nil {
			if err := json.Unmarshal(body, out); err != nil {
				return fmt.Errorf("vehicleimagery: unexpected answer: %w", err)
			}
			return nil
		}
		if attempt >= c.maxRetries || !retryable(err) || ctx.Err() != nil {
			return err
		}
		pause := min(8*time.Second, 500*time.Millisecond<<attempt)
		if err := c.wait(ctx, pause/2+time.Duration(rand.Int63n(int64(pause/2)))); err != nil {
			return err
		}
	}
}

func (c *Client) send(ctx context.Context, address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("x-api-key", c.apiKey)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "vehicleimagery-go/"+Version)
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, newError(response.StatusCode, body)
	}
	return body, nil
}

func (c *Client) get(ctx context.Context, out any, query url.Values, segments ...string) error {
	escaped := make([]string, len(segments))
	for i, segment := range segments {
		escaped[i] = url.PathEscape(segment)
	}
	var raw json.RawMessage
	if err := c.Do(ctx, "/api/"+strings.Join(escaped, "/"), query, &raw); err != nil {
		return err
	}
	// The API wraps a car in a list with one entry.
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		var entries []json.RawMessage
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("vehicleimagery: unexpected answer: %w", err)
		}
		if len(entries) == 0 {
			return nil
		}
		raw = entries[0]
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("vehicleimagery: unexpected answer: %w", err)
	}
	return nil
}

func list[T any](ctx context.Context, c *Client, field string, segments ...string) ([]T, error) {
	var answer map[string]json.RawMessage
	if err := c.get(ctx, &answer, nil, segments...); err != nil {
		return nil, err
	}
	var values []T
	if raw, ok := answer[field]; ok {
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, fmt.Errorf("vehicleimagery: unexpected answer: %w", err)
		}
	}
	return values, nil
}

func sleep(ctx context.Context, pause time.Duration) error {
	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
