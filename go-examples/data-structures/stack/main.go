// ============================================
// STACK IN GO - COMPLETE GUIDE
// ============================================
// Array-based, Linked-list-based, and Applications

package main

import (
	"fmt"
	"strings"
)

// ============================================
// 1. ARRAY-BASED STACK
// ============================================

// ArrayStack represents an array-based stack
type ArrayStack struct {
	items []int
	top   int
}

// NewArrayStack creates a new array-based stack
func NewArrayStack() *ArrayStack {
	return &ArrayStack{
		items: make([]int, 0),
		top:   -1,
	}
}

// Push adds an element to the top
func (s *ArrayStack) Push(item int) {
	s.items = append(s.items, item)
	s.top++
}

// Pop removes and returns the top element
func (s *ArrayStack) Pop() (int, bool) {
	if s.IsEmpty() {
		return 0, false
	}

	item := s.items[s.top]
	s.items = s.items[:s.top]
	s.top--
	return item, true
}

// Peek returns the top element without removing it
func (s *ArrayStack) Peek() (int, bool) {
	if s.IsEmpty() {
		return 0, false
	}
	return s.items[s.top], true
}

// IsEmpty checks if stack is empty
func (s *ArrayStack) IsEmpty() bool {
	return s.top == -1
}

// Size returns the number of elements
func (s *ArrayStack) Size() int {
	return s.top + 1
}

// Display prints the stack
func (s *ArrayStack) Display() {
	if s.IsEmpty() {
		fmt.Println("Stack is empty")
		return
	}

	fmt.Print("Top -> ")
	for i := s.top; i >= 0; i-- {
		fmt.Printf("[%d] ", s.items[i])
	}
	fmt.Println("<- Bottom")
}

// ============================================
// 2. LINKED LIST-BASED STACK
// ============================================

// StackNode represents a node in linked list stack
type StackNode struct {
	data int
	next *StackNode
}

// LinkedStack represents a linked list-based stack
type LinkedStack struct {
	top  *StackNode
	size int
}

// NewLinkedStack creates a new linked list-based stack
func NewLinkedStack() *LinkedStack {
	return &LinkedStack{top: nil, size: 0}
}

// Push adds an element to the top
func (s *LinkedStack) Push(data int) {
	newNode := &StackNode{data: data, next: s.top}
	s.top = newNode
	s.size++
}

// Pop removes and returns the top element
func (s *LinkedStack) Pop() (int, bool) {
	if s.IsEmpty() {
		return 0, false
	}

	data := s.top.data
	s.top = s.top.next
	s.size--
	return data, true
}

// Peek returns the top element
func (s *LinkedStack) Peek() (int, bool) {
	if s.IsEmpty() {
		return 0, false
	}
	return s.top.data, true
}

// IsEmpty checks if stack is empty
func (s *LinkedStack) IsEmpty() bool {
	return s.top == nil
}

// Size returns the number of elements
func (s *LinkedStack) Size() int {
	return s.size
}

// Display prints the stack
func (s *LinkedStack) Display() {
	if s.IsEmpty() {
		fmt.Println("Stack is empty")
		return
	}

	current := s.top
	fmt.Print("Top -> ")
	for current != nil {
		fmt.Printf("[%d] ", current.data)
		current = current.next
	}
	fmt.Println("<- Bottom")
}

// ============================================
// 3. GENERIC STACK (Go 1.18+)
// ============================================

// GenericStack is a type-safe generic stack
type GenericStack[T any] struct {
	items []T
}

// NewGenericStack creates a new generic stack
func NewGenericStack[T any]() *GenericStack[T] {
	return &GenericStack[T]{items: make([]T, 0)}
}

