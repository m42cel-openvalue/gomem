package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
)

var errMissingSize = errors.New("request must include one of bytes or size")

type Allocator struct {
	mu        sync.Mutex
	retained  []byte
	allocated int64
}

type allocationRequest struct {
	Bytes *int64 `json:"bytes,omitempty"`
	Size  string `json:"size,omitempty"`
}

type memoryResponse struct {
	AllocatedBytes int64 `json:"allocatedBytes"`
}

func (r allocationRequest) TargetBytes() (int64, error) {
	provided := 0
	var target int64

	if r.Bytes != nil {
		provided++
		target = *r.Bytes
	}

	if strings.TrimSpace(r.Size) != "" {
		provided++
		parsed, err := parseSize(strings.TrimSpace(r.Size))
		if err != nil {
			return 0, err
		}
		target = parsed
	}

	if provided == 0 {
		return 0, errMissingSize
	}

	if provided > 1 {
		return 0, errors.New("provide only one of bytes or size")
	}

	if target < 0 {
		return 0, errors.New("target memory must be zero or greater")
	}

	return target, nil
}

func (a *Allocator) Set(target int64) error {
	if target < 0 {
		return errors.New("target memory must be zero or greater")
	}
	if target > math.MaxInt {
		return fmt.Errorf("target memory exceeds supported limit on this platform: %d", target)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.retained = nil
	a.allocated = 0
	debug.FreeOSMemory()

	if target == 0 {
		return nil
	}

	buffer := make([]byte, int(target))
	touchPages(buffer)

	a.retained = buffer
	a.allocated = int64(len(buffer))
	return nil
}

func (a *Allocator) Bytes() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.allocated
}

func touchPages(buffer []byte) {
	if len(buffer) == 0 {
		return
	}

	pageSize := os.Getpagesize()
	for index := 0; index < len(buffer); index += pageSize {
		buffer[index] = 1
	}
	buffer[len(buffer)-1] = 1
}

func parseSize(value string) (int64, error) {
	if value == "" {
		return 0, errMissingSize
	}

	units := map[string]int64{
		"":    1,
		"b":   1,
		"k":   1000,
		"kb":  1000,
		"ki":  1024,
		"kib": 1024,
		"m":   1000 * 1000,
		"mb":  1000 * 1000,
		"mi":  1024 * 1024,
		"mib": 1024 * 1024,
		"g":   1000 * 1000 * 1000,
		"gb":  1000 * 1000 * 1000,
		"gi":  1024 * 1024 * 1024,
		"gib": 1024 * 1024 * 1024,
	}

	split := strings.IndexFunc(value, func(r rune) bool {
		return r < '0' || r > '9'
	})

	numberPart := value
	unitPart := ""
	if split >= 0 {
		numberPart = strings.TrimSpace(value[:split])
		unitPart = strings.ToLower(strings.TrimSpace(value[split:]))
	}

	if numberPart == "" {
		return 0, fmt.Errorf("invalid size %q", value)
	}

	base, err := strconv.ParseInt(numberPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid size %q", value)
	}
	if base < 0 {
		return 0, errors.New("target memory must be zero or greater")
	}

	multiplier, ok := units[unitPart]
	if !ok {
		return 0, fmt.Errorf("unsupported size suffix %q", unitPart)
	}

	if base > math.MaxInt64/multiplier {
		return 0, fmt.Errorf("size %q is too large", value)
	}

	return base * multiplier, nil
}
