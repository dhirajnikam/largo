// ============================================
// ARRAYS IN GO - COMPLETE GUIDE
// ============================================
// Everything about arrays from basics to advanced

package main

import (
	"fmt"
	"reflect"
	"sort"
)

/*
WHAT IS AN ARRAY?
-----------------
An array is a fixed-size sequence of elements of the same type. The size
is part of the array's type, so [5]int and [10]int are different types.

Arrays in Go are:
1. Fixed size (size cannot change after declaration)
2. Zero-indexed (first element is at index 0)
3. Value types (copied when assigned or passed to functions)
4. Stored contiguously in memory

Syntax:
var arr [size]Type
*/

// ============================================
// 1. ARRAY BASICS
// ============================================

func ArrayBasics() {
	fmt.Println("\n=== ARRAY BASICS ===")

	// Declaration with zero values
	var arr1 [5]int // All elements initialized to 0
	fmt.Printf("Zero-value array: %v\n", arr1)

	// Declaration with initialization
	arr2 := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("Initialized array: %v\n", arr2)

	// Partial initialization (rest are zero values)
	arr3 := [5]int{1, 2}
	fmt.Printf("Partial initialization: %v\n", arr3)

	// Auto size using ...
	arr4 := [...]int{1, 2, 3, 4, 5, 6}
	fmt.Printf("Auto-sized array: %v (length: %d)\n", arr4, len(arr4))

	// Initialize specific indices
	arr5 := [5]int{0: 10, 2: 20, 4: 40}
	fmt.Printf("Specific indices: %v\n", arr5)

	// Different types
	var intArr [3]int = [3]int{1, 2, 3}
	var floatArr [3]float64 = [3]float64{1.1, 2.2, 3.3}
	var strArr [3]string = [3]string{"a", "b", "c"}
	var boolArr [3]bool = [3]bool{true, false, true}

	fmt.Printf("Int array: %v\n", intArr)
	fmt.Printf("Float array: %v\n", floatArr)
	fmt.Printf("String array: %v\n", strArr)
	fmt.Printf("Bool array: %v\n", boolArr)
}

// ============================================
// 2. ARRAY PROPERTIES
// ============================================

func ArrayProperties() {
	fmt.Println("\n=== ARRAY PROPERTIES ===")

	arr := [5]int{10, 20, 30, 40, 50}

	// Length
	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("Length: %d\n", len(arr))

	// Type
	fmt.Printf("Type: %T\n", arr)

	// Size matters! These are DIFFERENT types
	arr1 := [5]int{1, 2, 3, 4, 5}
	arr2 := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Printf("\nType of [5]int: %T\n", arr1)
	fmt.Printf("Type of [10]int: %T\n", arr2)
	fmt.Printf("Are they the same type? %v\n", reflect.TypeOf(arr1) == reflect.TypeOf(arr2))

	// Memory size
	fmt.Printf("\nSize of [5]int array: %d bytes\n", unsafe.Sizeof(arr1))
	fmt.Printf("Size of [10]int array: %d bytes\n", unsafe.Sizeof(arr2))
}

import "unsafe"

// ============================================
// 3. ACCESSING AND MODIFYING ELEMENTS
// ============================================

func AccessingAndModifying() {
	fmt.Println("\n=== ACCESSING AND MODIFYING ===")

	arr := [5]int{10, 20, 30, 40, 50}

	// Accessing elements
	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("First element: arr[0] = %d\n", arr[0])
	fmt.Printf("Last element: arr[%d] = %d\n", len(arr)-1, arr[len(arr)-1])
	fmt.Printf("Middle element: arr[2] = %d\n", arr[2])

	// Modifying elements
	arr[0] = 100
	arr[4] = 500
	fmt.Printf("After modification: %v\n", arr)

	// Range-based access (safe, won't panic)
	for i := 0; i < len(arr); i++ {
		fmt.Printf("Index %d: %d\n", i, arr[i])
	}

	// Out of bounds access causes PANIC
	// arr[10] = 100  // This would panic!
	fmt.Println("\nNote: Accessing arr[10] would cause a panic (index out of range)")
}

