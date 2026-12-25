package vehicleimagery

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"
)

const golf = `"id":943320027,"brand":"Volkswagen","model":"Golf","year":2024,"variant":"Hatchback","trim":"Life"`

var answers = map[string]string{
	"/api/brands":                                     `{"brands":["Land Rover","Volkswagen"]}`,
	"/api/Land Rover":                                 `[{"brand":"Land Rover","models":["Defender"]}]`,
	"/api/Volkswagen/Golf":                            `[{"years":[2019,2024]}]`,
	"/api/Volkswagen/Golf/2024":                       `[{"variants":["Hatchback"]}]`,
	"/api/Volkswagen/Golf/2024/Hatchback":             `[{"trims":["Life","Base"]}]`,
	"/api/Volkswagen/Golf/2024/Hatchback/Life":        `[{` + golf + `,"views":{"front":true,"rear":false}}]`,
	"/api/Volkswagen/Golf/2024/Hatchback/Life/colors": `[{"colors":["default","Arctic White"]}]`,
	"/api/Volkswagen/Golf/2024/Hatchback/Life/front_left": `[{` + golf + `,"view":"front_left","format":"webp",
		"settings":{"color":"default","color_id":0,"shadow":true},"image_url":"https://cdn.example/golf.webp","errornotes":["F04"]}]`,
	"/api/Volkswagen/Golf/image": `[{` + golf + `,"view":"front_left","settings":{"color_id":null},"image_url":"https://cdn.example/golf.webp"}]`,
	"/api/id/943320027/rear":     `[{` + golf + `,"view":"rear","image_url":"https://cdn.example/rear.webp"}]`,
	"/api/search":                `{"results":[{"brand":"Volkswagen","model":"Golf","score":1}]}`,
	"/api/errornotes":            `{"errornotes":{"F04":"Requested color not found"}}`,
	"/api/empty":                 `[]`,
	"/api/broken":                `<html>`,
}

type server struct {
	*httptest.Server
	requests []*http.Request
	failures []int
}

