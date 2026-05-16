package main


import (
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

const (
	// Количество элементов в слайсе.
	ArraySize = 10_000_000
	// Верхняя граница случайного числа.
	MaxValue = 100_000_000
	// Количество сегментов для параллельной обработки.
	ChunksCount = 8
)

var ErrEmptySlice = errors.New("cannot find maximum in an empty slice")

// generateRandomElements генерирует слайс целых чисел заданной длины.
func generateRandomElements(size int) ([]int, error) {
	if size < 0 {
		return nil, errors.New("array size cannot be negative")
	}
	if size == 0 {
		return []int{}, nil
	}

	// Использование генератора псевдослучайных чисел.
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	numbers := make([]int, size)
	for i := range numbers {
		numbers[i] = r.Intn(MaxValue)
	}
	return numbers, nil
}

// maximum находит максимальное значение в слайсе линейным поиском.
func maximum(numbers []int) (int, error) {
	if len(numbers) == 0 {
		return 0, ErrEmptySlice
	}

	maxVal := numbers[0]
	for _, v := range numbers[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal, nil
}

// maxChunks параллельно находит максимум в слайсе, разделяя его на части.
func maxChunks(numbers []int) (int, error) {
	ln := len(numbers)
	if ln == 0 {
		return 0, ErrEmptySlice
	}

	// Оптимизация: если данных меньше чем ядер, считаем последовательно.
	if len(numbers) < ChunksCount {
		return maximum(numbers)
	}

	chunkMaxs := make([]int, ChunksCount)
	chunkSize := ln / ChunksCount
	var wg sync.WaitGroup
	
	for i := range ChunksCount {
		start := i * chunkSize
		end := start + chunkSize

		if i == ChunksCount-1 {
			end = ln
		}

		wg.Add(1)

		go func(idx int, subSlice []int) {
			defer wg.Done()

			val, _ := maximum(subSlice)
			chunkMaxs[idx] = val
		}(i, numbers[start:end])
	}

	wg.Wait()

	res, _ := maximum(chunkMaxs)
	return res, nil
}

func main() {

	// Устанавливается лимит GOMAXPROCS для соответствия ChunksCount.
	runtime.GOMAXPROCS(ChunksCount)

	fmt.Printf("Preparing: Generating %d elements.\n", ArraySize)
	data, err := generateRandomElements(ArraySize)
	if err != nil {
		fmt.Printf("Generation failed: %v\n", err)
	}

	// Последовательный поиск.
	start := time.Now()
	resSeq, err := maximum(data)
	durationSeq := time.Since(start)
	if err != nil {
		fmt.Printf("Sequential search error: %v\n", err)
	}

	// Параллельный поиск.
	start = time.Now()
	resPar, err := maxChunks(data)
	duratioinPar := time.Since(start)
	if err != nil {
		fmt.Printf("Concurrent search error: %v\n", err)
	}

	fmt.Printf(">>> Statistics <<<\n")
	fmt.Printf("Sequential: %d | Time: %v\n", resSeq, durationSeq)
	fmt.Printf("Concurrent: %d | Time: %v\n", resPar, duratioinPar)
	fmt.Printf("Speedup: %.2fx\n", float64(durationSeq.Microseconds())/float64(duratioinPar.Microseconds()))
}




