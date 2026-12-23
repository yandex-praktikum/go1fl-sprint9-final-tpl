package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "negative size", size: -1, wantLen: 0},
		{name: "zero size", size: 0, wantLen: 0},
		{name: "one element", size: 1, wantLen: 1},
		{name: "many elements", size: 10_000, wantLen: 10_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			if len(data) != tt.wantLen {
				t.Fatalf("len = %d, want %d", len(data), tt.wantLen)
			}
			for i, value := range data {
				if value <= 0 {
					t.Fatalf("data[%d] = %d, want a positive number", i, value)
				}
			}
		})
	}
}

var maxTests = []struct {
	name string
	data []int
	want int
}{
	{name: "nil slice", data: nil, want: 0},
	{name: "empty slice", data: []int{}, want: 0},
	{name: "one element", data: []int{42}, want: 42},
	{name: "max is first", data: []int{9, 3, 5}, want: 9},
	{name: "max is in the middle", data: []int{3, 9, 5}, want: 9},
	{name: "max is last", data: []int{3, 5, 9}, want: 9},
	{name: "equal elements", data: []int{7, 7, 7}, want: 7},
	{name: "exactly CHUNKS elements", data: []int{1, 2, 3, 4, 8, 5, 6, 7}, want: 8},
	{name: "max is in the remainder", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100}, want: 100},
}

func TestMaximum(t *testing.T) {
	for _, tt := range maxTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	for _, tt := range maxTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
