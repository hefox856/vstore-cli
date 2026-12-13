package main

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestCosine(t *testing.T) {
	score, err := Cosine([]float64{1, 0}, []float64{1, 0})
	if err != nil || math.Abs(score-1) > 1e-9 {
		t.Fatalf("score=%v err=%v", score, err)
	}
	if _, err := Cosine([]float64{1, 0}, []float64{1}); err == nil {
		t.Fatal("expected dimension error")
	}
}

func TestStorePutSearchDelete(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.json"))
	if err := store.Put(Vector{ID: "a", Values: []float64{1, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(Vector{ID: "b", Values: []float64{0, 1}}); err != nil {
		t.Fatal(err)
	}
	results, err := Search([]Vector{
		{ID: "a", Values: []float64{1, 0}},
		{ID: "b", Values: []float64{0, 1}},
	}, []float64{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Vector.ID != "a" {
		t.Fatalf("unexpected results: %#v", results)
	}
	if _, err := store.Get("b"); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get("a"); !errors.Is(err, errNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestFetchVector(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Vector{ID: "remote", Values: []float64{0.5, 0.5}})
	}))
	defer server.Close()
	vector, err := fetchVector(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if vector.ID != "remote" || len(vector.Values) != 2 {
		t.Fatalf("unexpected vector: %#v", vector)
	}
}
