// ============================================
// SEARCHING ALGORITHMS IN GO - COMPLETE GUIDE
// ============================================
// Linear, Binary, and Advanced Search Techniques

package main

import (
	"fmt"
	"math"
)

// ============================================
// 1. LINEAR SEARCH
// ============================================

// LinearSearch searches for target using linear search
// Time: O(n), Space: O(1)
func LinearSearch(arr []int, target int) int {
	for i, val := range arr {
		if val == target {
			return i
		}
	}
	return -1
}

// LinearSearchAll finds all occurrences
func LinearSearchAll(arr []int, target int) []int {
	indices := []int{}

	for i, val := range arr {
		if val == target {
			indices = append(indices, i)
		}
	}

	return indices
}

// ============================================
// 2. BINARY SEARCH
// ============================================

// BinarySearch searches in sorted array using binary search
// Time: O(log n), Space: O(1)
func BinarySearch(arr []int, target int) int {
	left, right := 0, len(arr)-1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			return mid
		}

		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

// BinarySearchRecursive implements recursive binary search
func BinarySearchRecursive(arr []int, target int) int {
	return binarySearchHelper(arr, target, 0, len(arr)-1)
}

func binarySearchHelper(arr []int, target, left, right int) int {
	if left > right {
		return -1
	}

	mid := left + (right-left)/2

	if arr[mid] == target {
		return mid
	}

	if arr[mid] < target {
		return binarySearchHelper(arr, target, mid+1, right)
	}

	return binarySearchHelper(arr, target, left, mid-1)
}

