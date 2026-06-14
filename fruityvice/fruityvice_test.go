package fruityvice_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/fruityvice-cli/fruityvice"
)

func newTestClient(ts *httptest.Server) *fruityvice.Client {
	cfg := fruityvice.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return fruityvice.NewClient(cfg)
}

const mockAllResponse = `[
  {"id":6,"name":"Apple","family":"Rosaceae","genus":"Malus","order":"Rosales",
   "nutritions":{"calories":52,"fat":0.4,"sugar":10.3,"carbohydrates":11.4,"protein":0.3}},
  {"id":31,"name":"Banana","family":"Musaceae","genus":"Musa","order":"Zingiberales",
   "nutritions":{"calories":96,"fat":0.2,"sugar":17.2,"carbohydrates":22.0,"protein":1.0}}
]`

const mockFruitResponse = `{"id":6,"name":"Apple","family":"Rosaceae","genus":"Malus","order":"Rosales",
  "nutritions":{"calories":52,"fat":0.4,"sugar":10.3,"carbohydrates":11.4,"protein":0.3}}`

const mockFamilyResponse = `[
  {"id":6,"name":"Apple","family":"Rosaceae","genus":"Malus","order":"Rosales",
   "nutritions":{"calories":52,"fat":0.4,"sugar":10.3,"carbohydrates":11.4,"protein":0.3}},
  {"id":3,"name":"Pear","family":"Rosaceae","genus":"Pyrus","order":"Rosales",
   "nutritions":{"calories":57,"fat":0.1,"sugar":10.0,"carbohydrates":15.0,"protein":0.4}}
]`

const mockGenusResponse = `[
  {"id":6,"name":"Apple","family":"Rosaceae","genus":"Malus","order":"Rosales",
   "nutritions":{"calories":52,"fat":0.4,"sugar":10.3,"carbohydrates":11.4,"protein":0.3}}
]`

const mockOrderResponse = `[
  {"id":6,"name":"Apple","family":"Rosaceae","genus":"Malus","order":"Rosales",
   "nutritions":{"calories":52,"fat":0.4,"sugar":10.3,"carbohydrates":11.4,"protein":0.3}},
  {"id":3,"name":"Pear","family":"Rosaceae","genus":"Pyrus","order":"Rosales",
   "nutritions":{"calories":57,"fat":0.1,"sugar":10.0,"carbohydrates":15.0,"protein":0.4}}
]`

func TestListAllParsesAll(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockAllResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	fruits, err := c.ListAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(fruits) != 2 {
		t.Fatalf("len(fruits) = %d, want 2", len(fruits))
	}
	if fruits[0].Name != "Apple" {
		t.Errorf("fruits[0].Name = %q, want Apple", fruits[0].Name)
	}
	if fruits[1].Name != "Banana" {
		t.Errorf("fruits[1].Name = %q, want Banana", fruits[1].Name)
	}
	if fruits[0].Calories != 52 {
		t.Errorf("fruits[0].Calories = %g, want 52", fruits[0].Calories)
	}
}

func TestGetFruitParsesOne(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockFruitResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	f, err := c.GetFruit(context.Background(), "apple")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "Apple" {
		t.Errorf("f.Name = %q, want Apple", f.Name)
	}
	if f.Family != "Rosaceae" {
		t.Errorf("f.Family = %q, want Rosaceae", f.Family)
	}
	if f.Calories != 52 {
		t.Errorf("f.Calories = %g, want 52", f.Calories)
	}
	if f.Sugar != 10.3 {
		t.Errorf("f.Sugar = %g, want 10.3", f.Sugar)
	}
}

func TestGetFruitPathLowercased(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockFruitResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.GetFruit(context.Background(), "Apple")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/fruit/apple" {
		t.Errorf("path = %q, want /api/fruit/apple", gotPath)
	}
}

func TestByFamilyParsesArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockFamilyResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	fruits, err := c.ByFamily(context.Background(), "Rosaceae")
	if err != nil {
		t.Fatal(err)
	}
	if len(fruits) != 2 {
		t.Fatalf("len(fruits) = %d, want 2", len(fruits))
	}
	if fruits[0].Family != "Rosaceae" {
		t.Errorf("fruits[0].Family = %q, want Rosaceae", fruits[0].Family)
	}
}

func TestByGenusParsesArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockGenusResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	fruits, err := c.ByGenus(context.Background(), "Malus")
	if err != nil {
		t.Fatal(err)
	}
	if len(fruits) != 1 {
		t.Fatalf("len(fruits) = %d, want 1", len(fruits))
	}
	if fruits[0].Genus != "Malus" {
		t.Errorf("fruits[0].Genus = %q, want Malus", fruits[0].Genus)
	}
}

func TestByOrderParsesArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockOrderResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	fruits, err := c.ByOrder(context.Background(), "Rosales")
	if err != nil {
		t.Fatal(err)
	}
	if len(fruits) != 2 {
		t.Fatalf("len(fruits) = %d, want 2", len(fruits))
	}
	if fruits[0].Order != "Rosales" {
		t.Errorf("fruits[0].Order = %q, want Rosales", fruits[0].Order)
	}
}

func TestSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		if ua == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockAllResponse)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.ListAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}

func TestRetryOn503(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, mockAllResponse)
	}))
	defer srv.Close()

	cfg := fruityvice.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := fruityvice.NewClient(cfg)

	start := time.Now()
	_, err := c.ListAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}
