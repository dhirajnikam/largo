// ============================================
// GO 1.25 BASICS - Complete Guide
// ============================================
// This file covers fundamental Go concepts from scratch

package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// ============================================
// 1. VARIABLES AND TYPES
// ============================================

// Constants are declared with const
const Pi = 3.14159

// Package-level variables
var GlobalCounter int = 0

func basicTypes() {
	fmt.Println("\n=== BASIC TYPES ===")

	// Variable declarations
	var name string = "Go 1.25"
	var version float64 = 1.25
	var isLatest bool = true

	// Short declaration (type inference)
	year := 2025

	// Multiple declarations
	var (
		x int = 10
		y int = 20
	)

	fmt.Printf("Language: %s, Version: %.2f, Latest: %v, Year: %d\n",
		name, version, isLatest, year)
	fmt.Printf("Sum: %d\n", x+y)

	// Type conversions
	var i int = 42
	var f float64 = float64(i)
	var u uint = uint(f)
	fmt.Printf("Type conversions: int=%d, float64=%f, uint=%d\n", i, f, u)
}

// ============================================
// 2. FUNCTIONS AND METHODS
// ============================================

// Basic function with multiple return values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// Named return values
func calculate(x, y int) (sum, product int) {
	sum = x + y
	product = x * y
	return // naked return uses named values
}

// Variadic function (accepts variable number of arguments)
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// Higher-order function (function as parameter)
func applyOperation(a, b int, op func(int, int) int) int {
	return op(a, b)
}

func demonstrateFunctions() {
	fmt.Println("\n=== FUNCTIONS ===")

	// Basic function call
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// Named return values
	s, p := calculate(5, 3)
	fmt.Printf("5 + 3 = %d, 5 * 3 = %d\n", s, p)

	// Variadic function
	fmt.Printf("Sum of 1,2,3,4,5 = %d\n", sum(1, 2, 3, 4, 5))

	// Anonymous function (closure)
	multiply := func(a, b int) int {
		return a * b
	}
	fmt.Printf("Using higher-order function: %d\n",
		applyOperation(4, 5, multiply))
}

// ============================================
// 3. STRUCTS AND METHODS
// ============================================

// Struct definition
type Person struct {
	Name    string
	Age     int
	Email   string
	private string // lowercase = private field
}

// Constructor function (Go convention)
func NewPerson(name string, age int, email string) *Person {
	return &Person{
		Name:  name,
		Age:   age,
		Email: email,
	}
}

// Method with value receiver (works on copy)
func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s and I'm %d years old", p.Name, p.Age)
}

// Method with pointer receiver (works on original)
func (p *Person) HaveBirthday() {
	p.Age++
}

// Method that returns pointer to struct
func (p *Person) Clone() *Person {
	return &Person{
		Name:  p.Name,
		Age:   p.Age,
		Email: p.Email,
	}
}

func demonstrateStructs() {
	fmt.Println("\n=== STRUCTS AND METHODS ===")

	// Creating struct instances
	p1 := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}
	p2 := NewPerson("Bob", 25, "bob@example.com")

	fmt.Println(p1.Greet())
	fmt.Println(p2.Greet())

	// Pointer receiver modifies original
	p2.HaveBirthday()
	fmt.Printf("%s is now %d years old\n", p2.Name, p2.Age)

	// Cloning
	p3 := p2.Clone()
	p3.Name = "Bob Jr."
	fmt.Printf("Original: %s, Clone: %s\n", p2.Name, p3.Name)
}

// ============================================
// 4. INTERFACES
// ============================================

