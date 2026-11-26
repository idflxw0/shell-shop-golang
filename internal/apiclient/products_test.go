package apiclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const keyboardJSON = `{"id":5,"business_id":"PDT-SF8X26","name":"Keyboard","description":"Clicky","category":"Hardware",
	"price_ht_cents":8333,"price_ttc_cents":10000,"created_at":"2026-11-22T10:00:00Z"}`

func int64p(v int64) *int64 { return &v }

func TestSearchProductsBuildsTheQueryAndDecodesTheProducts(t *testing.T) {
	var gotPath string
	var gotQuery map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query()
		w.Write([]byte(`{"products":[` + keyboardJSON + `]}`))
	}))
	defer server.Close()

	products, err := New(server.URL).SearchProducts(context.Background(), ProductSearch{
		Q: "key & board", Category: "Hardware", MinPriceTTC: int64p(1000), MaxPriceTTC: int64p(20000),
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotPath != "/products/search" {
		t.Errorf("path: %s", gotPath)
	}
	want := map[string]string{"q": "key & board", "category": "Hardware", "min_price": "1000", "max_price": "20000"}
	for k, v := range want {
		if len(gotQuery[k]) != 1 || gotQuery[k][0] != v {
			t.Errorf("query %s: got %v, want %q (special characters must be escaped)", k, gotQuery[k], v)
		}
	}

	if len(products) != 1 {
		t.Fatalf("got %d products", len(products))
	}
	p := products[0]
	if p.ID != 5 || p.BusinessID != "PDT-SF8X26" || p.Name != "Keyboard" || p.PriceHTCents != 8333 || p.PriceTTCCents != 10000 || p.Category != "Hardware" {
		t.Errorf("product: %+v", p)
	}
	if p.CreatedAt.Year() != 2026 {
		t.Errorf("created_at was not decoded: %v", p.CreatedAt)
	}
}

func TestSearchProductsWithoutCriteriaSendsNoQuery(t *testing.T) {
	var gotURI string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		w.Write([]byte(`{"products":[]}`))
	}))
	defer server.Close()

	products, err := New(server.URL).SearchProducts(context.Background(), ProductSearch{})
	if err != nil || len(products) != 0 {
		t.Errorf("got %v, %v", products, err)
	}
	if gotURI != "/products/search" {
		t.Errorf("URI: %q, want no query string", gotURI)
	}
}

func TestSearchProductsOnlySendsTheGivenPrices(t *testing.T) {
	var gotQuery map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Write([]byte(`{"products":[]}`))
	}))
	defer server.Close()

	// A zero is a real bound (free products), so it must be sent.
	if _, err := New(server.URL).SearchProducts(context.Background(), ProductSearch{MinPriceTTC: int64p(0)}); err != nil {
		t.Fatal(err)
	}
	if gotQuery["min_price"][0] != "0" {
		t.Errorf("a minimum of 0 must be sent: %v", gotQuery)
	}
	if _, ok := gotQuery["max_price"]; ok {
		t.Errorf("an absent bound must not be sent: %v", gotQuery)
	}
}

func TestSearchProductsReportsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"missing bearer token"}`))
	}))
	defer server.Close()

	products, err := New(server.URL).SearchProducts(context.Background(), ProductSearch{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 401 || products != nil {
		t.Errorf("got %v, %v", products, err)
	}
}

func TestGetProduct(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Write([]byte(keyboardJSON))
	}))
	defer server.Close()

	p, err := New(server.URL).GetProduct(context.Background(), "PDT-SF8X26")
	if err != nil || p.Name != "Keyboard" || gotPath != "/products/PDT-SF8X26" {
		t.Errorf("got %+v, %v, path %s", p, err, gotPath)
	}
}

func TestGetProductNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer server.Close()

	p, err := New(server.URL).GetProduct(context.Background(), "PDT-NOPE00")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || p != (Product{}) {
		t.Errorf("got %+v, %v", p, err)
	}
}

func TestGetProductEscapesTheID(t *testing.T) {
	var gotURI string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.EscapedPath()
		w.Write([]byte(keyboardJSON))
	}))
	defer server.Close()

	New(server.URL).GetProduct(context.Background(), "a/b?c")
	if gotURI != "/products/a%2Fb%3Fc" {
		t.Errorf("an id with special characters must stay one path segment, got %q", gotURI)
	}
}
