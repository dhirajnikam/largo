// ============================================
// SORTING ALGORITHMS IN GO - COMPLETE GUIDE
// ============================================
// All major sorting algorithms with analysis

package main

import (
	"fmt"
	"math/rand"
	"time"
)

// ============================================
// 1. BUBBLE SORT
// ============================================

// BubbleSort sorts an array using bubble sort
// Time: O(n²), Space: O(1), Stable: Yes
func BubbleSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	for i := 0; i < n-1; i++ {
		swapped := false

		for j := 0; j < n-i-1; j++ {
			if result[j] > result[j+1] {
				result[j], result[j+1] = result[j+1], result[j]
				swapped = true
			}
		}

		// Optimization: if no swaps, array is sorted
		if !swapped {
			break
		}
	}

	return result
}

// ============================================
// 2. SELECTION SORT
// ============================================

// SelectionSort sorts an array using selection sort
// Time: O(n²), Space: O(1), Stable: No
func SelectionSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	for i := 0; i < n-1; i++ {
		minIdx := i

		// Find minimum element in unsorted part
		for j := i + 1; j < n; j++ {
			if result[j] < result[minIdx] {
				minIdx = j
			}
		}

		// Swap minimum with first unsorted element
		result[i], result[minIdx] = result[minIdx], result[i]
	}

	return result
}

// ============================================
// 3. INSERTION SORT
// ============================================

// InsertionSort sorts an array using insertion sort
// Time: O(n²), Space: O(1), Stable: Yes
func InsertionSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	for i := 1; i < n; i++ {
		key := result[i]
		j := i - 1

		// Move elements greater than key one position ahead
		for j >= 0 && result[j] > key {
			result[j+1] = result[j]
			j--
		}

		result[j+1] = key
	}

	return result
}

// ============================================
// 4. MERGE SORT
// ============================================

// MergeSort sorts an array using merge sort
// Time: O(n log n), Space: O(n), Stable: Yes
func MergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	result := make([]int, len(arr))
	copy(result, arr)

	mergeSortHelper(result, 0, len(result)-1)
	return result
}

func mergeSortHelper(arr []int, left, right int) {
	if left < right {
		mid := left + (right-left)/2

		mergeSortHelper(arr, left, mid)
		mergeSortHelper(arr, mid+1, right)
		merge(arr, left, mid, right)
	}
}

func merge(arr []int, left, mid, right int) {
	// Create temp arrays
	n1 := mid - left + 1
	n2 := right - mid

	leftArr := make([]int, n1)
	rightArr := make([]int, n2)

	copy(leftArr, arr[left:mid+1])
	copy(rightArr, arr[mid+1:right+1])

	// Merge temp arrays back
	i, j, k := 0, 0, left

	for i < n1 && j < n2 {
		if leftArr[i] <= rightArr[j] {
			arr[k] = leftArr[i]
			i++
		} else {
			arr[k] = rightArr[j]
			j++
		}
		k++
	}

	// Copy remaining elements
	for i < n1 {
		arr[k] = leftArr[i]
		i++
		k++
	}

	for j < n2 {
		arr[k] = rightArr[j]
		j++
		k++
	}
}

// ============================================
// 5. QUICK SORT
// ============================================

// QuickSort sorts an array using quick sort
// Time: O(n log n) average, O(n²) worst, Space: O(log n), Stable: No
func QuickSort(arr []int) []int {
	result := make([]int, len(arr))
	copy(result, arr)

	quickSortHelper(result, 0, len(result)-1)
	return result
}

func quickSortHelper(arr []int, low, high int) {
	if low < high {
		pi := partition(arr, low, high)

		quickSortHelper(arr, low, pi-1)
		quickSortHelper(arr, pi+1, high)
	}
}

func partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1

	for j := low; j < high; j++ {
		if arr[j] < pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}

	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// ============================================
// 6. HEAP SORT
// ============================================

// HeapSort sorts an array using heap sort
// Time: O(n log n), Space: O(1), Stable: No
func HeapSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	// Build max heap
	for i := n/2 - 1; i >= 0; i-- {
		heapify(result, n, i)
	}

	// Extract elements from heap one by one
	for i := n - 1; i > 0; i-- {
		result[0], result[i] = result[i], result[0]
		heapify(result, i, 0)
	}

	return result
}