// ============================================
// 4. ITERATING OVER ARRAYS
// ============================================

func IteratingArrays() {
	fmt.Println("\n=== ITERATING OVER ARRAYS ===")

	arr := [5]string{"Go", "Python", "Java", "JavaScript", "Rust"}

	// Method 1: Index-based loop
	fmt.Println("Method 1: Index-based loop")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("  [%d] = %s\n", i, arr[i])
	}

	// Method 2: Range with index and value
	fmt.Println("\nMethod 2: Range (index and value)")
	for index, value := range arr {
		fmt.Printf("  [%d] = %s\n", index, value)
	}

	// Method 3: Range with value only
	fmt.Println("\nMethod 3: Range (value only)")
	for _, value := range arr {
		fmt.Printf("  %s\n", value)
	}

	// Method 4: Range with index only
	fmt.Println("\nMethod 4: Range (index only)")
	for index := range arr {
		fmt.Printf("  Index: %d\n", index)
	}

	// Reverse iteration
	fmt.Println("\nReverse iteration:")
	for i := len(arr) - 1; i >= 0; i-- {
		fmt.Printf("  [%d] = %s\n", i, arr[i])
	}
}

// ============================================
// 5. MULTI-DIMENSIONAL ARRAYS
// ============================================

func MultiDimensionalArrays() {
	fmt.Println("\n=== MULTI-DIMENSIONAL ARRAYS ===")

	// 2D array (matrix)
	var matrix [3][4]int

	// Initialize 2D array
	matrix = [3][4]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
	}

	fmt.Println("2D Array (Matrix):")
	for i := 0; i < 3; i++ {
		for j := 0; j < 4; j++ {
			fmt.Printf("%4d", matrix[i][j])
		}
		fmt.Println()
	}

	// Accessing elements
	fmt.Printf("\nElement at [1][2]: %d\n", matrix[1][2])
	fmt.Printf("Element at [2][3]: %d\n", matrix[2][3])

	// 3D array
	var cube [2][2][2]int = [2][2][2]int{
		{
			{1, 2},
			{3, 4},
		},
		{
			{5, 6},
			{7, 8},
		},
	}

	fmt.Println("\n3D Array (Cube):")
	for i := 0; i < 2; i++ {
		fmt.Printf("Layer %d:\n", i)
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				fmt.Printf("%d ", cube[i][j][k])
			}
			fmt.Println()
		}
	}

	// Practical example: Tic-tac-toe board
	board := [3][3]string{
		{"X", "O", "X"},
		{"O", "X", "O"},
		{"X", "X", "O"},
	}

	fmt.Println("\nTic-Tac-Toe Board:")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Printf(" %s ", board[i][j])
			if j < 2 {
				fmt.Print("|")
			}
		}
		fmt.Println()
		if i < 2 {
			fmt.Println("---|---|---")
		}
	}
}

// ============================================
// 6. ARRAYS AS VALUE TYPES
// ============================================

func ArraysAsValueTypes() {
	fmt.Println("\n=== ARRAYS AS VALUE TYPES ===")

	// Arrays are copied when assigned
	arr1 := [3]int{1, 2, 3}
	arr2 := arr1 // Creates a COPY

	fmt.Printf("Original array: %v\n", arr1)
	fmt.Printf("Copied array: %v\n", arr2)

	// Modify the copy
	arr2[0] = 100

	fmt.Printf("\nAfter modifying copy:")
	fmt.Printf("Original array: %v (unchanged)\n", arr1)
	fmt.Printf("Copied array: %v (modified)\n", arr2)

	// Arrays are copied when passed to functions
	fmt.Println("\nPassing to function:")
	modifyArray(arr1)
	fmt.Printf("After function call: %v (unchanged)\n", arr1)

	// Use pointers to modify original
	fmt.Println("\nPassing pointer to function:")
	modifyArrayPointer(&arr1)
	fmt.Printf("After pointer function call: %v (modified)\n", arr1)
}