// Interface definition
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Implementing interface with Circle
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Implementing interface with Rectangle
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Function that accepts any Shape
func printShapeInfo(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

func demonstrateInterfaces() {
	fmt.Println("\n=== INTERFACES ===")

	circle := Circle{Radius: 5}
	rectangle := Rectangle{Width: 4, Height: 6}

	fmt.Print("Circle: ")
	printShapeInfo(circle)

	fmt.Print("Rectangle: ")
	printShapeInfo(rectangle)

	// Type assertion
	var shape Shape = circle
	if c, ok := shape.(Circle); ok {
		fmt.Printf("This is a circle with radius %.2f\n", c.Radius)
	}

	// Type switch
	checkType := func(i interface{}) {
		switch v := i.(type) {
		case Circle:
			fmt.Printf("Circle with radius %.2f\n", v.Radius)
		case Rectangle:
			fmt.Printf("Rectangle %.2fx%.2f\n", v.Width, v.Height)
		default:
			fmt.Printf("Unknown type: %T\n", v)
		}
	}

	checkType(circle)
	checkType(rectangle)
}

// ============================================
// 5. GENERICS (Go 1.18+)
// ============================================

// Generic function with type parameter
func Max[T int | float64 | string](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Generic type constraint
type Number interface {
	int | int64 | float64
}

// Generic function with custom constraint
func Add[T Number](a, b T) T {
	return a + b
}

// Generic data structure
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func demonstrateGenerics() {
	fmt.Println("\n=== GENERICS ===")

	// Generic functions
	fmt.Printf("Max(10, 20) = %d\n", Max(10, 20))
	fmt.Printf("Max(3.14, 2.71) = %.2f\n", Max(3.14, 2.71))
	fmt.Printf("Max(apple, banana) = %s\n", Max("apple", "banana"))

	fmt.Printf("Add(5, 10) = %d\n", Add(5, 10))
	fmt.Printf("Add(3.14, 2.86) = %.2f\n", Add(3.14, 2.86))

	// Generic data structure
	intStack := Stack[int]{}
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)

	fmt.Print("Stack contents: ")
	for {
		if val, ok := intStack.Pop(); ok {
			fmt.Printf("%d ", val)
		} else {
			break
		}
	}
	fmt.Println()
}

// ============================================
// 6. CONCURRENCY - GOROUTINES AND CHANNELS
// ============================================

// Goroutine example
func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(100 * time.Millisecond)
		results <- job * 2
	}
}

func demonstrateConcurrency() {
	fmt.Println("\n=== CONCURRENCY - GOROUTINES & CHANNELS ===")

	// Buffered channels
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	// Start 3 worker goroutines
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// Send 5 jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	for a := 1; a <= 5; a++ {
		result := <-results
		fmt.Printf("Result: %d\n", result)
	}
}

// Select statement for channel operations
func demonstrateSelect() {
	fmt.Println("\n=== SELECT STATEMENT ===")

	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		c1 <- "message from c1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		c2 <- "message from c2"
	}()

	// Select waits on multiple channel operations
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("Received:", msg1)
		case msg2 := <-c2:
			fmt.Println("Received:", msg2)
		case <-time.After(300 * time.Millisecond):
			fmt.Println("Timeout")
		}
	}
}

// ============================================
// 7. ERROR HANDLING
// ============================================

// Custom error type
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// Function that returns custom error
func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{
			Field:   "age",
			Message: "age cannot be negative",
		}
	}
	if age > 150 {
		return &ValidationError{
			Field:   "age",
			Message: "age seems unrealistic",
		}
	}
	return nil
}

// Error wrapping (Go 1.13+)
func processUser(name string, age int) error {
	if err := validateAge(age); err != nil {
		return fmt.Errorf("failed to process user %s: %w", name, err)
	}
	return nil
}

func demonstrateErrors() {
	fmt.Println("\n=== ERROR HANDLING ===")

	// Basic error handling
	if err := validateAge(-5); err != nil {
		fmt.Printf("Error: %v\n", err)

		// Type assertion for custom errors
		if ve, ok := err.(*ValidationError); ok {
			fmt.Printf("Field: %s, Message: %s\n", ve.Field, ve.Message)
		}
	}

	// Error wrapping
	if err := processUser("John", 200); err != nil {
		fmt.Printf("Wrapped error: %v\n", err)
	}
}

// ============================================
// 8. DEFER, PANIC, AND RECOVER
// ============================================

