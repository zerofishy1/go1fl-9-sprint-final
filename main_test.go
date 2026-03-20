package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "zero size",
			size: 0,
			want: 0,
		},
		{
			name: "negative size",
			size: -5,
			want: 0,
		},
		{
			name: "positive size",
			size: 10,
			want: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			if len(data) != tt.want {
				t.Fatalf("generateRandomElements(%d) length = %d, want %d", tt.size, len(data), tt.want)
			}

			for i, value := range data {
				if value <= 0 || value > 1000 {
					t.Fatalf("generateRandomElements(%d)[%d] = %d, expected value in range 1..1000", tt.size, i, value)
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
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{42},
			want: 42,
		},
		{
			name: "several elements",
			data: []int{1, 7, 3, 9, 2},
			want: 9,
		},
		{
			name: "equal elements",
			data: []int{5, 5, 5, 5},
			want: 5,
		},
		{
			name: "descending order",
			data: []int{10, 9, 8, 7},
			want: 10,
		},
		{
			name: "ascending order",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Fatalf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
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
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{42},
			want: 42,
		},
		{
			name: "less than chunks",
			data: []int{3, 8, 2, 11, 5},
			want: 11,
		},
		{
			name: "equal to chunks",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8},
			want: 8,
		},
		{
			name: "more than chunks",
			data: []int{10, 4, 7, 15, 3, 99, 23, 56, 12, 8, 77},
			want: 99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Fatalf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaximumAndMaxChunksSameResult(t *testing.T) {
	data := []int{14, 2, 88, 5, 31, 67, 99, 45, 23, 76, 11, 54}

	gotMaximum := maximum(data)
	gotMaxChunks := maxChunks(data)

	if gotMaximum != gotMaxChunks {
		t.Fatalf("maximum(%v) = %d, maxChunks(%v) = %d; expected same result",
			data, gotMaximum, data, gotMaxChunks)
	}
}
