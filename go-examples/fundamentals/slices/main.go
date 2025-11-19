// ============================================
// SLICES IN GO - COMPLETE GUIDE
// ============================================
// Everything about slices from basics to advanced DSA operations

package main

import (
	"fmt"
	"sort"
)

/*
WHAT IS A SLICE?
----------------
A slice is a dynamic, flexible view into an underlying array. Unlike arrays,
slices can grow and shrink. They are the most commonly used data structure in Go.

Structure:
type slice struct {
    ptr *array     // pointer to underlying array
    len int        // number of elements in slice
    cap int        // capacity of underlying array
}

Key differences from arrays:
1. Dynamic size (can grow/shrink)
2. Reference type (points to underlying array)
3. Size is NOT part of the type
4. More efficient to pass to functions
*/

// ============================================
// 1. SLICE BASICS
// ============================================

func SliceBasics() {
	fmt.Println("\n=== SLICE BASICS ===")

	// Declaration (nil slice)
	var s1 []int
	fmt.Printf("Nil slice: %v, len=%d, cap=%d, nil=%v\n",
		s1, len(s1), cap(s1), s1 == nil)

	// Empty slice (not nil)
	s2 := []int{}
	fmt.Printf("Empty slice: %v, len=%d, cap=%d, nil=%v\n",
		s2, len(s2), cap(s2), s2 == nil)

	// Slice literal
	s3 := []int{1, 2, 3, 4, 5}
	fmt.Printf("Literal slice: %v, len=%d, cap=%d\n",
		s3, len(s3), cap(s3))

	// Using make - specifying length
	s4 := make([]int, 5)
	fmt.Printf("make([]int, 5): %v, len=%d, cap=%d\n",
		s4, len(s4), cap(s4))

	// Using make - specifying length and capacity
	s5 := make([]int, 5, 10)
	fmt.Printf("make([]int, 5, 10): %v, len=%d, cap=%d\n",
		s5, len(s5), cap(s5))

	// Different types
	intSlice := []int{1, 2, 3}
	stringSlice := []string{"a", "b", "c"}
	boolSlice := []bool{true, false, true}

	fmt.Printf("\nInt slice: %v\n", intSlice)
	fmt.Printf("String slice: %v\n", stringSlice)
	fmt.Printf("Bool slice: %v\n", boolSlice)
}

// ============================================
// 2. SLICE OPERATIONS
// ============================================

func SliceOperations() {
	fmt.Println("\n=== SLICE OPERATIONS ===")

	// Creating from array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]  // Elements at index 1, 2, 3
	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("Slice [1:4]: %v\n", slice)

	// Slicing operations
	s := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("\nOriginal: %v\n", s)
	fmt.Printf("s[2:5]: %v\n", s[2:5])    // Elements 2, 3, 4
	fmt.Printf("s[:5]: %v\n", s[:5])      // First 5 elements
	fmt.Printf("s[5:]: %v\n", s[5:])      // From 5 to end
	fmt.Printf("s[:]: %v\n", s[:])        // All elements (copy reference)

	// Append
	fmt.Println("\nAppend operations:")
	nums := []int{1, 2, 3}
	fmt.Printf("Original: %v\n", nums)

	nums = append(nums, 4)
	fmt.Printf("After append(4): %v\n", nums)

	nums = append(nums, 5, 6, 7)
	fmt.Printf("After append(5,6,7): %v\n", nums)

	// Append another slice
	more := []int{8, 9, 10}
	nums = append(nums, more...)
	fmt.Printf("After append(more...): %v\n", nums)

	// Copy
	fmt.Println("\nCopy operation:")
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, len(src))
	copied := copy(dst, src)
	fmt.Printf("Source: %v\n", src)
	fmt.Printf("Destination: %v\n", dst)
	fmt.Printf("Elements copied: %d\n", copied)
}

// ============================================
// 3. SLICE CAPACITY AND GROWTH
// ============================================

func SliceCapacityAndGrowth() {
	fmt.Println("\n=== SLICE CAPACITY AND GROWTH ===")

	s := make([]int, 0, 5)
	fmt.Printf("Initial: len=%d, cap=%d\n", len(s), cap(s))

	// Observe capacity growth
	for i := 0; i < 20; i++ {
		s = append(s, i)
		fmt.Printf("After append(%d): len=%d, cap=%d\n", i, len(s), cap(s))
	}

	fmt.Println("\nCapacity grows when len exceeds cap:")
	fmt.Println("- Typically doubles (or grows by ~25% for large slices)")
	fmt.Println("- New underlying array is allocated")
	fmt.Println("- Old data is copied to new array")

	// Pre-allocating for performance
	fmt.Println("\nPre-allocation example:")
	efficient := make([]int, 0, 100)
	fmt.Printf("Pre-allocated: len=%d, cap=%d\n", len(efficient), cap(efficient))

	for i := 0; i < 50; i++ {
		efficient = append(efficient, i)
	}
	fmt.Printf("After 50 appends: len=%d, cap=%d (no reallocation!)\n",
		len(efficient), cap(efficient))
}

