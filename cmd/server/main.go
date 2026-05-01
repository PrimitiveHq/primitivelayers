package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/primitivelayers/primitivelayers/internal/server"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

func main() {
	port := flag.Int("port", 8080, "Server port")
	primitivesDir := flag.String("primitives", ".", "Directory containing primitive JSON files")
	flag.Parse()

	reg := primitives.NewRegistry()

	// Load primitives from directory
	files, _ := filepath.Glob(filepath.Join(*primitivesDir, "*.json"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			log.Printf("Warning: could not read %s: %s", file, err)
			continue
		}

		var p primitives.Primitive
		if err := json.Unmarshal(data, &p); err != nil {
			log.Printf("Warning: could not parse %s: %s", file, err)
			continue
		}

		if errs := p.Validate(); len(errs) > 0 {
			log.Printf("Warning: %s has validation errors, skipping", file)
			continue
		}

		reg.Register(&p)
		log.Printf("Loaded primitive: %s v%s (%s)", p.ID, p.Version, p.Kind)
	}

	srv := server.New(server.Config{
		AppName:    "PrimitiveLayers Server",
		AppVersion: "0.1.0",
	}, reg)

	r := chi.NewRouter()
	r.Mount("/.well-known/primitivelayers", srv.Handler())

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("PrimitiveLayers server listening on %s (%d primitives loaded)", addr, reg.Count())
	log.Fatal(http.ListenAndServe(addr, r))
}