func demonstrateDefer() {
	fmt.Println("\n=== DEFER, PANIC, RECOVER ===")

	// Defer executes at function end (LIFO order)
	defer fmt.Println("This prints last")
	defer fmt.Println("This prints second")
	fmt.Println("This prints first")

	// Practical defer usage
	fmt.Println("\nPractical defer example:")
	processFile()
}

func processFile() {
	fmt.Println("Opening file...")
	defer fmt.Println("Closing file...") // Will execute even if panic occurs

	fmt.Println("Processing file...")
}

// Panic and recover
func riskyOperation() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic: %v\n", r)
		}
	}()

	fmt.Println("About to panic...")
	panic("something went wrong!")
	fmt.Println("This won't print")
}

// ============================================
// 9. SLICES AND MAPS
// ============================================

func demonstrateSlices() {
	fmt.Println("\n=== SLICES ===")

	// Creating slices
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Printf("Original slice: %v\n", numbers)

	// Slicing
	fmt.Printf("numbers[1:3]: %v\n", numbers[1:3])
	fmt.Printf("numbers[:3]: %v\n", numbers[:3])
	fmt.Printf("numbers[2:]: %v\n", numbers[2:])

	// Append
	numbers = append(numbers, 6, 7, 8)
	fmt.Printf("After append: %v\n", numbers)

	// Make with capacity
	scores := make([]int, 0, 10) // length 0, capacity 10
	scores = append(scores, 95, 87, 92)
	fmt.Printf("Scores: %v, len=%d, cap=%d\n", scores, len(scores), cap(scores))

	// Copy
	backup := make([]int, len(numbers))
	copy(backup, numbers)
	fmt.Printf("Copied slice: %v\n", backup)
}

func demonstrateMaps() {
	fmt.Println("\n=== MAPS (Swiss Tables in Go 1.24+) ===")

	// Creating maps
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
	}

	// Adding elements
	ages["Charlie"] = 35

	// Accessing elements
	fmt.Printf("Alice's age: %d\n", ages["Alice"])

	// Check if key exists
	if age, ok := ages["David"]; ok {
		fmt.Printf("David's age: %d\n", age)
	} else {
		fmt.Println("David not found in map")
	}

	// Iterating over maps
	fmt.Println("All ages:")
	for name, age := range ages {
		fmt.Printf("  %s: %d\n", name, age)
	}

	// Deleting elements
	delete(ages, "Bob")
	fmt.Printf("After deletion: %v\n", ages)
}

// ============================================
// 10. STRINGS AND STRING MANIPULATION
// ============================================

func demonstrateStrings() {
	fmt.Println("\n=== STRINGS ===")

	text := "Go 1.25 is awesome!"

	// String operations
	fmt.Printf("Length: %d\n", len(text))
	fmt.Printf("Uppercase: %s\n", strings.ToUpper(text))
	fmt.Printf("Contains 'awesome': %v\n", strings.Contains(text, "awesome"))
	fmt.Printf("Index of '1.25': %d\n", strings.Index(text, "1.25"))

	// Splitting and joining
	words := strings.Split(text, " ")
	fmt.Printf("Words: %v\n", words)
	fmt.Printf("Joined: %s\n", strings.Join(words, "-"))

	// Replacing
	replaced := strings.Replace(text, "awesome", "fantastic", 1)
	fmt.Printf("Replaced: %s\n", replaced)

	// String building (efficient for concatenation)
	var builder strings.Builder
	builder.WriteString("Hello, ")
	builder.WriteString("World! ")
	builder.WriteString("Go 1.25!")
	fmt.Printf("Built string: %s\n", builder.String())
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║   GO 1.25 - COMPLETE BASICS GUIDE     ║")
	fmt.Println("╚════════════════════════════════════════╝")

	basicTypes()
	demonstrateFunctions()
	demonstrateStructs()
	demonstrateInterfaces()
	demonstrateGenerics()
	demonstrateConcurrency()
	demonstrateSelect()
	demonstrateErrors()
	demonstrateDefer()
	riskyOperation()
	demonstrateSlices()
	demonstrateMaps()
	demonstrateStrings()

	fmt.Println("\n✓ All basics demonstrated successfully!")
}