// ============================================
// 4. SLICE AS REFERENCE TYPE
// ============================================

func SliceAsReferenceType() {
	fmt.Println("\n=== SLICE AS REFERENCE TYPE ===")

	// Slices share underlying array
	original := []int{1, 2, 3, 4, 5}
	reference := original

	fmt.Printf("Original: %v\n", original)
	fmt.Printf("Reference: %v\n", reference)

	// Modify through reference
	reference[0] = 100
	fmt.Printf("\nAfter reference[0] = 100:")
	fmt.Printf("Original: %v (changed!)\n", original)
	fmt.Printf("Reference: %v\n", reference)

	// Creating independent copy
	independent := make([]int, len(original))
	copy(independent, original)

	independent[0] = 999
	fmt.Printf("\nAfter independent[0] = 999:")
	fmt.Printf("Original: %v (unchanged)\n", original)
	fmt.Printf("Independent: %v (changed)\n", independent)

	// Slicing shares underlying array
	s1 := []int{1, 2, 3, 4, 5}
	s2 := s1[1:4]  // Shares underlying array

	fmt.Printf("\ns1: %v\n", s1)
	fmt.Printf("s2 (s1[1:4]): %v\n", s2)

	s2[0] = 999
	fmt.Printf("\nAfter s2[0] = 999:")
	fmt.Printf("s1: %v (changed at index 1!)\n", s1)
	fmt.Printf("s2: %v\n", s2)
}

// ============================================
// 5. ITERATING OVER SLICES
// ============================================

func IteratingSlices() {
	fmt.Println("\n=== ITERATING OVER SLICES ===")

	slice := []string{"Go", "Python", "Java", "JavaScript", "Rust"}

	// Method 1: Index-based loop
	fmt.Println("Method 1: Index-based loop")
	for i := 0; i < len(slice); i++ {
		fmt.Printf("  [%d] = %s\n", i, slice[i])
	}

	// Method 2: Range with index and value
	fmt.Println("\nMethod 2: Range (index and value)")
	for i, v := range slice {
		fmt.Printf("  [%d] = %s\n", i, v)
	}

	// Method 3: Range with value only
	fmt.Println("\nMethod 3: Range (value only)")
	for _, v := range slice {
		fmt.Printf("  %s\n", v)
	}

	// Method 4: Range with index only
	fmt.Println("\nMethod 4: Range (index only)")
	for i := range slice {
		fmt.Printf("  Index: %d\n", i)
	}

	// Reverse iteration
	fmt.Println("\nReverse iteration:")
	for i := len(slice) - 1; i >= 0; i-- {
		fmt.Printf("  [%d] = %s\n", i, slice[i])
	}

	// Modify during iteration (use index, not range value)
	fmt.Println("\nModifying during iteration:")
	numbers := []int{1, 2, 3, 4, 5}
	for i := range numbers {
		numbers[i] *= 2
	}
	fmt.Printf("Doubled: %v\n", numbers)
}

// ============================================
// 6. MULTI-DIMENSIONAL SLICES
// ============================================

func MultiDimensionalSlices() {
	fmt.Println("\n=== MULTI-DIMENSIONAL SLICES ===")

	// 2D slice (slice of slices)
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	fmt.Println("2D Slice (Matrix):")
	for i, row := range matrix {
		fmt.Printf("Row %d: ", i)
		for _, val := range row {
			fmt.Printf("%3d", val)
		}
		fmt.Println()
	}

	// Jagged slice (rows can have different lengths)
	jagged := [][]int{
		{1},
		{2, 3},
		{4, 5, 6},
		{7, 8, 9, 10},
	}

	fmt.Println("\nJagged Slice:")
	for i, row := range jagged {
		fmt.Printf("Row %d (len=%d): %v\n", i, len(row), row)
	}

	// Creating 2D slice with make
	rows, cols := 3, 4
	grid := make([][]int, rows)
	for i := range grid {
		grid[i] = make([]int, cols)
	}

	// Fill with values
	counter := 1
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			grid[i][j] = counter
			counter++
		}
	}

	fmt.Println("\nDynamic 2D Slice:")
	for _, row := range grid {
		fmt.Println(row)
	}

	// 3D slice
	cube := [][][]int{
		{
			{1, 2},
			{3, 4},
		},
		{
			{5, 6},
			{7, 8},
		},
	}

	fmt.Println("\n3D Slice:")
	for i, layer := range cube {
		fmt.Printf("Layer %d:\n", i)
		for _, row := range layer {
			fmt.Printf("  %v\n", row)
		}
	}
}