func modifyArray(arr [3]int) {
	arr[0] = 999
	fmt.Printf("Inside function: %v\n", arr)
}

func modifyArrayPointer(arr *[3]int) {
	arr[0] = 999
	fmt.Printf("Inside pointer function: %v\n", *arr)
}

// ============================================
// 7. ARRAY COMPARISON
// ============================================

func ArrayComparison() {
	fmt.Println("\n=== ARRAY COMPARISON ===")

	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	arr3 := [3]int{3, 2, 1}

	// Arrays can be compared with == and !=
	fmt.Printf("arr1: %v\n", arr1)
	fmt.Printf("arr2: %v\n", arr2)
	fmt.Printf("arr3: %v\n", arr3)

	fmt.Printf("\narr1 == arr2: %v\n", arr1 == arr2)
	fmt.Printf("arr1 == arr3: %v\n", arr1 == arr3)
	fmt.Printf("arr1 != arr3: %v\n", arr1 != arr3)

	// Different sized arrays cannot be compared
	// arr4 := [5]int{1, 2, 3, 4, 5}
	// arr1 == arr4 // Compile error!

	// Arrays of non-comparable types cannot be compared
	// arrOfMaps := [2]map[string]int{{}, {}}
	// Cannot use == on arrOfMaps
}

// ============================================
// 8. ARRAY OPERATIONS
// ============================================

func ArrayOperations() {
	fmt.Println("\n=== ARRAY OPERATIONS ===")

	arr := [5]int{64, 25, 12, 22, 11}

	// Find maximum
	max := arr[0]
	for _, v := range arr {
		if v > max {
			max = v
		}
	}
	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("Maximum: %d\n", max)

	// Find minimum
	min := arr[0]
	for _, v := range arr {
		if v < min {
			min = v
		}
	}
	fmt.Printf("Minimum: %d\n", min)

	// Sum
	sum := 0
	for _, v := range arr {
		sum += v
	}
	fmt.Printf("Sum: %d\n", sum)

	// Average
	avg := float64(sum) / float64(len(arr))
	fmt.Printf("Average: %.2f\n", avg)

	// Search (linear search)
	target := 22
	found := false
	index := -1
	for i, v := range arr {
		if v == target {
			found = true
			index = i
			break
		}
	}
	if found {
		fmt.Printf("\nSearching for %d: Found at index %d\n", target, index)
	} else {
		fmt.Printf("\nSearching for %d: Not found\n", target)
	}

	// Reverse array
	reversed := [5]int{}
	for i := 0; i < len(arr); i++ {
		reversed[i] = arr[len(arr)-1-i]
	}
	fmt.Printf("\nOriginal: %v\n", arr)
	fmt.Printf("Reversed: %v\n", reversed)
}

// ============================================
// 9. SORTING ARRAYS
// ============================================

func SortingArrays() {
	fmt.Println("\n=== SORTING ARRAYS ===")

	arr := [6]int{64, 25, 12, 22, 11, 90}
	fmt.Printf("Original array: %v\n", arr)

	// Convert to slice for sorting (arrays can't be sorted directly)
	slice := arr[:]
	sort.Ints(slice)
	copy(arr[:], slice)

	fmt.Printf("Sorted array: %v\n", arr)

	// Sort in descending order
	arr2 := [6]int{64, 25, 12, 22, 11, 90}
	slice2 := arr2[:]
	sort.Sort(sort.Reverse(sort.IntSlice(slice2)))
	copy(arr2[:], slice2)

	fmt.Printf("Descending order: %v\n", arr2)

	// Manual bubble sort (for demonstration)
	arr3 := [6]int{64, 25, 12, 22, 11, 90}
	fmt.Printf("\nBubble sort demonstration:")
	fmt.Printf("Before: %v\n", arr3)

	for i := 0; i < len(arr3); i++ {
		for j := 0; j < len(arr3)-i-1; j++ {
			if arr3[j] > arr3[j+1] {
				arr3[j], arr3[j+1] = arr3[j+1], arr3[j]
			}
		}
	}

	fmt.Printf("After: %v\n", arr3)
}

