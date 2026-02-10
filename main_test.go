package main

import (
	"math/rand"
	"testing"
	"time"
)

func TestGenerateRandomElements_EdgeCases(t *testing.T) {
	if got := generateRandomElements(0); len(got) != 0 {
		t.Fatalf("expected empty slice for size 0, got len=%d", len(got))
	}
	if got := generateRandomElements(-10); len(got) != 0 {
		t.Fatalf("expected empty slice for negative size, got len=%d", len(got))
	}
}

func TestGenerateRandomElements_LengthAndPositivity(t *testing.T) {
	data := generateRandomElements(10)
	if len(data) != 10 {
		t.Fatalf("expected len=10, got %d", len(data))
	}
	for i, v := range data {
		if v <= 0 {
			t.Fatalf("expected positive value at index %d, got %d", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	if got := maximum(nil); got != 0 {
		t.Fatalf("expected 0 for nil slice, got %d", got)
	}
	if got := maximum([]int{}); got != 0 {
		t.Fatalf("expected 0 for empty slice, got %d", got)
	}
	if got := maximum([]int{7}); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
	if got := maximum([]int{3, 1, 9, 2, 9, 4}); got != 9 {
		t.Fatalf("expected 9, got %d", got)
	}
}

func TestMaxChunks_EmptyAndSmall(t *testing.T) {
	if got := maxChunks(nil); got != 0 {
		t.Fatalf("expected 0 for nil slice, got %d", got)
	}
	if got := maxChunks([]int{}); got != 0 {
		t.Fatalf("expected 0 for empty slice, got %d", got)
	}
	
	data := []int{1, 10, 3}
	if got := maxChunks(data); got != 10 {
		t.Fatalf("expected 10, got %d", got)
	}
}

func TestMaxChunks_MatchesMaximum(t *testing.T) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	data := make([]int, 103)
	for i := range data {
		data[i] = r.Intn(10_000) + 1
	}

	got1 := maximum(data)
	got2 := maxChunks(data)
	if got1 != got2 {
		t.Fatalf("expected maxChunks to match maximum: %d != %d", got2, got1)
	}
}
