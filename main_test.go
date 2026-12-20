package main

import (
	"fmt"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{-1, 0, 1, 10, 1000}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
			elements := generateRandomElements(size)

			expectedSize := size
			if expectedSize < 0 {
				expectedSize = 0
			}

			if len(elements) != expectedSize {
				t.Fatalf(
					"expected length %d, got %d",
					expectedSize,
					len(elements),
				)
			}

			for _, element := range elements {
				if element <= 0 {
					t.Errorf("expected positive number, got %d", element)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{5}, 5},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"maximum at beginning", []int{10, 3, 2, 1}, 10},
		{"maximum at end", []int{1, 2, 3, 10}, 10},
		{"equal elements", []int{7, 7, 7}, 7},
		{"zero elements", []int{0, 0, 0}, 0},
		{"negative elements", []int{-5, -2, -10}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)

			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{5}, 5},
		{"less than eight", []int{1, 9, 3}, 9},
		{"exactly eight", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"more than eight", []int{1, 2, 3, 4, 5, 6, 7, 8, 100}, 100},
		{"equal elements", []int{5, 5, 5, 5}, 5},
		{"negative elements", []int{-5, -2, -10}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)

			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestMaximumComparison(t *testing.T) {
	elements := generateRandomElements(100_003)

	sequential := maximum(elements)
	parallel := maxChunks(elements)

	if sequential != parallel {
		t.Errorf(
			"sequential maximum %d differs from parallel maximum %d",
			sequential,
			parallel,
		)
	}
}
