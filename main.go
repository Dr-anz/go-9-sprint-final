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

// generateRandomElements генерирует случайные элементы и возвращает слайс.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	for i := range data {
		data[i] = rand.Int()
	}
	return data
}

// maximum находит максимальное число в слайсе.
func maximum(data []int) int {
	if len(data) == 0 {
		panic("слайс пуст")
	}
	max := data[0]
	for _, num := range data {
		if num > max {
			max = num
		}
	}
	return max
}

// maxChunks находит максимальное значение, разделяя слайс на части и используя горутины.
func maxChunks(data []int) int {
	chunkSize := len(data) / CHUNKS
	var wg sync.WaitGroup
	localMax := make([]int, CHUNKS)

	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		go func(i int) {
			defer wg.Done()
			start := i * chunkSize
			end := start + chunkSize
			if i == CHUNKS-1 {
				end = len(data) // Последняя часть может быть больше
			}
			localMax[i] = maximum(data[start:end])
		}(i)
	}

	wg.Wait()
	return maximum(localMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d микросекунд\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()
	maxMulti := maxChunks(data)
	elapsedMulti := time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d микросекунд\n", maxMulti, elapsedMulti)
}
