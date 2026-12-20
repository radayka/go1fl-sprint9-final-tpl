package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 10_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	elements := make([]int, size)

	for i := range elements {
		elements[i] = rand.Intn(1_000_000) + 1
	}

	return elements
}

func maximum(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	maxValue := elements[0]

	for _, element := range elements[1:] {
		if element > maxValue {
			maxValue = element
		}
	}

	return maxValue
}

func maxChunks(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	chunkCount := CHUNKS

	if len(elements) < chunkCount {
		chunkCount = len(elements)
	}

	chunkSize := len(elements) / chunkCount
	maxValues := make([]int, chunkCount)

	var wg sync.WaitGroup

	for i := 0; i < chunkCount; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == chunkCount-1 {
			end = len(elements)
		}

		wg.Add(1)

		go func(index int, chunk []int) {
			defer wg.Done()

			maxValues[index] = maximum(chunk)
		}(i, elements[start:end])
	}

	wg.Wait()

	return maximum(maxValues)
}

func main() {
	elements := generateRandomElements(SIZE)

	start := time.Now()

	maxValue := maximum(elements)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимум: %d\n", maxValue)
	fmt.Printf("Время выполнения в один поток: %d мкс\n", elapsed)

	start = time.Now()

	maxValue = maxChunks(elements)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимум: %d\n", maxValue)
	fmt.Printf("Время выполнения в 8 потоков: %d мкс\n", elapsed)
}
