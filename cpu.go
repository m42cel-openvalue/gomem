package main

import (
	"fmt"
	"math/bits"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

var cpuLoadSink uint64

type cpuLoadSpec struct {
	Exponent    uint
	TotalCycles uint64
}

type cpuLoadResponse struct {
	Exponent       uint   `json:"exponent"`
	TotalCycles    uint64 `json:"totalCycles"`
	DurationMillis int64  `json:"durationMillis"`
}

func cpuHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		spec, err := parseCPULoadSpec(r)
		if err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		startedAt := time.Now()
		runCPULoad(spec.TotalCycles)

		respondJSON(w, http.StatusOK, cpuLoadResponse{
			Exponent:       spec.Exponent,
			TotalCycles:    spec.TotalCycles,
			DurationMillis: time.Since(startedAt).Milliseconds(),
		})
	default:
		w.Header().Set("Allow", "POST")
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func parseCPULoadSpec(r *http.Request) (cpuLoadSpec, error) {
	query := r.URL.Query()

	exponentValue := query.Get("exponent")
	if exponentValue == "" {
		return cpuLoadSpec{}, fmt.Errorf("missing exponent query parameter")
	}

	exponent, err := strconv.Atoi(exponentValue)
	if err != nil {
		return cpuLoadSpec{}, fmt.Errorf("invalid exponent %q", exponentValue)
	}
	if exponent < 0 {
		return cpuLoadSpec{}, fmt.Errorf("exponent must be zero or greater")
	}
	if exponent > 62 {
		return cpuLoadSpec{}, fmt.Errorf("exponent must be 62 or less")
	}

	if query.Has("workers") {
		return cpuLoadSpec{}, fmt.Errorf("workers query parameter is no longer supported")
	}

	totalCycles := uint64(1) << uint(exponent)

	return cpuLoadSpec{
		Exponent:    uint(exponent),
		TotalCycles: totalCycles,
	}, nil
}

func runCPULoad(totalCycles uint64) {
	value := uint64(1)
	for cycle := uint64(0); cycle < totalCycles; cycle++ {
		value ^= cycle + 0x9e3779b97f4a7c15
		value = bits.RotateLeft64(value, 7)
		value += 1 + cycle*33
	}

	atomic.AddUint64(&cpuLoadSink, value)
}
