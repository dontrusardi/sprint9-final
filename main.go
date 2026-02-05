package main

import (
	"fmt"
	"sync"
	"math/rand"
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
	if size > SIZE {
		return []int{}
	}

	 slice := make([]int, size)
	 for i := 0; i < size; i++ {
		slice[i] = rand.Int()
	 }
	 return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) <= 0 {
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
	var wg sync.WaitGroup
	maxVal := make([]int, CHUNKS)
	sizeSig := len(data) / CHUNKS 

	wg.Add(CHUNKS)
	
	for i := 0; i < CHUNKS; i++ {	
		start := i * sizeSig
		end := start + sizeSig
		if i == CHUNKS - 1 {
			end = len(data)
		}

	//gorutine
	go func(index, start, end int) {
		defer wg.Done()
		maxValue := data[start]
		for j := start + 1; j < end; j++ {
			if data[j] > maxValue {
				maxValue = data[j]
			}
		}
		maxVal[index] = maxValue 
	}(i, start, end)
	}
	wg.Wait()

	overMax := maxVal[0]
	for _, v := range maxVal[1:] {
		if v > overMax {
			overMax = v
		}
	}
	return overMax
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