// Push adds an element
func (s *GenericStack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top element
func (s *GenericStack[T]) Pop() (T, bool) {
	if s.IsEmpty() {
		var zero T
		return zero, false
	}

	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, true
}

// Peek returns the top element
func (s *GenericStack[T]) Peek() (T, bool) {
	if s.IsEmpty() {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// IsEmpty checks if empty
func (s *GenericStack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns size
func (s *GenericStack[T]) Size() int {
	return len(s.items)
}

// ============================================
// 4. STACK APPLICATIONS
// ============================================

// BalancedParentheses checks if parentheses are balanced
func BalancedParentheses(expression string) bool {
	stack := NewGenericStack[rune]()

	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, char := range expression {
		switch char {
		case '(', '{', '[':
			stack.Push(char)
		case ')', '}', ']':
			if stack.IsEmpty() {
				return false
			}

			top, _ := stack.Pop()
			if top != pairs[char] {
				return false
			}
		}
	}

	return stack.IsEmpty()
}

// EvaluatePostfix evaluates a postfix expression
func EvaluatePostfix(expression string) int {
	stack := NewArrayStack()
	tokens := strings.Fields(expression)

	for _, token := range tokens {
		switch token {
		case "+", "-", "*", "/":
			b, _ := stack.Pop()
			a, _ := stack.Pop()

			switch token {
			case "+":
				stack.Push(a + b)
			case "-":
				stack.Push(a - b)
			case "*":
				stack.Push(a * b)
			case "/":
				stack.Push(a / b)
			}
		default:
			num := 0
			fmt.Sscanf(token, "%d", &num)
			stack.Push(num)
		}
	}

	result, _ := stack.Pop()
	return result
}

// InfixToPostfix converts infix to postfix notation
func InfixToPostfix(infix string) string {
	stack := NewGenericStack[rune]()
	var postfix strings.Builder

	precedence := map[rune]int{
		'+': 1,
		'-': 1,
		'*': 2,
		'/': 2,
		'^': 3,
	}

	for _, char := range infix {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
			postfix.WriteRune(char)

		case char == '(':
			stack.Push(char)

		case char == ')':
			for {
				top, _ := stack.Pop()
				if top == '(' {
					break
				}
				postfix.WriteRune(top)
			}

		case char == '+', char == '-', char == '*', char == '/', char == '^':
			for !stack.IsEmpty() {
				top, _ := stack.Peek()
				if top == '(' || precedence[top] < precedence[char] {
					break
				}
				top, _ = stack.Pop()
				postfix.WriteRune(top)
			}
			stack.Push(char)
		}
	}

	for !stack.IsEmpty() {
		top, _ := stack.Pop()
		postfix.WriteRune(top)
	}

	return postfix.String()
}

// ReverseString reverses a string using stack
func ReverseString(str string) string {
	stack := NewGenericStack[rune]()

	for _, char := range str {
		stack.Push(char)
	}

	var reversed strings.Builder
	for !stack.IsEmpty() {
		char, _ := stack.Pop()
		reversed.WriteRune(char)
	}

	return reversed.String()
}

// NextGreaterElement finds next greater element for each element
func NextGreaterElement(arr []int) []int {
	result := make([]int, len(arr))
	stack := NewArrayStack()

	// Initialize result with -1
	for i := range result {
		result[i] = -1
	}

	// Traverse from right to left
	for i := len(arr) - 1; i >= 0; i-- {
		// Pop elements smaller than current
		for !stack.IsEmpty() {
			top, _ := stack.Peek()
			if top <= arr[i] {
				stack.Pop()
			} else {
				break
			}
		}

		// If stack is not empty, top is the next greater
		if !stack.IsEmpty() {
			result[i], _ = stack.Peek()
		}

		stack.Push(arr[i])
	}

	return result
}

// StockSpan calculates stock span
func StockSpan(prices []int) []int {
	span := make([]int, len(prices))
	stack := NewArrayStack()

	for i := 0; i < len(prices); i++ {
		span[i] = 1

		for !stack.IsEmpty() {
			topIndex, _ := stack.Peek()
			if prices[topIndex] <= prices[i] {
				stack.Pop()
				span[i] += span[topIndex]
			} else {
				break
			}
		}

		stack.Push(i)
	}

	return span
}

// LargestRectangleHistogram finds largest rectangle in histogram
func LargestRectangleHistogram(heights []int) int {
	stack := NewArrayStack()
	maxArea := 0
	index := 0

	for index < len(heights) {
		if stack.IsEmpty() || heights[index] >= heights[stack.items[stack.top]] {
			stack.Push(index)
			index++
		} else {
			topIndex, _ := stack.Pop()
			height := heights[topIndex]

			width := index
			if !stack.IsEmpty() {
				width = index - stack.items[stack.top] - 1
			}

			area := height * width
			if area > maxArea {
				maxArea = area
			}
		}
	}

	for !stack.IsEmpty() {
		topIndex, _ := stack.Pop()
		height := heights[topIndex]

		width := index
		if !stack.IsEmpty() {
			width = index - stack.items[stack.top] - 1
		}

		area := height * width
		if area > maxArea {
			maxArea = area
		}
	}

	return maxArea
}

// ============================================
// 5. MIN STACK (Constant time get minimum)
// ============================================

// MinStack supports push, pop, top, and retrieving min in O(1)
type MinStack struct {
	stack    *ArrayStack
	minStack *ArrayStack
}

// NewMinStack creates a new min stack
func NewMinStack() *MinStack {
	return &MinStack{
		stack:    NewArrayStack(),
		minStack: NewArrayStack(),
	}
}

// Push adds element
func (s *MinStack) Push(val int) {
	s.stack.Push(val)

	if s.minStack.IsEmpty() {
		s.minStack.Push(val)
	} else {
		min, _ := s.minStack.Peek()
		if val < min {
			s.minStack.Push(val)
		} else {
			s.minStack.Push(min)
		}
	}
}

// Pop removes top element
func (s *MinStack) Pop() (int, bool) {
	if s.stack.IsEmpty() {
		return 0, false
	}

	s.minStack.Pop()
	return s.stack.Pop()
}

// Top returns top element
func (s *MinStack) Top() (int, bool) {
	return s.stack.Peek()
}

// GetMin returns minimum element
func (s *MinStack) GetMin() (int, bool) {
	return s.minStack.Peek()
}

// ============================================
// DEMONSTRATION FUNCTIONS
// ============================================

func DemonstrateArrayStack() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║          ARRAY-BASED STACK               ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	stack := NewArrayStack()

	fmt.Println("\n1. Push operations:")
	for i := 1; i <= 5; i++ {
		stack.Push(i * 10)
		fmt.Printf("Pushed %d, Size: %d\n", i*10, stack.Size())
	}

	stack.Display()

	fmt.Println("\n2. Peek operation:")
	if top, ok := stack.Peek(); ok {
		fmt.Printf("Top element: %d\n", top)
	}

	fmt.Println("\n3. Pop operations:")
	for i := 0; i < 3; i++ {
		if val, ok := stack.Pop(); ok {
			fmt.Printf("Popped: %d, Size: %d\n", val, stack.Size())
		}
	}

	stack.Display()
}

func DemonstrateLinkedStack() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      LINKED LIST-BASED STACK             ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	stack := NewLinkedStack()

	fmt.Println("\n1. Push operations:")
	for i := 1; i <= 5; i++ {
		stack.Push(i * 5)
		fmt.Printf("Pushed %d, Size: %d\n", i*5, stack.Size())
	}

	stack.Display()

	fmt.Println("\n2. Pop operations:")
	for i := 0; i < 2; i++ {
		if val, ok := stack.Pop(); ok {
			fmt.Printf("Popped: %d\n", val)
		}
	}

	stack.Display()
}

func DemonstrateGenericStack() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║          GENERIC STACK                   ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// String stack
	stringStack := NewGenericStack[string]()
	stringStack.Push("Hello")
	stringStack.Push("World")
	stringStack.Push("Go")

	fmt.Println("\nString Stack:")
	for !stringStack.IsEmpty() {
		val, _ := stringStack.Pop()
		fmt.Printf("Popped: %s\n", val)
	}

	// Float stack
	floatStack := NewGenericStack[float64]()
	floatStack.Push(3.14)
	floatStack.Push(2.71)
	floatStack.Push(1.41)

	fmt.Println("\nFloat Stack:")
	for !floatStack.IsEmpty() {
		val, _ := floatStack.Pop()
		fmt.Printf("Popped: %.2f\n", val)
	}
}