func heapify(arr []int, n, i int) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && arr[left] > arr[largest] {
		largest = left
	}

	if right < n && arr[right] > arr[largest] {
		largest = right
	}

	if largest != i {
		arr[i], arr[largest] = arr[largest], arr[i]
		heapify(arr, n, largest)
	}
}

// ============================================
// 7. COUNTING SORT
// ============================================

// CountingSort sorts an array using counting sort
// Time: O(n+k), Space: O(k), Stable: Yes
// Works best for small range of integers
func CountingSort(arr []int) []int {
	if len(arr) == 0 {
		return arr
	}

	// Find min and max
	min, max := arr[0], arr[0]
	for _, val := range arr {
		if val < min {
			min = val
		}
		if val > max {
			max = val
		}
	}

	// Create counting array
	rangeSize := max - min + 1
	count := make([]int, rangeSize)

	// Count occurrences
	for _, val := range arr {
		count[val-min]++
	}

	// Modify count array
	for i := 1; i < rangeSize; i++ {
		count[i] += count[i-1]
	}

	// Build result array
	result := make([]int, len(arr))
	for i := len(arr) - 1; i >= 0; i-- {
		idx := arr[i] - min
		result[count[idx]-1] = arr[i]
		count[idx]--
	}

	return result
}

// ============================================
// 8. RADIX SORT
// ============================================

// RadixSort sorts an array using radix sort
// Time: O(d*n), Space: O(n+k), Stable: Yes
func RadixSort(arr []int) []int {
	if len(arr) == 0 {
		return arr
	}

	result := make([]int, len(arr))
	copy(result, arr)

	// Find maximum number to know number of digits
	max := result[0]
	for _, val := range result {
		if val > max {
			max = val
		}
	}

	// Do counting sort for every digit
	for exp := 1; max/exp > 0; exp *= 10 {
		countingSortByDigit(result, exp)
	}

	return result
}

func countingSortByDigit(arr []int, exp int) {
	n := len(arr)
	output := make([]int, n)
	count := make([]int, 10)

	// Store count of occurrences
	for i := 0; i < n; i++ {
		index := (arr[i] / exp) % 10
		count[index]++
	}

	// Change count[i] to actual position
	for i := 1; i < 10; i++ {
		count[i] += count[i-1]
	}

	// Build output array
	for i := n - 1; i >= 0; i-- {
		index := (arr[i] / exp) % 10
		output[count[index]-1] = arr[i]
		count[index]--
	}

	// Copy output to arr
	copy(arr, output)
}

// ============================================
// 9. BUCKET SORT
// ============================================

// BucketSort sorts an array using bucket sort
// Time: O(n²) worst, O(n+k) average, Space: O(n+k), Stable: Yes
func BucketSort(arr []float64, bucketSize int) []float64 {
	if len(arr) == 0 {
		return arr
	}

	// Find min and max
	min, max := arr[0], arr[0]
	for _, val := range arr {
		if val < min {
			min = val
		}
		if val > max {
			max = val
		}
	}

	// Initialize buckets
	bucketCount := int((max-min)/float64(bucketSize)) + 1
	buckets := make([][]float64, bucketCount)

	// Distribute elements into buckets
	for _, val := range arr {
		bucketIndex := int((val - min) / float64(bucketSize))
		buckets[bucketIndex] = append(buckets[bucketIndex], val)
	}

	// Sort individual buckets and concatenate
	result := []float64{}
	for _, bucket := range buckets {
		if len(bucket) > 0 {
			insertionSortFloat(bucket)
			result = append(result, bucket...)
		}
	}

	return result
}

func insertionSortFloat(arr []float64) {
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1

		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}

		arr[j+1] = key
	}
}

// ============================================
// 10. SHELL SORT
// ============================================

// ShellSort sorts an array using shell sort
// Time: O(n²), Space: O(1), Stable: No
func ShellSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	// Start with a big gap, then reduce the gap
	for gap := n / 2; gap > 0; gap /= 2 {
		for i := gap; i < n; i++ {
			temp := result[i]
			j := i

			for j >= gap && result[j-gap] > temp {
				result[j] = result[j-gap]
				j -= gap
			}

			result[j] = temp
		}
	}

	return result
}

