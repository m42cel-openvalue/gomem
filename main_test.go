package main

import (
	"os"
	"testing"
)

func TestConfigureInitialMemoryUnset(t *testing.T) {
	t.Setenv(initialMemoryEnv, "")

	allocator := &Allocator{}
	if err := configureInitialMemory(allocator); err != nil {
		t.Fatalf("configureInitialMemory() error = %v", err)
	}
	if got := allocator.Bytes(); got != 0 {
		t.Fatalf("allocated bytes = %d, want 0", got)
	}
}

func TestConfigureInitialMemorySize(t *testing.T) {
	t.Setenv(initialMemoryEnv, "32Mi")

	allocator := &Allocator{}
	if err := configureInitialMemory(allocator); err != nil {
		t.Fatalf("configureInitialMemory() error = %v", err)
	}
	if got := allocator.Bytes(); got != 32*1024*1024 {
		t.Fatalf("allocated bytes = %d, want %d", got, 32*1024*1024)
	}
}

func TestConfigureInitialMemoryBytes(t *testing.T) {
	t.Setenv(initialMemoryEnv, "4096")

	allocator := &Allocator{}
	if err := configureInitialMemory(allocator); err != nil {
		t.Fatalf("configureInitialMemory() error = %v", err)
	}
	if got := allocator.Bytes(); got != 4096 {
		t.Fatalf("allocated bytes = %d, want 4096", got)
	}
}

func TestConfigureInitialMemoryInvalid(t *testing.T) {
	t.Setenv(initialMemoryEnv, "4TB")

	allocator := &Allocator{}
	if err := configureInitialMemory(allocator); err == nil {
		t.Fatal("configureInitialMemory() error = nil, want error")
	}
}

func TestMainEnvNameStable(t *testing.T) {
	if _, exists := os.LookupEnv(initialMemoryEnv); exists {
		// No behavior assertion needed; this guards the chosen env var name in one place.
	}
	if initialMemoryEnv != "INITIAL_MEMORY" {
		t.Fatalf("initialMemoryEnv = %q, want %q", initialMemoryEnv, "INITIAL_MEMORY")
	}
}
