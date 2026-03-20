package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	size := 1000
	data := generateRandomElements(size)

	if len(data) != size {
		t.Fatalf("ожидалась длина %d, получено %d", size, len(data))
	}

	for i, v := range data {
		if v < 0 || v >= 1000 {
			t.Fatalf("элемент с индексом %d вне диапазона: %d", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "обычный случай",
			data: []int{1, 5, 3, 9, 2},
			want: 9,
		},
		{
			name: "один элемент",
			data: []int{42},
			want: 42,
		},
		{
			name: "все отрицательные",
			data: []int{-10, -3, -7, -1},
			want: -1,
		},
		{
			name: "повторяющиеся значения",
			data: []int{4, 4, 4, 4},
			want: 4,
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
			name: "обычный случай",
			data: []int{1, 5, 3, 9, 2, 8, 7, 6},
			want: 9,
		},
		{
			name: "один максимум в конце",
			data: []int{1, 2, 3, 4, 100},
			want: 100,
		},
		{
			name: "отрицательные числа",
			data: []int{-9, -2, -15, -1, -7},
			want: -1,
		},
		{
			name: "размер не делится на CHUNKS",
			data: []int{3, 1, 8, 2, 7, 4, 9, 5, 6, 10, 11},
			want: 11,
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

func TestMaxChunksEqualsMaximum(t *testing.T) {
	data := []int{12, 7, 45, 3, 89, 23, 56, 100, 4, 65, 78, 90}

	got1 := maximum(data)
	got2 := maxChunks(data)

	if got1 != got2 {
		t.Fatalf("maximum(%v) = %d, maxChunks(%v) = %d; значения должны совпадать", data, got1, data, got2)
	}
}