// ============================================
// 7. SLICE TRICKS AND PATTERNS
// ============================================

func SliceTricksAndPatterns() {
	fmt.Println("\n=== SLICE TRICKS AND PATTERNS ===")

	// Insert at index
	fmt.Println("1. Insert at index:")
	s := []int{1, 2, 4, 5}
	index := 2
	value := 3
	s = append(s[:index], append([]int{value}, s[index:]...)...)
	fmt.Printf("After inserting %d at index %d: %v\n", value, index, s)

	// Delete element at index
	fmt.Println("\n2. Delete at index:")
	s = []int{1, 2, 3, 4, 5}
	index = 2
	s = append(s[:index], s[index+1:]...)
	fmt.Printf("After deleting index %d: %v\n", index, s)

	// Remove duplicates
	fmt.Println("\n3. Remove duplicates:")
	original := []int{1, 2, 2, 3, 3, 3, 4, 5, 5}
	unique := removeDuplicates(original)
	fmt.Printf("Original: %v\n", original)
	fmt.Printf("Unique: %v\n", unique)

	// Reverse slice
	fmt.Println("\n4. Reverse slice:")
	s = []int{1, 2, 3, 4, 5}
	reversed := reverse(s)
	fmt.Printf("Original: %v\n", s)
	fmt.Printf("Reversed: %v\n", reversed)

	// Filter slice
	fmt.Println("\n5. Filter slice (evens only):")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filter(numbers, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Original: %v\n", numbers)
	fmt.Printf("Evens: %v\n", evens)

	// Map slice
	fmt.Println("\n6. Map slice (double values):")
	mapped := mapSlice([]int{1, 2, 3, 4, 5}, func(n int) int { return n * 2 })
	fmt.Printf("Doubled: %v\n", mapped)

	// Reduce/Fold
	fmt.Println("\n7. Reduce (sum):")
	sum := reduce([]int{1, 2, 3, 4, 5}, 0, func(acc, val int) int { return acc + val })
	fmt.Printf("Sum: %d\n", sum)

	// Chunk slice
	fmt.Println("\n8. Chunk slice:")
	chunked := chunk([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 3)
	fmt.Printf("Chunked by 3: %v\n", chunked)
}

func removeDuplicates(slice []int) []int {
	seen := make(map[int]bool)
	result := []int{}
	for _, val := range slice {
		if !seen[val] {
			seen[val] = true
			result = append(result, val)
		}
	}
	return result
}

func reverse(slice []int) []int {
	result := make([]int, len(slice))
	for i, v := range slice {
		result[len(slice)-1-i] = v
	}
	return result
}

func filter(slice []int, predicate func(int) bool) []int {
	result := []int{}
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func mapSlice(slice []int, transform func(int) int) []int {
	result := make([]int, len(slice))
	for i, v := range slice {
		result[i] = transform(v)
	}
	return result
}

func reduce(slice []int, initial int, accumulator func(int, int) int) int {
	result := initial
	for _, v := range slice {
		result = accumulator(result, v)
	}
	return result
}

func chunk(slice []int, size int) [][]int {
	var chunks [][]int
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}

// ============================================
// 8. SORTING AND SEARCHING
// ============================================

func SortingAndSearching() {
	fmt.Println("\n=== SORTING AND SEARCHING ===")

	// Sort integers
	ints := []int{64, 25, 12, 22, 11}
	fmt.Printf("Unsorted: %v\n", ints)
	sort.Ints(ints)
	fmt.Printf("Sorted: %v\n", ints)

	// Sort strings
	strings := []string{"banana", "apple", "cherry", "date"}
	fmt.Printf("\nUnsorted strings: %v\n", strings)
	sort.Strings(strings)
	fmt.Printf("Sorted strings: %v\n", strings)

	// Sort in reverse
	numbers := []int{1, 5, 3, 9, 2}
	sort.Sort(sort.Reverse(sort.IntSlice(numbers)))
	fmt.Printf("\nReverse sorted: %v\n", numbers)

	// Custom sort
	type Person struct {
		Name string
		Age  int
	}

	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Charlie", 35},
	}

	sort.Slice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})

	fmt.Println("\nPeople sorted by age:")
	for _, p := range people {
		fmt.Printf("  %s (%d)\n", p.Name, p.Age)
	}

	// Binary search (requires sorted slice)
	sorted := []int{1, 3, 5, 7, 9, 11, 13}
	target := 7
	index := sort.SearchInts(sorted, target)

	fmt.Printf("\nBinary search for %d in %v\n", target, sorted)
	if index < len(sorted) && sorted[index] == target {
		fmt.Printf("Found at index %d\n", index)
	} else {
		fmt.Printf("Not found\n")
	}

	// Linear search
	unsorted := []int{64, 25, 12, 22, 11}
	target = 22
	found := false
	foundIndex := -1

	for i, v := range unsorted {
		if v == target {
			found = true
			foundIndex = i
			break
		}
	}

	fmt.Printf("\nLinear search for %d in %v\n", target, unsorted)
	if found {
		fmt.Printf("Found at index %d\n", foundIndex)
	} else {
		fmt.Printf("Not found\n")
	}
}

