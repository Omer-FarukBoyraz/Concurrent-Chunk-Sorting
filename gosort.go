// Omer Faruk Boyraz 241ADB161
// Resources used: RTU lab instructions and starter files. w3schools,

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "OmerFaruk"
	StudentSurname = "Boyraz"
	StudentID      = "241ADB161"
)

// AI (ChatGPT): prompt "kanka sen kodu baştan ver hoca nasıl istiyorsa öyle yapıyorsun dimi ai olduğu belli olmayan kodlarla yazıyorsun dimi"
// Link: ADD_LINK_HERE.
// AI provided the chunk count implementation.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	count := int(math.Sqrt(float64(n)))
	if count <= (n-1)/count {
		count++
	}
	return count
}

// AI (ChatGPT): same prompt as above. Link: ADD_LINK_HERE.
// AI provided the chunk splitting implementation.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	remainder := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		length := size
		if i < remainder {
			length++
		}

		end := start + length
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// AI (ChatGPT): same prompt as above. Link: ADD_LINK_HERE.
// AI provided the two-index merge implementation.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// AI (ChatGPT): same prompt as above. Link: ADD_LINK_HERE.
// AI provided the balanced merge implementation.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	if len(chunks) == 1 {
		return append([]int(nil), chunks[0]...)
	}

	mid := len(chunks) / 2
	left := MergeAll(chunks[:mid])
	right := MergeAll(chunks[mid:])

	return MergeTwo(left, right)
}

// AI (ChatGPT): same prompt as above. Link: ADD_LINK_HERE.
// AI provided the goroutine loop using the WaitGroup example
// in the lab instructions.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// AI (ChatGPT): same prompt as above. Link: ADD_LINK_HERE.
// AI provided the sorting pipeline and input copy.
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// AI (ChatGPT): same prompt as above. Link: ADD_LINK_HERE.
// AI provided the parser using the text-processing functions
// in the lab instructions.
func ParseNumbers(text string) ([]int, error) {
	var nums []int

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		nums = append(nums, num)
	}

	return nums, nil
}
