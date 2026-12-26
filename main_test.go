package main

// Пишите тесты в этом файле
import "testing"

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{-5, 0, 1, 100}

	for _, size := range sizes {
		data := generateRandomElements(size)

		expected := size
		if size < 0 {
			expected = 0
		}

		if len(data) != expected {
			t.Errorf("Длина: %d, ожидалось: %d", len(data), expected)
		}

		for _, v := range data {
			if v <= 0 {
				t.Errorf("Число должно быть положительным: %d", v)
			}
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
		{[]int{3, 8, 2, 15, 6}, 15},
		{[]int{10, 5, 2}, 10},
		{[]int{1, 2, 3, 9}, 9},
		{[]int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		got := maximum(tt.data)

		if got != tt.want {
			t.Errorf("Получили %d, ожидали %d", got, tt.want)
		}
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{1, 5, 3}, 5},
		{[]int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{[]int{1, 2, 3, 4, 5, 6, 7, 8, 99}, 99},
	}

	for _, tt := range tests {
		got := maxChunks(tt.data)

		if got != tt.want {
			t.Errorf("Получили %d, ожидали %d", got, tt.want)
		}
	}
}