func start(t *testing.T) (*server, *Client) {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests = append(s.requests, r)
		status, body := http.StatusOK, answers[r.URL.Path]
		switch {
		case len(s.failures) > 0:
			status, body = s.failures[0], "busy"
			s.failures = s.failures[1:]
		case r.Header.Get("x-api-key") != "test-key":
			status, body = http.StatusUnauthorized, `{"error":"Invalid API Key"}`
		case body == "":
			status = http.StatusNotFound
			body = `{"error":"No data found","not_found":"model","alternatives":{"models":["Golf","Polo"]}}`
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	client := New("test-key", WithBaseURL(s.URL+"/"))
	client.wait = func(context.Context, time.Duration) error { return nil }
	return s, client
}

func check[T any](t *testing.T, want T) func(T, error) {
	t.Helper()
	return func(got T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestCatalog(t *testing.T) {
	s, c := start(t)
	ctx := context.Background()
	car := Car{"Volkswagen", "Golf", 2024, "Hatchback", "Life"}

	check(t, []string{"Land Rover", "Volkswagen"})(c.Brands(ctx))
	check(t, []string{"Defender"})(c.Models(ctx, "Land Rover"))
	if got := s.requests[1].URL.EscapedPath(); got != "/api/Land%20Rover" {
		t.Errorf("path %s", got)
	}
	check(t, []int{2019, 2024})(c.Years(ctx, "Volkswagen", "Golf"))
	check(t, []string{"Hatchback"})(c.Variants(ctx, "Volkswagen", "Golf", 2024))
	check(t, []string{"Life", "Base"})(c.Trims(ctx, "Volkswagen", "Golf", 2024, "Hatchback"))
	check(t, []string{"default", "Arctic White"})(c.Colors(ctx, car))
	check(t, map[string]bool{"front": true, "rear": false})(c.Views(ctx, car))
	check(t, []SearchResult{{"Volkswagen", "Golf", 1}})(c.Search(ctx, "golf", 1))
	if got := s.requests[len(s.requests)-1].URL.RawQuery; got != "limit=1&q=golf" {
		t.Errorf("query %s", got)
	}
}

func TestImages(t *testing.T) {
	s, c := start(t)
	ctx := context.Background()
	car := Car{"Volkswagen", "Golf", 2024, "Hatchback", "Life"}

	image, err := c.Image(ctx, car, "front_left", &ImageOptions{
		Color: "Nonsense", Width: 1200, Shadow: true, Extra: url.Values{"plate": {"blank"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if image.ImageURL != "https://cdn.example/golf.webp" || image.Car() != car || !image.Settings.Shadow {
		t.Errorf("image %+v", image)
	}
	if !reflect.DeepEqual(image.ErrorNotes, []string{"F04"}) {
		t.Errorf("notes %v", image.ErrorNotes)
	}
	want := url.Values{"color": {"Nonsense"}, "width": {"1200"}, "shadow": {"true"}, "plate": {"blank"}}
	if got := s.requests[0].URL.Query(); !reflect.DeepEqual(got, want) {
		t.Errorf("query %v", got)
	}

	image, err = c.ModelImage(ctx, "Volkswagen", "Golf", nil)
	if err != nil || image.Year != 2024 || image.Settings.ColorID != nil {
		t.Errorf("model image %+v, %v", image, err)
	}
	if got := s.requests[1].URL.RawQuery; got != "" {
		t.Errorf("query %s", got)
	}
	image, err = c.ImageByID(ctx, 943320027, "rear", nil)
	if err != nil || image.View != "rear" {
		t.Errorf("image by id %+v, %v", image, err)
	}
	check(t, map[string]string{"F04": "Requested color not found"})(c.ErrorNotes(ctx))
}

func TestHeaders(t *testing.T) {
	s, c := start(t)
	if _, err := c.Brands(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := s.requests[0].Header.Get("User-Agent"); got != "vehicleimagery-go/"+Version {
		t.Errorf("user agent %s", got)
	}
}

func TestErrors(t *testing.T) {
	s, c := start(t)
	ctx := context.Background()

	_, err := c.Years(ctx, "Volkswagen", "Gulf")
	var e *Error
	if !errors.As(err, &e) || !IsNotFound(err) || e.NotFound != "model" {
		t.Fatalf("error %v", err)
	}
	if !reflect.DeepEqual(e.Alternatives, []string{"Golf", "Polo"}) {
		t.Errorf("alternatives %v", e.Alternatives)
	}
	if len(s.requests) != 1 {
		t.Errorf("a 404 was repeated: %d requests", len(s.requests))
	}

	_, err = New("wrong", WithBaseURL(s.URL)).Brands(ctx)
	if !errors.As(err, &e) || e.StatusCode != http.StatusUnauthorized || IsNotFound(err) {
		t.Errorf("error %v", err)
	}
	if err := c.Do(ctx, "/api/broken", nil, &struct{}{}); err == nil {
		t.Error("broken JSON was accepted")
	}
	if models, err := c.Models(ctx, "empty"); err != nil || len(models) != 0 {
		t.Errorf("empty answer: %v, %v", models, err)
	}
}

func TestRetries(t *testing.T) {
	s, c := start(t)
	ctx := context.Background()

	s.failures = []int{503, 429}
	if _, err := c.Brands(ctx); err != nil || len(s.requests) != 3 {
		t.Errorf("%d requests, %v", len(s.requests), err)
	}
	s.failures = []int{429, 429, 429}
	var e *Error
	if _, err := c.Brands(ctx); !errors.As(err, &e) || e.StatusCode != 429 || e.Message != "Too Many Requests" {
		t.Errorf("error %v", err)
	}

	pauses := 0
	offline := New("test-key", WithBaseURL("http://127.0.0.1:1"), WithMaxRetries(1), WithHTTPClient(&http.Client{}))
	offline.wait = func(context.Context, time.Duration) error { pauses++; return nil }
	if _, err := offline.Brands(ctx); err == nil || pauses != 1 {
		t.Errorf("%d pauses, %v", pauses, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.Brands(cancelled); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
	if err := sleep(cancelled, time.Minute); !errors.Is(err, context.Canceled) {
		t.Errorf("sleep %v", err)
	}
}