// ============================================
// 9. SLICE-BASED DATA STRUCTURES
// ============================================

// Stack implementation using slice
type Stack struct {
	items []int
}

func (s *Stack) Push(item int) {
	s.items = append(s.items, item)
}

func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, true
}

func (s *Stack) Peek() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	return s.items[len(s.items)-1], true
}

func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack) Size() int {
	return len(s.items)
}

// Queue implementation using slice
type Queue struct {
	items []int
}

func (q *Queue) Enqueue(item int) {
	q.items = append(q.items, item)
}

func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func (q *Queue) Size() int {
	return len(q.items)
}

func SliceBasedDataStructures() {
	fmt.Println("\n=== SLICE-BASED DATA STRUCTURES ===")

	// Stack demo
	fmt.Println("Stack (LIFO):")
	stack := &Stack{}
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	fmt.Printf("Stack size: %d\n", stack.Size())

	for !stack.IsEmpty() {
		item, _ := stack.Pop()
		fmt.Printf("Popped: %d\n", item)
	}

	// Queue demo
	fmt.Println("\nQueue (FIFO):")
	queue := &Queue{}
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	fmt.Printf("Queue size: %d\n", queue.Size())

	for !queue.IsEmpty() {
		item, _ := queue.Dequeue()
		fmt.Printf("Dequeued: %d\n", item)
	}
}

// ============================================
// 10. PRACTICAL EXAMPLES
// ============================================

func PracticalExamples() {
	fmt.Println("\n=== PRACTICAL EXAMPLES ===")

	// Example 1: Finding max and min
	numbers := []int{64, 25, 12, 22, 11, 90, 5}
	max, min := numbers[0], numbers[0]

	for _, n := range numbers {
		if n > max {
			max = n
		}
		if n < min {
			min = n
		}
	}

	fmt.Printf("Numbers: %v\n", numbers)
	fmt.Printf("Max: %d, Min: %d\n", max, min)

	// Example 2: Frequency counter
	items := []string{"apple", "banana", "apple", "cherry", "banana", "apple"}
	frequency := make(map[string]int)

	for _, item := range items {
		frequency[item]++
	}

	fmt.Println("\nItem frequency:")
	for item, count := range frequency {
		fmt.Printf("  %s: %d\n", item, count)
	}

	// Example 3: Sliding window (max in each window of size 3)
	arr := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3

	fmt.Printf("\nSliding window max (k=%d):\n", k)
	fmt.Printf("Array: %v\n", arr)

	for i := 0; i <= len(arr)-k; i++ {
		window := arr[i : i+k]
		max := window[0]
		for _, v := range window {
			if v > max {
				max = v
			}
		}
		fmt.Printf("Window %v: max = %d\n", window, max)
	}

	// Example 4: Two sum problem
	nums := []int{2, 7, 11, 15}
	target := 9

	fmt.Printf("\nTwo Sum (target=%d):\n", target)
	fmt.Printf("Array: %v\n", nums)

	found := false
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				fmt.Printf("Indices: [%d, %d], Values: [%d, %d]\n",
					i, j, nums[i], nums[j])
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	// Example 5: Merge sorted slices
	slice1 := []int{1, 3, 5, 7}
	slice2 := []int{2, 4, 6, 8}
	merged := mergeSorted(slice1, slice2)

	fmt.Printf("\nMerge sorted slices:\n")
	fmt.Printf("Slice 1: %v\n", slice1)
	fmt.Printf("Slice 2: %v\n", slice2)
	fmt.Printf("Merged: %v\n", merged)
}

