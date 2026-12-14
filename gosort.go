// Hatice Sila Ceylan -  251ADB129
// Resources used: < Gemini ,
// https://pkg.go.dev/math,
// https://go.dev/blog/slices-intro,
// https://www.geeksforgeeks.org/dsa/merge-two-sorted-arrays/,
// https://pkg.go.dev/strings >

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Sila"
	StudentSurname = "Ceylan"
	StudentID      = "251ADB129"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)

// https://pkg.go.dev/math
// AI prompt : How do I set up the math package concisely using the chunkcount function with n numbers argument
func ChunkCount(n int) int {
	c := int(math.Ceil(math.Sqrt(float64(n))))
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)

// https://go.dev/blog/slices-intro
// AI prompt : The function software divides a nums slice into k parts without disrupting the order, but the original nums slice will not be affected
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	n := len(nums)
	base := n / k
	rem := n % k
	idx := 0

	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[idx:idx+size])
		chunks[i] = chunk
		idx += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)

// https://www.geeksforgeeks.org/dsa/merge-two-sorted-arrays/
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}

	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, ch := range chunks {
		result = MergeTwo(result, ch)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, ch := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(ch)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)

// https://pkg.go.dev/strings
// AI prompt : How do I write a function that reads integers, skips empty lines, and reports the line number where an error occurs
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))

	for idx, line := range lines {
		lineNum := idx + 1
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q: %w", lineNum, trimmed, err)
		}
		nums = append(nums, val)
	}

	return nums, nil
}
