package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var errNotFound = errors.New("vector not found")

type Vector struct {
	ID     string    `json:"id"`
	Values []float64 `json:"values"`
}

type Result struct {
	Vector Vector  `json:"vector"`
	Score  float64 `json:"score"`
}

type Store struct {
	Path string
}

func NewStore(path string) *Store { return &Store{Path: path} }

func (s *Store) Load() ([]Vector, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return []Vector{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return []Vector{}, nil
	}
	var vectors []Vector
	if err := json.Unmarshal(data, &vectors); err != nil {
		return nil, fmt.Errorf("decode store: %w", err)
	}
	return vectors, nil
}

func (s *Store) Save(vectors []Vector) error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(vectors, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".vstore-*.json")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, s.Path)
}

func validateValues(values []float64) error {
	if len(values) == 0 {
		return errors.New("values must not be empty")
	}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return errors.New("values must be finite")
		}
	}
	return nil
}

func validateVector(v Vector) error {
	if strings.TrimSpace(v.ID) == "" {
		return errors.New("id is required")
	}
	return validateValues(v.Values)
}

func (s *Store) Put(v Vector) error {
	if err := validateVector(v); err != nil {
		return err
	}
	vectors, err := s.Load()
	if err != nil {
		return err
	}
	for i := range vectors {
		if vectors[i].ID == v.ID {
			vectors[i] = v
			return s.Save(vectors)
		}
	}
	return s.Save(append(vectors, v))
}

func (s *Store) Get(id string) (Vector, error) {
	vectors, err := s.Load()
	if err != nil {
		return Vector{}, err
	}
	for _, v := range vectors {
		if v.ID == id {
			return v, nil
		}
	}
	return Vector{}, errNotFound
}

func (s *Store) Delete(id string) error {
	vectors, err := s.Load()
	if err != nil {
		return err
	}
	for i, v := range vectors {
		if v.ID == id {
			return s.Save(append(vectors[:i], vectors[i+1:]...))
		}
	}
	return errNotFound
}

func Cosine(a, b []float64) (float64, error) {
	if len(a) == 0 || len(a) != len(b) {
		return 0, errors.New("vectors must have the same non-zero length")
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0, errors.New("zero-length vectors have no cosine score")
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}

func Search(vectors []Vector, query []float64, k int) ([]Result, error) {
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	if err := validateValues(query); err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(vectors))
	for _, v := range vectors {
		if len(v.Values) != len(query) {
			continue
		}
		score, err := Cosine(v.Values, query)
		if err != nil {
			continue
		}
		results = append(results, Result{Vector: v, Score: score})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Vector.ID < results[j].Vector.ID
		}
		return results[i].Score > results[j].Score
	})
	if len(results) > k {
		results = results[:k]
	}
	return results, nil
}