// BinarySearchFirstOccurrence finds first occurrence in sorted array with duplicates
func BinarySearchFirstOccurrence(arr []int, target int) int {
	left, right := 0, len(arr)-1
	result := -1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			result = mid
			right = mid - 1 // Continue searching in left half
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

// BinarySearchLastOccurrence finds last occurrence
func BinarySearchLastOccurrence(arr []int, target int) int {
	left, right := 0, len(arr)-1
	result := -1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			result = mid
			left = mid + 1 // Continue searching in right half
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

// CountOccurrences counts occurrences using binary search
func CountOccurrences(arr []int, target int) int {
	first := BinarySearchFirstOccurrence(arr, target)
	if first == -1 {
		return 0
	}

	last := BinarySearchLastOccurrence(arr, target)
	return last - first + 1
}

// ============================================
// 3. JUMP SEARCH
// ============================================

// JumpSearch searches using jump search
// Time: O(√n), Space: O(1)
func JumpSearch(arr []int, target int) int {
	n := len(arr)
	step := int(math.Sqrt(float64(n)))
	prev := 0

	// Jump to find the block
	for arr[min(step, n)-1] < target {
		prev = step
		step += int(math.Sqrt(float64(n)))

		if prev >= n {
			return -1
		}
	}

	// Linear search in the block
	for arr[prev] < target {
		prev++

		if prev == min(step, n) {
			return -1
		}
	}

	if arr[prev] == target {
		return prev
	}

	return -1
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ============================================
// 4. INTERPOLATION SEARCH
// ============================================

// InterpolationSearch uses interpolation search for uniformly distributed data
// Time: O(log log n) average, O(n) worst, Space: O(1)
func InterpolationSearch(arr []int, target int) int {
	left, right := 0, len(arr)-1

	for left <= right && target >= arr[left] && target <= arr[right] {
		if left == right {
			if arr[left] == target {
				return left
			}
			return -1
		}

		// Probing position using interpolation formula
		pos := left + int(float64(right-left)/float64(arr[right]-arr[left])*float64(target-arr[left]))

		if arr[pos] == target {
			return pos
		}

		if arr[pos] < target {
			left = pos + 1
		} else {
			right = pos - 1
		}
	}

	return -1
}

// ============================================
// 5. EXPONENTIAL SEARCH
// ============================================

// ExponentialSearch uses exponential search
// Time: O(log n), Space: O(1)
func ExponentialSearch(arr []int, target int) int {
	n := len(arr)

	if arr[0] == target {
		return 0
	}

	// Find range for binary search
	i := 1
	for i < n && arr[i] <= target {
		i *= 2
	}

	// Binary search in the found range
	return binarySearchRange(arr, target, i/2, min(i, n-1))
}

func binarySearchRange(arr []int, target, left, right int) int {
	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			return mid
		}

		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

// ============================================
// 6. TERNARY SEARCH
// ============================================

// TernarySearch divides array into three parts
// Time: O(log₃ n), Space: O(1)
func TernarySearch(arr []int, target int) int {
	return ternarySearchHelper(arr, target, 0, len(arr)-1)
}

func ternarySearchHelper(arr []int, target, left, right int) int {
	if left > right {
		return -1
	}

	mid1 := left + (right-left)/3
	mid2 := right - (right-left)/3

	if arr[mid1] == target {
		return mid1
	}

	if arr[mid2] == target {
		return mid2
	}

	if target < arr[mid1] {
		return ternarySearchHelper(arr, target, left, mid1-1)
	}

	if target > arr[mid2] {
		return ternarySearchHelper(arr, target, mid2+1, right)
	}

	return ternarySearchHelper(arr, target, mid1+1, mid2-1)
}

// ============================================
// 7. FIBONACCI SEARCH
// ============================================

// FibonacciSearch uses Fibonacci numbers for searching
// Time: O(log n), Space: O(1)
func FibonacciSearch(arr []int, target int) int {
	n := len(arr)

	// Initialize Fibonacci numbers
	fibMMinus2 := 0 // (m-2)'th Fibonacci number
	fibMMinus1 := 1 // (m-1)'th Fibonacci number
	fibM := fibMMinus2 + fibMMinus1 // m'th Fibonacci

	// Find smallest Fibonacci number >= n
	for fibM < n {
		fibMMinus2 = fibMMinus1
		fibMMinus1 = fibM
		fibM = fibMMinus2 + fibMMinus1
	}

	offset := -1

	for fibM > 1 {
		i := min(offset+fibMMinus2, n-1)

		if arr[i] < target {
			fibM = fibMMinus1
			fibMMinus1 = fibMMinus2
			fibMMinus2 = fibM - fibMMinus1
			offset = i
		} else if arr[i] > target {
			fibM = fibMMinus2
			fibMMinus1 = fibMMinus1 - fibMMinus2
			fibMMinus2 = fibM - fibMMinus1
		} else {
			return i
		}
	}

	// Check last element
	if fibMMinus1 == 1 && offset+1 < n && arr[offset+1] == target {
		return offset + 1
	}

	return -1
}

// ============================================
// 8. SEARCH IN ROTATED SORTED ARRAY
// ============================================

// SearchRotatedArray searches in rotated sorted array
// Time: O(log n), Space: O(1)
func SearchRotatedArray(arr []int, target int) int {
	left, right := 0, len(arr)-1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			return mid
		}

		// Check which half is sorted
		if arr[left] <= arr[mid] {
			// Left half is sorted
			if target >= arr[left] && target < arr[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else {
			// Right half is sorted
			if target > arr[mid] && target <= arr[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	return -1
}

// ============================================
// 9. SEARCH IN 2D MATRIX
// ============================================

// Search2DMatrix searches in row and column sorted matrix
// Time: O(m + n), Space: O(1)
func Search2DMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return false
	}

	m, n := len(matrix), len(matrix[0])
	row, col := 0, n-1 // Start from top-right

	for row < m && col >= 0 {
		if matrix[row][col] == target {
			return true
		}

		if matrix[row][col] > target {
			col-- // Move left
		} else {
			row++ // Move down
		}
	}

	return false
}

// ============================================
// 10. FIND PEAK ELEMENT
// ============================================

// FindPeakElement finds a peak element in unsorted array
// Time: O(log n), Space: O(1)
func FindPeakElement(arr []int) int {
	left, right := 0, len(arr)-1

	for left < right {
		mid := left + (right-left)/2

		if arr[mid] > arr[mid+1] {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return left
}

// ============================================
// 11. FIND MINIMUM IN ROTATED ARRAY
// ============================================

// FindMinRotated finds minimum in rotated sorted array
// Time: O(log n), Space: O(1)
func FindMinRotated(arr []int) int {
	left, right := 0, len(arr)-1

	for left < right {
		mid := left + (right-left)/2

		if arr[mid] > arr[right] {
			left = mid + 1
		} else {
			right = mid
		}
	}

	return left
}

// ============================================
// 12. SQUARE ROOT USING BINARY SEARCH
// ============================================

// SqrtBinarySearch finds integer square root using binary search
// Time: O(log n), Space: O(1)
func SqrtBinarySearch(x int) int {
	if x < 2 {
		return x
	}

	left, right := 0, x
	result := 0

	for left <= right {
		mid := left + (right-left)/2

		if mid*mid == x {
			return mid
		}

		if mid*mid < x {
			result = mid
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

// ============================================
// DEMONSTRATION FUNCTIONS
// ============================================

func DemonstrateBasicSearch() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║       BASIC SEARCH ALGORITHMS            ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	arr := []int{64, 34, 25, 12, 22, 11, 90}
	target := 22

	fmt.Printf("\nArray: %v\n", arr)
	fmt.Printf("Target: %d\n", target)

	fmt.Println("\n1. Linear Search:")
	index := LinearSearch(arr, target)
	if index != -1 {
		fmt.Printf("   Found at index: %d\n", index)
	} else {
		fmt.Println("   Not found")
	}

	// With duplicates
	arr2 := []int{5, 2, 8, 2, 9, 2, 3}
	fmt.Printf("\nArray with duplicates: %v\n", arr2)
	fmt.Printf("Finding all occurrences of 2:\n")
	indices := LinearSearchAll(arr2, 2)
	fmt.Printf("   Found at indices: %v\n", indices)
}

func DemonstrateBinarySearch() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║         BINARY SEARCH                    ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	arr := []int{11, 12, 22, 25, 34, 64, 90}
	target := 25

	fmt.Printf("\nSorted array: %v\n", arr)
	fmt.Printf("Target: %d\n", target)

	fmt.Println("\n1. Iterative Binary Search:")
	index := BinarySearch(arr, target)
	fmt.Printf("   Found at index: %d\n", index)

	fmt.Println("\n2. Recursive Binary Search:")
	index = BinarySearchRecursive(arr, target)
	fmt.Printf("   Found at index: %d\n", index)

	// With duplicates
	arr2 := []int{1, 2, 2, 2, 3, 4, 5}
	fmt.Printf("\nArray with duplicates: %v\n", arr2)
	fmt.Println("Finding first and last occurrence of 2:")

	first := BinarySearchFirstOccurrence(arr2, 2)
	last := BinarySearchLastOccurrence(arr2, 2)
	count := CountOccurrences(arr2, 2)

	fmt.Printf("   First occurrence: %d\n", first)
	fmt.Printf("   Last occurrence: %d\n", last)
	fmt.Printf("   Total count: %d\n", count)
}

func DemonstrateAdvancedSearch() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      ADVANCED SEARCH ALGORITHMS          ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	arr := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89}
	target := 55

	fmt.Printf("\nSorted array: %v\n", arr)
	fmt.Printf("Target: %d\n", target)

	fmt.Println("\n1. Jump Search:")
	index := JumpSearch(arr, target)
	fmt.Printf("   Found at index: %d\n", index)

	fmt.Println("\n2. Interpolation Search:")
	index = InterpolationSearch(arr, target)
	fmt.Printf("   Found at index: %d\n", index)

	fmt.Println("\n3. Exponential Search:")
	index = ExponentialSearch(arr, target)
	fmt.Printf("   Found at index: %d\n", index)

	fmt.Println("\n4. Ternary Search:")
	index = TernarySearch(arr, target)
	fmt.Printf("   Found at index: %d\n", index)

	fmt.Println("\n5. Fibonacci Search:")
	index = FibonacciSearch(arr, target)
	fmt.Printf("   Found at index: %d\n", index)
}

func DemonstrateSpecialCases() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║         SPECIAL SEARCH CASES             ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// Rotated array
	fmt.Println("\n1. Search in Rotated Sorted Array:")
	rotated := []int{4, 5, 6, 7, 0, 1, 2}
	fmt.Printf("   Rotated array: %v\n", rotated)
	index := SearchRotatedArray(rotated, 0)
	fmt.Printf("   Searching for 0: Found at index %d\n", index)

	// 2D Matrix
	fmt.Println("\n2. Search in 2D Matrix:")
	matrix := [][]int{
		{1, 4, 7, 11},
		{2, 5, 8, 12},
		{3, 6, 9, 16},
		{10, 13, 14, 17},
	}
	fmt.Println("   Matrix:")
	for _, row := range matrix {
		fmt.Printf("   %v\n", row)
	}
	found := Search2DMatrix(matrix, 5)
	fmt.Printf("   Searching for 5: %v\n", found)

	// Peak element
	fmt.Println("\n3. Find Peak Element:")
	arr := []int{1, 3, 20, 4, 1, 0}
	fmt.Printf("   Array: %v\n", arr)
	peakIdx := FindPeakElement(arr)
	fmt.Printf("   Peak element at index %d: %d\n", peakIdx, arr[peakIdx])

	// Minimum in rotated array
	fmt.Println("\n4. Find Minimum in Rotated Array:")
	minIdx := FindMinRotated(rotated)
	fmt.Printf("   Rotated array: %v\n", rotated)
	fmt.Printf("   Minimum at index %d: %d\n", minIdx, rotated[minIdx])

	// Square root
	fmt.Println("\n5. Integer Square Root:")
	numbers := []int{4, 8, 16, 24, 100}
	for _, num := range numbers {
		sqrt := SqrtBinarySearch(num)
		fmt.Printf("   sqrt(%d) = %d\n", num, sqrt)
	}
}

func DemonstrateComplexityAnalysis() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      SEARCH COMPLEXITY ANALYSIS          ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	fmt.Println("\n┌──────────────────────┬────────────┬────────────┬────────────────────┐")
	fmt.Println("│    Algorithm         │    Time    │   Space    │   Requirements     │")
	fmt.Println("├──────────────────────┼────────────┼────────────┼────────────────────┤")
	fmt.Println("│ Linear Search        │    O(n)    │    O(1)    │ None               │")
	fmt.Println("│ Binary Search        │  O(log n)  │    O(1)    │ Sorted array       │")
	fmt.Println("│ Jump Search          │   O(√n)    │    O(1)    │ Sorted array       │")
	fmt.Println("│ Interpolation Search │O(log log n)│    O(1)    │ Uniformly dist.    │")
	fmt.Println("│ Exponential Search   │  O(log n)  │    O(1)    │ Sorted, unbounded  │")
	fmt.Println("│ Ternary Search       │ O(log₃ n)  │    O(1)    │ Sorted array       │")
	fmt.Println("│ Fibonacci Search     │  O(log n)  │    O(1)    │ Sorted array       │")
	fmt.Println("└──────────────────────┴────────────┴────────────┴────────────────────┘")

	fmt.Println("\nWhen to use which search algorithm:")
	fmt.Println("• Linear Search: Unsorted data, small arrays")
	fmt.Println("• Binary Search: Sorted data, general purpose")
	fmt.Println("• Jump Search: Large sorted arrays, better than linear")
	fmt.Println("• Interpolation: Uniformly distributed sorted data")
	fmt.Println("• Exponential: Unbounded/infinite sorted arrays")
	fmt.Println("• Ternary: Unimodal functions (finding max/min)")
	fmt.Println("• Fibonacci: Division operation is costly")
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║ SEARCHING ALGORITHMS - COMPLETE GUIDE    ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	DemonstrateBasicSearch()
	DemonstrateBinarySearch()
	DemonstrateAdvancedSearch()
	DemonstrateSpecialCases()
	DemonstrateComplexityAnalysis()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║ ALL SEARCH ALGORITHMS DEMONSTRATED!      ║")
	fmt.Println("╚══════════════════════════════════════════╝")
}