// ============================================
// 11. TIM SORT (Hybrid: Merge + Insertion)
// ============================================

const minMergeSize = 32

// TimSort implements Tim Sort algorithm
// Time: O(n log n), Space: O(n), Stable: Yes
func TimSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	// Sort individual runs using insertion sort
	for start := 0; start < n; start += minMergeSize {
		end := start + minMergeSize
		if end > n {
			end = n
		}
		insertionSortRange(result, start, end-1)
	}

	// Merge sorted runs
	for size := minMergeSize; size < n; size *= 2 {
		for start := 0; start < n; start += 2 * size {
			mid := start + size - 1
			end := start + 2*size - 1

			if mid < n-1 {
				if end > n-1 {
					end = n - 1
				}
				merge(result, start, mid, end)
			}
		}
	}

	return result
}

func insertionSortRange(arr []int, left, right int) {
	for i := left + 1; i <= right; i++ {
		key := arr[i]
		j := i - 1

		for j >= left && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}

		arr[j+1] = key
	}
}

// ============================================
// 12. UTILITY FUNCTIONS
// ============================================

// IsSorted checks if array is sorted
func IsSorted(arr []int) bool {
	for i := 0; i < len(arr)-1; i++ {
		if arr[i] > arr[i+1] {
			return false
		}
	}
	return true
}

// GenerateRandomArray generates random array
func GenerateRandomArray(size int, max int) []int {
	arr := make([]int, size)
	rand.Seed(time.Now().UnixNano())

	for i := 0; i < size; i++ {
		arr[i] = rand.Intn(max)
	}

	return arr
}

// BenchmarkSort measures sorting time
func BenchmarkSort(name string, sortFunc func([]int) []int, arr []int) {
	start := time.Now()
	sorted := sortFunc(arr)
	elapsed := time.Since(start)

	fmt.Printf("%15s: %10v (Sorted: %v)\n",
		name, elapsed, IsSorted(sorted))
}

// ============================================
// DEMONSTRATION FUNCTIONS
// ============================================

func DemonstrateBasicSorts() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      BASIC SORTING ALGORITHMS            ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	arr := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Printf("\nOriginal array: %v\n", arr)

	fmt.Println("\n1. Bubble Sort:")
	sorted := BubbleSort(arr)
	fmt.Printf("   Result: %v\n", sorted)

	fmt.Println("\n2. Selection Sort:")
	sorted = SelectionSort(arr)
	fmt.Printf("   Result: %v\n", sorted)

	fmt.Println("\n3. Insertion Sort:")
	sorted = InsertionSort(arr)
	fmt.Printf("   Result: %v\n", sorted)
}

func DemonstrateAdvancedSorts() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║     ADVANCED SORTING ALGORITHMS          ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	arr := []int{64, 34, 25, 12, 22, 11, 90, 88, 45, 50}
	fmt.Printf("\nOriginal array: %v\n", arr)

	fmt.Println("\n1. Merge Sort (Divide and Conquer):")
	sorted := MergeSort(arr)
	fmt.Printf("   Result: %v\n", sorted)

	fmt.Println("\n2. Quick Sort:")
	sorted = QuickSort(arr)
	fmt.Printf("   Result: %v\n", sorted)

	fmt.Println("\n3. Heap Sort:")
	sorted = HeapSort(arr)
	fmt.Printf("   Result: %v\n", sorted)

	fmt.Println("\n4. Shell Sort:")
	sorted = ShellSort(arr)
	fmt.Printf("   Result: %v\n", sorted)
}

func DemonstrateLinearSorts() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║    LINEAR TIME SORTING ALGORITHMS        ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	fmt.Println("\n1. Counting Sort (for small range):")
	arr1 := []int{4, 2, 2, 8, 3, 3, 1}
	fmt.Printf("   Original: %v\n", arr1)
	sorted1 := CountingSort(arr1)
	fmt.Printf("   Result:   %v\n", sorted1)

	fmt.Println("\n2. Radix Sort (for integers):")
	arr2 := []int{170, 45, 75, 90, 802, 24, 2, 66}
	fmt.Printf("   Original: %v\n", arr2)
	sorted2 := RadixSort(arr2)
	fmt.Printf("   Result:   %v\n", sorted2)

	fmt.Println("\n3. Bucket Sort (for floats):")
	arr3 := []float64{0.897, 0.565, 0.656, 0.1234, 0.665, 0.3434}
	fmt.Printf("   Original: %v\n", arr3)
	sorted3 := BucketSort(arr3, 5)
	fmt.Printf("   Result:   %v\n", sorted3)
}