// ============================================
// 10. ARRAY OF STRUCTS
// ============================================

type Person struct {
	Name string
	Age  int
}

func ArrayOfStructs() {
	fmt.Println("\n=== ARRAY OF STRUCTS ===")

	// Array of structs
	people := [3]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
		{Name: "Charlie", Age: 35},
	}

	fmt.Println("People:")
	for i, person := range people {
		fmt.Printf("%d. %s (Age: %d)\n", i+1, person.Name, person.Age)
	}

	// Find oldest person
	oldest := people[0]
	for _, person := range people {
		if person.Age > oldest.Age {
			oldest = person
		}
	}
	fmt.Printf("\nOldest person: %s (%d years old)\n", oldest.Name, oldest.Age)

	// Modify struct in array
	people[1].Age = 26
	fmt.Printf("\nAfter birthday - Bob's age: %d\n", people[1].Age)
}

// ============================================
// 11. PRACTICAL EXAMPLES
// ============================================

func PracticalExamples() {
	fmt.Println("\n=== PRACTICAL EXAMPLES ===")

	// Example 1: Grade calculation
	grades := [5]int{85, 90, 78, 92, 88}

	sum := 0
	for _, grade := range grades {
		sum += grade
	}
	average := float64(sum) / float64(len(grades))

	fmt.Printf("Grades: %v\n", grades)
	fmt.Printf("Average: %.2f\n", average)

	letterGrade := "F"
	switch {
	case average >= 90:
		letterGrade = "A"
	case average >= 80:
		letterGrade = "B"
	case average >= 70:
		letterGrade = "C"
	case average >= 60:
		letterGrade = "D"
	}
	fmt.Printf("Letter Grade: %s\n", letterGrade)

	// Example 2: Temperature conversion
	celsiusTemps := [7]float64{0, 10, 20, 25, 30, 35, 40}
	var fahrenheitTemps [7]float64

	for i, celsius := range celsiusTemps {
		fahrenheitTemps[i] = (celsius * 9 / 5) + 32
	}

	fmt.Println("\nTemperature Conversion:")
	for i := 0; i < len(celsiusTemps); i++ {
		fmt.Printf("%.0f°C = %.0f°F\n", celsiusTemps[i], fahrenheitTemps[i])
	}

	// Example 3: Frequency counter
	numbers := [10]int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4}
	frequency := make(map[int]int)

	for _, num := range numbers {
		frequency[num]++
	}

	fmt.Println("\nNumber Frequency:")
	for num, count := range frequency {
		fmt.Printf("%d appears %d times\n", num, count)
	}

	// Example 4: Palindrome check
	arr := [5]int{1, 2, 3, 2, 1}
	isPalindrome := true

	for i := 0; i < len(arr)/2; i++ {
		if arr[i] != arr[len(arr)-1-i] {
			isPalindrome = false
			break
		}
	}

	fmt.Printf("\nArray %v is palindrome: %v\n", arr, isPalindrome)
}

// ============================================
// 12. ARRAY LIMITATIONS
// ============================================

func ArrayLimitations() {
	fmt.Println("\n=== ARRAY LIMITATIONS ===")

	fmt.Println("Limitations of arrays in Go:")
	fmt.Println("1. Fixed size - cannot grow or shrink")
	fmt.Println("2. Size is part of type - [5]int ≠ [10]int")
	fmt.Println("3. Copied when passed to functions (expensive for large arrays)")
	fmt.Println("4. Cannot use variables for size at declaration time")

	fmt.Println("\nDemonstration:")

	// This works - compile-time constant
	const size = 5
	arr1 := [size]int{1, 2, 3, 4, 5}
	fmt.Printf("Array with const size: %v\n", arr1)

	// This doesn't work - variable size
	// n := 10
	// arr2 := [n]int{} // Compile error!

	fmt.Println("\nFor dynamic sizing, use slices instead!")
	fmt.Println("Slices are the preferred way to work with sequences in Go.")

	// Example: Converting array to slice
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[:] // Create slice from array

	fmt.Printf("\nArray: %v (type: %T)\n", arr, arr)
	fmt.Printf("Slice: %v (type: %T)\n", slice, slice)

	// Slice can be extended (array cannot)
	slice = append(slice, 6, 7, 8)
	fmt.Printf("Extended slice: %v\n", slice)
	fmt.Printf("Original array: %v (unchanged)\n", arr)
}

