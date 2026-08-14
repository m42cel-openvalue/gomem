package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCPUHandlerRunsRequestedLoad(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/cpu?exponent=10", nil)
	recorder := httptest.NewRecorder()

	cpuHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var response cpuLoadResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Exponent != 10 {
		t.Fatalf("exponent = %d, want 10", response.Exponent)
	}
	if response.TotalCycles != 1<<10 {
		t.Fatalf("totalCycles = %d, want %d", response.TotalCycles, 1<<10)
	}
}

func TestCPUHandlerRejectsWorkersQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/cpu?exponent=10&workers=3", nil)
	recorder := httptest.NewRecorder()

	cpuHandler(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCPUHandlerRejectsInvalidQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/cpu?exponent=-1", nil)
	recorder := httptest.NewRecorder()

	cpuHandler(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
