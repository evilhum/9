package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size int
		want int
	}{
		{0, 0},
		{-1, 0},
		{1, 1},
		{10, 10},
	}

	for _, tt := range tests {
		data := generateRandomElements(tt.size)
		if len(data) != tt.want {
			t.Errorf("size=%d, expected=%d, got=%d", tt.size, tt.want, len(data))
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{1, 3, 2}, 3},
		{[]int{10, 9, 8}, 10},
	}

	for _, tt := range tests {
		got := maximum(tt.data)
		if got != tt.want {
			t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
		}
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},
		{[]int{7}, 7},
		{[]int{1, 5, 3, 9, 2}, 9},
	}

	for _, tt := range tests {
		got := maxChunks(tt.data)
		if got != tt.want {
			t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
		}
	}
}