// ============================================
// 13. PERFORMANCE CONSIDERATIONS
// ============================================

func PerformanceConsiderations() {
	fmt.Println("\n=== PERFORMANCE CONSIDERATIONS ===")

	// Small array - OK to pass by value
	smallArr := [3]int{1, 2, 3}
	processSmallArray(smallArr)

	// Large array - better to pass by pointer
	var largeArr [10000]int
	for i := range largeArr {
		largeArr[i] = i
	}

	import "time"

	// Measure copy time
	start := time.Now()
	_ = largeArr // Copy
	copyTime := time.Since(start)

	// Measure pointer time
	start = time.Now()
	_ = &largeArr // Pointer (no copy)
	pointerTime := time.Since(start)

	fmt.Printf("Copy time: %v\n", copyTime)
	fmt.Printf("Pointer time: %v\n", pointerTime)

	fmt.Println("\nBest practices:")
	fmt.Println("1. Use arrays when size is known and fixed")
	fmt.Println("2. Use slices for dynamic collections")
	fmt.Println("3. Pass large arrays by pointer")
	fmt.Println("4. Consider memory alignment for performance")
}

import "time"

func processSmallArray(arr [3]int) {
	// Process array
	_ = arr
}

// ============================================
// 14. ARRAY TRICKS AND TIPS
// ============================================

func ArrayTricksAndTips() {
	fmt.Println("\n=== ARRAY TRICKS AND TIPS ===")

	// Tip 1: Initialize with same value
	arr1 := [5]int{10, 10, 10, 10, 10}
	fmt.Printf("Repeated values: %v\n", arr1)

	// Tip 2: Last element initialization
	arr2 := [100]int{99: 1} // All zeros except last element
	fmt.Printf("100-element array with last=1: arr2[99]=%d, arr2[0]=%d\n",
		arr2[99], arr2[0])

	// Tip 3: Swap elements
	arr3 := [3]int{1, 2, 3}
	arr3[0], arr3[2] = arr3[2], arr3[0]
	fmt.Printf("After swap: %v\n", arr3)

	// Tip 4: Fill array with sequence
	var arr4 [10]int
	for i := range arr4 {
		arr4[i] = i + 1
	}
	fmt.Printf("Sequence: %v\n", arr4)

	// Tip 5: Check if array contains value
	arr5 := [5]int{1, 2, 3, 4, 5}
	target := 3
	contains := false
	for _, v := range arr5 {
		if v == target {
			contains = true
			break
		}
	}
	fmt.Printf("Array %v contains %d: %v\n", arr5, target, contains)

	// Tip 6: Copy array
	original := [5]int{1, 2, 3, 4, 5}
	copied := original // Simple assignment copies the array
	fmt.Printf("Original: %v, Copied: %v\n", original, copied)
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║     ARRAYS IN GO - COMPLETE GUIDE        ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	ArrayBasics()
	ArrayProperties()
	AccessingAndModifying()
	IteratingArrays()
	MultiDimensionalArrays()
	ArraysAsValueTypes()
	ArrayComparison()
	ArrayOperations()
	SortingArrays()
	ArrayOfStructs()
	PracticalExamples()
	ArrayLimitations()
	PerformanceConsiderations()
	ArrayTricksAndTips()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      ALL ARRAY EXAMPLES COMPLETE!        ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	fmt.Println("\nNext: Learn about SLICES - the dynamic, flexible alternative to arrays!")
}