func mergeSorted(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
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

// ============================================
// 11. PERFORMANCE CONSIDERATIONS
// ============================================

func PerformanceConsiderations() {
	fmt.Println("\n=== PERFORMANCE CONSIDERATIONS ===")

	import "time"

	// Pre-allocation vs. dynamic growth
	n := 100000

	// Without pre-allocation
	start := time.Now()
	var s1 []int
	for i := 0; i < n; i++ {
		s1 = append(s1, i)
	}
	without := time.Since(start)

	// With pre-allocation
	start = time.Now()
	s2 := make([]int, 0, n)
	for i := 0; i < n; i++ {
		s2 = append(s2, i)
	}
	with := time.Since(start)

	fmt.Printf("Appending %d elements:\n", n)
	fmt.Printf("Without pre-allocation: %v\n", without)
	fmt.Printf("With pre-allocation: %v\n", with)
	fmt.Printf("Speedup: %.2fx\n", float64(without)/float64(with))

	fmt.Println("\nBest practices:")
	fmt.Println("1. Pre-allocate when final size is known")
	fmt.Println("2. Use cap to avoid unnecessary allocations")
	fmt.Println("3. Copy slices when you need independence")
	fmt.Println("4. Be aware of underlying array sharing")
	fmt.Println("5. Use append efficiently (avoid in tight loops)")
}

import "time"

// ============================================
// 12. COMMON PITFALLS
// ============================================

func CommonPitfalls() {
	fmt.Println("\n=== COMMON PITFALLS ===")

	// Pitfall 1: Loop variable capture
	fmt.Println("Pitfall 1: Loop variable capture")
	funcs := []func(){}
	slice := []int{1, 2, 3}

	for _, v := range slice {
		// WRONG: captures the variable v
		// funcs = append(funcs, func() { fmt.Println(v) })

		// CORRECT: create new variable
		v := v
		funcs = append(funcs, func() { fmt.Println(v) })
	}

	fmt.Print("Calling functions: ")
	for _, f := range funcs {
		f()
	}

	// Pitfall 2: Slice modification during iteration
	fmt.Println("\nPitfall 2: Modifying during iteration")
	s := []int{1, 2, 3, 4, 5}
	fmt.Printf("Original: %v\n", s)

	// Creating new slice instead of modifying
	filtered := []int{}
	for _, v := range s {
		if v%2 == 0 {
			filtered = append(filtered, v)
		}
	}
	fmt.Printf("Filtered (evens): %v\n", filtered)

	// Pitfall 3: Nil vs empty slice
	fmt.Println("\nPitfall 3: Nil vs empty slice")
	var nilSlice []int
	emptySlice := []int{}

	fmt.Printf("Nil slice: %v, len=%d, nil=%v\n",
		nilSlice, len(nilSlice), nilSlice == nil)
	fmt.Printf("Empty slice: %v, len=%d, nil=%v\n",
		emptySlice, len(emptySlice), emptySlice == nil)

	// Both are safe to use with len(), append(), range
	fmt.Println("Both work with len(), append(), range")

	// Pitfall 4: Appending to a slice with limited capacity
	fmt.Println("\nPitfall 4: Shared underlying array")
	original := []int{1, 2, 3}
	sliced := original[:2]

	fmt.Printf("Original: %v (cap=%d)\n", original, cap(original))
	fmt.Printf("Sliced: %v (cap=%d)\n", sliced, cap(sliced))

	sliced = append(sliced, 999)
	fmt.Printf("After append to sliced:\n")
	fmt.Printf("Original: %v (modified!)\n", original)
	fmt.Printf("Sliced: %v\n", sliced)
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║     SLICES IN GO - COMPLETE GUIDE        ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	SliceBasics()
	SliceOperations()
	SliceCapacityAndGrowth()
	SliceAsReferenceType()
	IteratingSlices()
	MultiDimensionalSlices()
	SliceTricksAndPatterns()
	SortingAndSearching()
	SliceBasedDataStructures()
	PracticalExamples()
	PerformanceConsiderations()
	CommonPitfalls()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      ALL SLICE EXAMPLES COMPLETE!        ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	fmt.Println("\nNext: Explore advanced data structures!")
}
