package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAllocatorSetReplacesPreviousAllocation(t *testing.T) {
	allocator := &Allocator{}

	if err := allocator.Set(2 * 1024 * 1024); err != nil {
		t.Fatalf("set initial allocation: %v", err)
	}
	if got := allocator.Bytes(); got != 2*1024*1024 {
		t.Fatalf("initial bytes = %d, want %d", got, 2*1024*1024)
	}

	if err := allocator.Set(512 * 1024); err != nil {
		t.Fatalf("replace allocation: %v", err)
	}
	if got := allocator.Bytes(); got != 512*1024 {
		t.Fatalf("replaced bytes = %d, want %d", got, 512*1024)
	}

	if err := allocator.Set(0); err != nil {
		t.Fatalf("clear allocation: %v", err)
	}
	if got := allocator.Bytes(); got != 0 {
		t.Fatalf("cleared bytes = %d, want 0", got)
	}
}

func TestParseSize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "bytes", input: "4096", want: 4096},
		{name: "kib", input: "64Ki", want: 64 * 1024},
		{name: "mib", input: "64Mi", want: 64 * 1024 * 1024},
		{name: "gib", input: "2Gi", want: 2 * 1024 * 1024 * 1024},
		{name: "kubernetes style", input: "128Mi", want: 128 * 1024 * 1024},
		{name: "invalid suffix", input: "5TB", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSize(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseSize(%q) error = nil, want error", test.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("parseSize(%q) error = %v", test.input, err)
			}
			if got != test.want {
				t.Fatalf("parseSize(%q) = %d, want %d", test.input, got, test.want)
			}
		})
	}
}

func TestMemoryHandler(t *testing.T) {
	allocator := &Allocator{}
	handler := memoryHandler(allocator)

	req := httptest.NewRequest(http.MethodPost, "/memory", strings.NewReader(`{"size":"4Mi"}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := allocator.Bytes(); got != 4*1024*1024 {
		t.Fatalf("allocated bytes = %d, want %d", got, 4*1024*1024)
	}

	req = httptest.NewRequest(http.MethodGet, "/memory", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestMemoryHandlerRejectsRemovedMiBField(t *testing.T) {
	allocator := &Allocator{}
	handler := memoryHandler(allocator)

	req := httptest.NewRequest(http.MethodPost, "/memory", strings.NewReader(`{"mib":4}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}