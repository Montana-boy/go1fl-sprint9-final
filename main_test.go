package main

import (
	"math"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{name: "negative size", size: -1, want: 0},
		{name: "zero size", size: 0, want: 0},
		{name: "single element", size: 1, want: 1},
		{name: "multiple elements", size: 128, want: 128},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			if len(data) != tt.want {
				t.Fatalf("len(generateRandomElements(%d)) = %d, want %d", tt.size, len(data), tt.want)
			}
			for i, value := range data {
				if value <= 0 {
					t.Errorf("data[%d] = %d, want a positive number", i, value)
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
		{name: "nil", want: 0},
		{name: "empty", data: []int{}, want: 0},
		{name: "single element", data: []int{9}, want: 9},
		{name: "all negative", data: []int{math.MinInt, -2, -8}, want: -2},
		{name: "duplicate maximum", data: []int{4, 12, 12, 3}, want: 12},
		{name: "maximum at the end", data: []int{7, 0, math.MaxInt}, want: math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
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
		{name: "nil", want: 0},
		{name: "empty", data: []int{}, want: 0},
		{name: "single negative element", data: []int{-5}, want: -5},
		{name: "fewer elements than chunks", data: []int{1, 2, 9}, want: 9},
		{name: "exactly eight elements", data: []int{1, 2, 3, 10, 4, 5, 6, 7}, want: 10},
		{name: "even split", data: []int{20, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, want: 20},
		{name: "remainder at the end", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 20}, want: 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
