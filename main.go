package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

const initialMemoryEnv = "INITIAL_MEMORY"

func main() {
	allocator := &Allocator{}
	if err := configureInitialMemory(allocator); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/memory", memoryHandler(allocator))
	mux.HandleFunc("/cpu", cpuHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func configureInitialMemory(allocator *Allocator) error {
	value := os.Getenv(initialMemoryEnv)
	if value == "" {
		return nil
	}

	bytes, err := parseSize(value)
	if err != nil {
		return fmt.Errorf("invalid %s value %q: %w", initialMemoryEnv, value, err)
	}

	if err := allocator.Set(bytes); err != nil {
		return fmt.Errorf("apply %s value %q: %w", initialMemoryEnv, value, err)
	}

	log.Printf("allocated %d bytes from %s", bytes, initialMemoryEnv)
	return nil
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func memoryHandler(allocator *Allocator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			respondJSON(w, http.StatusOK, memoryResponse{AllocatedBytes: allocator.Bytes()})
		case http.MethodPost:
			var req allocationRequest
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON body")
				return
			}

			bytes, err := req.TargetBytes()
			if err != nil {
				respondError(w, http.StatusBadRequest, err.Error())
				return
			}

			if err := allocator.Set(bytes); err != nil {
				respondError(w, http.StatusBadRequest, err.Error())
				return
			}

			respondJSON(w, http.StatusOK, memoryResponse{AllocatedBytes: allocator.Bytes()})
		default:
			w.Header().Set("Allow", "GET, POST")
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
