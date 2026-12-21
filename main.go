package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(math.MaxInt) + 1
	}
	return data
}

// maximum returns zero for empty input.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	highest := data[0]
	for _, value := range data[1:] {
		if value > highest {
			highest = value
		}
	}
	return highest
}

// maxChunks searches CHUNKS parts concurrently and returns zero for empty input.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	remainder := len(data) % CHUNKS
	maxima := make([]int, CHUNKS)
	var workers sync.WaitGroup

	workers.Add(CHUNKS)
	start := 0
	for i := range CHUNKS {
		end := start + chunkSize
		// Give each of the first remainder chunks one extra element.
		if i < remainder {
			end++
		}

		go func(index int, chunk []int) {
			defer workers.Done()
			maxima[index] = maximum(chunk)
		}(i, data[start:end])
		start = end
	}
	workers.Wait()

	// For short inputs, ignore the trailing empty chunks and their zero values.
	return maximum(maxima[:min(len(data), CHUNKS)])
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	started := time.Now()
	highest := maximum(data)
	elapsed := time.Since(started).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", highest, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	started = time.Now()
	highest = maxChunks(data)
	elapsed = time.Since(started).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", highest, elapsed)
}
