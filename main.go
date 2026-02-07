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
	if size == 0 {
		return nil
	}
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Int()
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxCount := 0

	for _, num := range data {
		if maxCount < num {
			maxCount = num
		}
	}
	return maxCount
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	maxVal := make([]int, CHUNKS)
	sizeSig := len(data) / CHUNKS

	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * sizeSig
		end := start + sizeSig
		if i == CHUNKS-1 {
			end = len(data)
		}
		chunk := data[start:end]

		go func(index int, c []int) {
			defer wg.Done()
			maxVal[index] = maximum(c)
		}(i, chunk)
	}
	wg.Wait()
	return maximum(maxVal)
}
func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	sliceResult := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(sliceResult)
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxMulti := maxChunks(sliceResult)
	elapsedMulti := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxMulti, elapsedMulti.Microseconds())
}