func DemonstrateStackApplications() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║        STACK APPLICATIONS                ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// Balanced parentheses
	fmt.Println("\n1. Balanced Parentheses:")
	expressions := []string{
		"((()))",
		"({[]})",
		"(()",
		"{[}]",
	}

	for _, expr := range expressions {
		balanced := BalancedParentheses(expr)
		fmt.Printf("%s -> %v\n", expr, balanced)
	}

	// Postfix evaluation
	fmt.Println("\n2. Postfix Evaluation:")
	postfix := "5 3 + 2 *"
	result := EvaluatePostfix(postfix)
	fmt.Printf("%s = %d\n", postfix, result)

	// Infix to postfix
	fmt.Println("\n3. Infix to Postfix:")
	infix := "a+b*c"
	postfixResult := InfixToPostfix(infix)
	fmt.Printf("Infix: %s\nPostfix: %s\n", infix, postfixResult)

	// Reverse string
	fmt.Println("\n4. Reverse String:")
	str := "Hello, World!"
	reversed := ReverseString(str)
	fmt.Printf("Original: %s\nReversed: %s\n", str, reversed)

	// Next greater element
	fmt.Println("\n5. Next Greater Element:")
	arr := []int{4, 5, 2, 25, 7, 8}
	nge := NextGreaterElement(arr)
	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("NGE:   %v\n", nge)

	// Stock span
	fmt.Println("\n6. Stock Span:")
	prices := []int{100, 80, 60, 70, 60, 75, 85}
	spans := StockSpan(prices)
	fmt.Printf("Prices: %v\n", prices)
	fmt.Printf("Spans:  %v\n", spans)

	// Largest rectangle
	fmt.Println("\n7. Largest Rectangle in Histogram:")
	heights := []int{2, 1, 5, 6, 2, 3}
	maxArea := LargestRectangleHistogram(heights)
	fmt.Printf("Heights: %v\n", heights)
	fmt.Printf("Largest rectangle area: %d\n", maxArea)
}

func DemonstrateMinStack() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║            MIN STACK                     ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	minStack := NewMinStack()

	operations := []int{5, 3, 7, 2, 9, 1}

	fmt.Println("\nOperations:")
	for _, val := range operations {
		minStack.Push(val)
		min, _ := minStack.GetMin()
		fmt.Printf("Push %d, Min: %d\n", val, min)
	}

	fmt.Println("\nPop operations:")
	for i := 0; i < 3; i++ {
		val, _ := minStack.Pop()
		fmt.Printf("Popped: %d", val)
		if !minStack.stack.IsEmpty() {
			min, _ := minStack.GetMin()
			fmt.Printf(", Min: %d", min)
		}
		fmt.Println()
	}
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║       STACK - COMPLETE GUIDE             ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	DemonstrateArrayStack()
	DemonstrateLinkedStack()
	DemonstrateGenericStack()
	DemonstrateStackApplications()
	DemonstrateMinStack()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║     ALL STACK EXAMPLES COMPLETE!         ║")
	fmt.Println("╚══════════════════════════════════════════╝")
}
