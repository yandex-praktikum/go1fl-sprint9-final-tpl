package main

// Пишите тесты в этом файле
import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -10},
		{name: "single element", size: 1},
		{name: "small slice", size: 100},
		{name: "large slice", size: 10_000},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := generateRandomElements(test.size)

			if test.size <= 0 {
				if len(data) != 0 {
					t.Fatalf("generateRandomElements(%d) returned %d elements, want 0", test.size, len(data))
				}
				return
			}

			if len(data) != test.size {
				t.Fatalf("generateRandomElements(%d) returned %d elements, want %d", test.size, len(data), test.size)
			}

			for i, value := range data {
				if value <= 0 {
					t.Fatalf("generateRandomElements(%d)[%d] = %d, want positive value", test.size, i, value)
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
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "max at start", data: []int{9, 3, 5, 1}, want: 9},
		{name: "max in middle", data: []int{3, 5, 9, 1}, want: 9},
		{name: "max at end", data: []int{3, 5, 1, 9}, want: 9},
		{name: "all equal", data: []int{7, 7, 7, 7}, want: 7},
		{name: "negative values", data: []int{-5, -3, -9}, want: -3},
		{name: "mixed values", data: []int{-5, 0, 3, -9}, want: 3},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maximum(test.data); got != test.want {
				t.Fatalf("maximum(%v) = %d, want %d", test.data, got, test.want)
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
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "less than chunks", data: []int{3, 9, 1}, want: 9},
		{name: "exactly chunks", data: []int{1, 2, 3, 4, 5, 6, 7, 9}, want: 9},
		{name: "multiple of chunks", data: []int{5, 3, 8, 2, 9, 1, 4, 7, 6, 11, 12, 13, 14, 15, 16, 17}, want: 17},
		{name: "not multiple of chunks", data: []int{5, 3, 8, 2, 9, 1, 4, 7, 6, 11, 12, 13, 14, 15, 16, 17, 99}, want: 99},
		{name: "negative values", data: []int{-5, -3, -9, -1, -7, -2, -8, -4, -6}, want: -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maxChunks(test.data); got != test.want {
				t.Fatalf("maxChunks(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}
