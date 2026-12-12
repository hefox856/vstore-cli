package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("vstore", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	storePath := fs.String("store", env("VSTORE_PATH", "vectors.json"), "store file")
	k := fs.Int("k", 5, "number of query results")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage()
			return nil
		}
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return errors.New("missing command")
	}
	store := NewStore(*storePath)
	switch rest[0] {
	case "put":
		if len(rest) != 3 {
			return errors.New("usage: vstore put <id> <vec.json>")
		}
		values, err := readValues(rest[2])
		if err != nil {
			return err
		}
		if err := store.Put(Vector{ID: rest[1], Values: values}); err != nil {
			return err
		}
		fmt.Printf("stored %s (%d dims)\n", rest[1], len(values))
	case "get":
		if len(rest) != 2 {
			return errors.New("usage: vstore get <id>")
		}
		vector, err := store.Get(rest[1])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(vector)
	case "delete":
		if len(rest) != 2 {
			return errors.New("usage: vstore delete <id>")
		}
		if err := store.Delete(rest[1]); err != nil {
			return err
		}
		fmt.Printf("deleted %s\n", rest[1])
	case "list":
		vectors, err := store.Load()
		if err != nil {
			return err
		}
		for _, vector := range vectors {
			fmt.Printf("%s %d\n", vector.ID, len(vector.Values))
		}
	case "query":
		if len(rest) != 2 {
			return errors.New("usage: vstore query <vec.json> [-k N]")
		}
		values, err := readValues(rest[1])
		if err != nil {
			return err
		}
		vectors, err := store.Load()
		if err != nil {
			return err
		}
		results, err := Search(vectors, values, *k)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(results)
	case "fetch":
		if len(rest) != 3 {
			return errors.New("usage: vstore fetch <id> <url>")
		}
		vector, err := fetchVector(rest[2])
		if err != nil {
			return err
		}
		vector.ID = rest[1]
		if err := store.Put(vector); err != nil {
			return err
		}
		fmt.Printf("stored %s (%d dims)\n", vector.ID, len(vector.Values))
	case "help":
		usage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
	return nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func readValues(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, errors.New("vector file is empty")
	}
	var values []float64
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &values); err != nil {
			return nil, fmt.Errorf("decode values: %w", err)
		}
	} else {
		var vector Vector
		if err := json.Unmarshal([]byte(trimmed), &vector); err != nil {
			return nil, fmt.Errorf("decode vector: %w", err)
		}
		values = vector.Values
	}
	if err := validateValues(values); err != nil {
		return nil, err
	}
	return values, nil
}

func usage() {
	fmt.Println("vstore stores float vectors in a local JSON file.")
	fmt.Println()
	fmt.Println("usage: vstore [-store path] <command> [args]")
	fmt.Println()
	fmt.Println("commands:")
	fmt.Println("  put <id> <vec.json>       add or replace a vector")
	fmt.Println("  get <id>                  print one vector as JSON")
	fmt.Println("  query <vec.json> [-k N]   rank vectors by cosine similarity")
	fmt.Println("  list                      print ids and dimensions")
	fmt.Println("  delete <id>               remove a vector")
	fmt.Println("  fetch <id> <url>          read a vector over HTTP")
}
