package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxFetchBytes = 1 << 20

func fetchVector(url string) (Vector, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return Vector{}, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Vector{}, fmt.Errorf("fetch: status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes+1))
	if err != nil {
		return Vector{}, err
	}
	if len(body) > maxFetchBytes {
		return Vector{}, errors.New("fetch: response too large")
	}
	var vector Vector
	if err := json.Unmarshal(body, &vector); err != nil {
		return Vector{}, fmt.Errorf("decode vector: %w", err)
	}
	if err := validateValues(vector.Values); err != nil {
		return Vector{}, err
	}
	return vector, nil
}
