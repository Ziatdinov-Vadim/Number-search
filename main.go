package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	rand.Seed(time.Now().UnixNano())

	elements := make([]int, size)
	for i := 0; i < size; i++ {
		elements[i] = rand.Intn(1_000_000_000)
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	// Исправлено: берем первый элемент слайса, а не весь слайс
	maxVal := data[0]
	for _, val := range data {
		if val > maxVal {
			maxVal = val
		}
	}

	return maxVal
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	length := len(data)
	if length == 0 {
		return 0
	}

	if length < CHUNKS {
		return maximum(data)
	}

	chunkMaxims := make([]int, CHUNKS)
	chunkSize := length / CHUNKS

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = length
		}

		wg.Add(1)
		go func(chunkIndex int, subSlice []int) {
			defer wg.Done()
			chunkMaxims[chunkIndex] = maximum(subSlice)
		}(i, data[start:end])
	}

	wg.Wait()

	return maximum(chunkMaxims)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	startTimeSeq := time.Now()
	max := maximum(data)
	elapsed := time.Since(startTimeSeq).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	startTimePar := time.Now()
	max = maxChunks(data)
	elapsed = time.Since(startTimePar).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
