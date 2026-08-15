package main

import (
	"testing"
)

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	resZero := generateRandomElements(0)
	if len(resZero) != 0 {
		t.Errorf("Ожидался пустой слайс при размере 0, получили длину %d", len(resZero))
	}

	resNeg := generateRandomElements(-10)
	if len(resNeg) != 0 {
		t.Errorf("Ожидался пустой слайс при отрицательном размере, получили длину %d", len(resNeg))
	}

	size := 100
	resNormal := generateRandomElements(size)
	if len(resNormal) != size {
		t.Errorf("Ожидалась длина слайса %d, получили %d", size, len(resNormal))
	}

	for i, val := range resNormal {
		if val < 0 {
			t.Errorf("На индексе %d обнаружено отрицательное число %d, ожидались только положительные", i, val)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "Пустой слайс",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "Слайс из одного элемента",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "Максимум расположен в самом начале",
			data:     []int{99, 10, 20, 30, 40},
			expected: 99,
		},
		{
			name:     "Максимум расположен в самом конце",
			data:     []int{5, 15, 25, 35, 105},
			expected: 105,
		},
		{
			name:     "Максимум расположен в середине",
			data:     []int{1, 2, 500, 4, 5},
			expected: 500,
		},
		{
			name:     "Все элементы слайса одинаковые",
			data:     []int{7, 7, 7, 7, 7},
			expected: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := maximum(tt.data)
			if actual != tt.expected {
				t.Errorf("[%s] Ожидалось максимальное значение %d, но получили %d", tt.name, tt.expected, actual)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	t.Run("Количество элементов меньше, чем константа CHUNKS", func(t *testing.T) {
		data := []int{10, 85, 3}
		actual := maxChunks(data)
		if actual != 85 {
			t.Errorf("Ожидалось 85, получили %d", actual)
		}
	})

	t.Run("Большой слайс с неделимой на 8 длиной", func(t *testing.T) {
		data := make([]int, 1005)
		data[500] = 99999 // ИСПРАВЛЕНО: меняем элемент по индексу, а не весь слайс целиком
		actual := maxChunks(data)
		if actual != 99999 {
			t.Errorf("Ожидалось 99999, получили %d", actual)
		}
	})
}