func DemonstratePerformanceComparison() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      PERFORMANCE COMPARISON              ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	sizes := []int{100, 1000, 5000}

	for _, size := range sizes {
		fmt.Printf("\n--- Array Size: %d ---\n", size)
		arr := GenerateRandomArray(size, 10000)

		BenchmarkSort("Bubble Sort", BubbleSort, arr)
		BenchmarkSort("Selection Sort", SelectionSort, arr)
		BenchmarkSort("Insertion Sort", InsertionSort, arr)
		BenchmarkSort("Merge Sort", MergeSort, arr)
		BenchmarkSort("Quick Sort", QuickSort, arr)
		BenchmarkSort("Heap Sort", HeapSort, arr)
		BenchmarkSort("Shell Sort", ShellSort, arr)
		BenchmarkSort("Tim Sort", TimSort, arr)
	}
}

func DemonstrateComplexityAnalysis() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║       TIME COMPLEXITY ANALYSIS           ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	fmt.Println("\n┌─────────────────┬──────────┬──────────┬──────────┬────────┬────────┐")
	fmt.Println("│   Algorithm     │   Best   │ Average  │  Worst   │ Space  │ Stable │")
	fmt.Println("├─────────────────┼──────────┼──────────┼──────────┼────────┼────────┤")
	fmt.Println("│ Bubble Sort     │   O(n)   │  O(n²)   │  O(n²)   │  O(1)  │  Yes   │")
	fmt.Println("│ Selection Sort  │  O(n²)   │  O(n²)   │  O(n²)   │  O(1)  │  No    │")
	fmt.Println("│ Insertion Sort  │   O(n)   │  O(n²)   │  O(n²)   │  O(1)  │  Yes   │")
	fmt.Println("│ Merge Sort      │O(n log n)│O(n log n)│O(n log n)│  O(n)  │  Yes   │")
	fmt.Println("│ Quick Sort      │O(n log n)│O(n log n)│  O(n²)   │O(log n)│  No    │")
	fmt.Println("│ Heap Sort       │O(n log n)│O(n log n)│O(n log n)│  O(1)  │  No    │")
	fmt.Println("│ Counting Sort   │  O(n+k)  │  O(n+k)  │  O(n+k)  │  O(k)  │  Yes   │")
	fmt.Println("│ Radix Sort      │  O(nk)   │  O(nk)   │  O(nk)   │  O(n+k)│  Yes   │")
	fmt.Println("│ Bucket Sort     │  O(n+k)  │  O(n+k)  │  O(n²)   │  O(n)  │  Yes   │")
	fmt.Println("│ Shell Sort      │O(n log n)│O(n^1.5)  │  O(n²)   │  O(1)  │  No    │")
	fmt.Println("│ Tim Sort        │   O(n)   │O(n log n)│O(n log n)│  O(n)  │  Yes   │")
	fmt.Println("└─────────────────┴──────────┴──────────┴──────────┴────────┴────────┘")

	fmt.Println("\nWhen to use which algorithm:")
	fmt.Println("• Bubble/Selection/Insertion: Small datasets, educational purposes")
	fmt.Println("• Merge Sort: Stable sort needed, linked lists")
	fmt.Println("• Quick Sort: General purpose, average case performance")
	fmt.Println("• Heap Sort: Memory constrained, no worst case O(n²)")
	fmt.Println("• Counting Sort: Small range of integers")
	fmt.Println("• Radix Sort: Integers with fixed number of digits")
	fmt.Println("• Bucket Sort: Uniformly distributed data")
	fmt.Println("• Tim Sort: Real-world data (Python, Java default)")
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║  SORTING ALGORITHMS - COMPLETE GUIDE     ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	DemonstrateBasicSorts()
	DemonstrateAdvancedSorts()
	DemonstrateLinearSorts()
	DemonstrateComplexityAnalysis()
	DemonstratePerformanceComparison()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  ALL SORTING ALGORITHMS DEMONSTRATED!    ║")
	fmt.Println("╚══════════════════════════════════════════╝")
}
