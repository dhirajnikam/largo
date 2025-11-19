// ============================================
// QUEUE IN GO - COMPLETE GUIDE
// ============================================
// Simple, Circular, Priority, and Double-Ended Queues

package main

import (
	"container/heap"
	"fmt"
)

// ============================================
// 1. SIMPLE QUEUE (Array-based)
// ============================================

// SimpleQueue represents a simple queue
type SimpleQueue struct {
	items []int
}

// NewSimpleQueue creates a new simple queue
func NewSimpleQueue() *SimpleQueue {
	return &SimpleQueue{items: make([]int, 0)}
}

// Enqueue adds an element to the rear
func (q *SimpleQueue) Enqueue(item int) {
	q.items = append(q.items, item)
}

// Dequeue removes and returns the front element
func (q *SimpleQueue) Dequeue() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}

	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

// Front returns the front element without removing
func (q *SimpleQueue) Front() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}
	return q.items[0], true
}

// IsEmpty checks if queue is empty
func (q *SimpleQueue) IsEmpty() bool {
	return len(q.items) == 0
}

// Size returns the number of elements
func (q *SimpleQueue) Size() int {
	return len(q.items)
}

// Display prints the queue
func (q *SimpleQueue) Display() {
	if q.IsEmpty() {
		fmt.Println("Queue is empty")
		return
	}

	fmt.Print("Front -> ")
	for _, item := range q.items {
		fmt.Printf("[%d] ", item)
	}
	fmt.Println("<- Rear")
}

// ============================================
// 2. CIRCULAR QUEUE
// ============================================

// CircularQueue represents a circular queue with fixed capacity
type CircularQueue struct {
	items    []int
	front    int
	rear     int
	size     int
	capacity int
}

// NewCircularQueue creates a new circular queue
func NewCircularQueue(capacity int) *CircularQueue {
	return &CircularQueue{
		items:    make([]int, capacity),
		front:    0,
		rear:     -1,
		size:     0,
		capacity: capacity,
	}
}

// Enqueue adds an element
func (q *CircularQueue) Enqueue(item int) bool {
	if q.IsFull() {
		return false
	}

	q.rear = (q.rear + 1) % q.capacity
	q.items[q.rear] = item
	q.size++
	return true
}

// Dequeue removes and returns the front element
func (q *CircularQueue) Dequeue() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}

	item := q.items[q.front]
	q.front = (q.front + 1) % q.capacity
	q.size--

	return item, true
}

// Front returns the front element
func (q *CircularQueue) Front() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}
	return q.items[q.front], true
}

// Rear returns the rear element
func (q *CircularQueue) Rear() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}
	return q.items[q.rear], true
}

// IsEmpty checks if empty
func (q *CircularQueue) IsEmpty() bool {
	return q.size == 0
}

// IsFull checks if full
func (q *CircularQueue) IsFull() bool {
	return q.size == q.capacity
}

// Size returns current size
func (q *CircularQueue) Size() int {
	return q.size
}

// Display prints the queue
func (q *CircularQueue) Display() {
	if q.IsEmpty() {
		fmt.Println("Queue is empty")
		return
	}

	fmt.Print("Front -> ")
	for i := 0; i < q.size; i++ {
		index := (q.front + i) % q.capacity
		fmt.Printf("[%d] ", q.items[index])
	}
	fmt.Println("<- Rear")
}

// ============================================
// 3. PRIORITY QUEUE (Min Heap)
// ============================================

// PriorityQueueItem represents an item with priority
type PriorityQueueItem struct {
	value    interface{}
	priority int
}

// PriorityQueue implements heap.Interface
type PriorityQueue []PriorityQueueItem

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(PriorityQueueItem))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// NewPriorityQueue creates a new priority queue
func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{}
	heap.Init(pq)
	return pq
}

// Enqueue adds an item with priority
func (pq *PriorityQueue) Enqueue(value interface{}, priority int) {
	heap.Push(pq, PriorityQueueItem{value: value, priority: priority})
}

// Dequeue removes and returns the highest priority item
func (pq *PriorityQueue) Dequeue() (interface{}, int, bool) {
	if pq.Len() == 0 {
		return nil, 0, false
	}

	item := heap.Pop(pq).(PriorityQueueItem)
	return item.value, item.priority, true
}

// Peek returns the highest priority item without removing
func (pq *PriorityQueue) Peek() (interface{}, int, bool) {
	if pq.Len() == 0 {
		return nil, 0, false
	}

	item := (*pq)[0]
	return item.value, item.priority, true
}

// IsEmpty checks if empty
func (pq *PriorityQueue) IsEmpty() bool {
	return pq.Len() == 0
}

// ============================================
// 4. DEQUE (Double-Ended Queue)
// ============================================

// Deque represents a double-ended queue
type Deque struct {
	items []int
}

// NewDeque creates a new deque
func NewDeque() *Deque {
	return &Deque{items: make([]int, 0)}
}

// AddFront adds element to front
func (d *Deque) AddFront(item int) {
	d.items = append([]int{item}, d.items...)
}

// AddRear adds element to rear
func (d *Deque) AddRear(item int) {
	d.items = append(d.items, item)
}

// RemoveFront removes and returns front element
func (d *Deque) RemoveFront() (int, bool) {
	if d.IsEmpty() {
		return 0, false
	}

	item := d.items[0]
	d.items = d.items[1:]
	return item, true
}

// RemoveRear removes and returns rear element
func (d *Deque) RemoveRear() (int, bool) {
	if d.IsEmpty() {
		return 0, false
	}

	index := len(d.items) - 1
	item := d.items[index]
	d.items = d.items[:index]
	return item, true
}

// GetFront returns front element
func (d *Deque) GetFront() (int, bool) {
	if d.IsEmpty() {
		return 0, false
	}
	return d.items[0], true
}

// GetRear returns rear element
func (d *Deque) GetRear() (int, bool) {
	if d.IsEmpty() {
		return 0, false
	}
	return d.items[len(d.items)-1], true
}

// IsEmpty checks if empty
func (d *Deque) IsEmpty() bool {
	return len(d.items) == 0
}

// Size returns size
func (d *Deque) Size() int {
	return len(d.items)
}

// Display prints the deque
func (d *Deque) Display() {
	if d.IsEmpty() {
		fmt.Println("Deque is empty")
		return
	}

	fmt.Print("Front -> ")
	for _, item := range d.items {
		fmt.Printf("[%d] ", item)
	}
	fmt.Println("<- Rear")
}

// ============================================
// 5. LINKED LIST-BASED QUEUE
// ============================================

// QueueNode represents a node in linked queue
type QueueNode struct {
	data int
	next *QueueNode
}

// LinkedQueue represents a linked list-based queue
type LinkedQueue struct {
	front *QueueNode
	rear  *QueueNode
	size  int
}

// NewLinkedQueue creates a new linked queue
func NewLinkedQueue() *LinkedQueue {
	return &LinkedQueue{front: nil, rear: nil, size: 0}
}

// Enqueue adds an element
func (q *LinkedQueue) Enqueue(data int) {
	newNode := &QueueNode{data: data, next: nil}

	if q.rear == nil {
		q.front = newNode
		q.rear = newNode
	} else {
		q.rear.next = newNode
		q.rear = newNode
	}

	q.size++
}

// Dequeue removes and returns front element
func (q *LinkedQueue) Dequeue() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}

	data := q.front.data
	q.front = q.front.next

	if q.front == nil {
		q.rear = nil
	}

	q.size--
	return data, true
}

// Front returns front element
func (q *LinkedQueue) Front() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}
	return q.front.data, true
}

// IsEmpty checks if empty
func (q *LinkedQueue) IsEmpty() bool {
	return q.front == nil
}

// Size returns size
func (q *LinkedQueue) Size() int {
	return q.size
}

// Display prints the queue
func (q *LinkedQueue) Display() {
	if q.IsEmpty() {
		fmt.Println("Queue is empty")
		return
	}

	current := q.front
	fmt.Print("Front -> ")
	for current != nil {
		fmt.Printf("[%d] ", current.data)
		current = current.next
	}
	fmt.Println("<- Rear")
}

// ============================================
// 6. QUEUE APPLICATIONS
// ============================================

// BFS performs breadth-first search on a graph
func BFS(graph map[int][]int, start int) []int {
	visited := make(map[int]bool)
	result := []int{}
	queue := NewSimpleQueue()

	queue.Enqueue(start)
	visited[start] = true

	for !queue.IsEmpty() {
		node, _ := queue.Dequeue()
		result = append(result, node)

		for _, neighbor := range graph[node] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue.Enqueue(neighbor)
			}
		}
	}

	return result
}

// LevelOrderTraversal performs level-order traversal of binary tree
type TreeNode struct {
	value int
	left  *TreeNode
	right *TreeNode
}

func LevelOrderTraversal(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	result := [][]int{}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		levelSize := len(queue)
		currentLevel := []int{}

		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]

			currentLevel = append(currentLevel, node.value)

			if node.left != nil {
				queue = append(queue, node.left)
			}
			if node.right != nil {
				queue = append(queue, node.right)
			}
		}

		result = append(result, currentLevel)
	}

	return result
}

// SlidingWindowMaximum finds maximum in each sliding window
func SlidingWindowMaximum(nums []int, k int) []int {
	if len(nums) == 0 || k == 0 {
		return []int{}
	}

	result := []int{}
	deque := NewDeque()

	for i := 0; i < len(nums); i++ {
		// Remove elements outside window
		for !deque.IsEmpty() {
			front, _ := deque.GetFront()
			if front < i-k+1 {
				deque.RemoveFront()
			} else {
				break
			}
		}

		// Remove smaller elements from rear
		for !deque.IsEmpty() {
			rear, _ := deque.GetRear()
			if nums[rear] < nums[i] {
				deque.RemoveRear()
			} else {
				break
			}
		}

		deque.AddRear(i)

		// Add maximum to result
		if i >= k-1 {
			front, _ := deque.GetFront()
			result = append(result, nums[front])
		}
	}

	return result
}

// FirstNonRepeatingCharacter finds first non-repeating character in stream
func FirstNonRepeatingCharacter(stream string) []rune {
	queue := []rune{}
	frequency := make(map[rune]int)
	result := []rune{}

	for _, char := range stream {
		frequency[char]++
		queue = append(queue, char)

		// Remove repeating characters from front
		for len(queue) > 0 && frequency[queue[0]] > 1 {
			queue = queue[1:]
		}

		if len(queue) > 0 {
			result = append(result, queue[0])
		} else {
			result = append(result, '#')
		}
	}

	return result
}

// ============================================
// DEMONSTRATION FUNCTIONS
// ============================================

func DemonstrateSimpleQueue() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║          SIMPLE QUEUE                    ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	queue := NewSimpleQueue()

	fmt.Println("\n1. Enqueue operations:")
	for i := 1; i <= 5; i++ {
		queue.Enqueue(i * 10)
		fmt.Printf("Enqueued %d, Size: %d\n", i*10, queue.Size())
	}

	queue.Display()

	fmt.Println("\n2. Front element:")
	if front, ok := queue.Front(); ok {
		fmt.Printf("Front: %d\n", front)
	}

	fmt.Println("\n3. Dequeue operations:")
	for i := 0; i < 3; i++ {
		if val, ok := queue.Dequeue(); ok {
			fmt.Printf("Dequeued: %d, Size: %d\n", val, queue.Size())
		}
	}

	queue.Display()
}

func DemonstrateCircularQueue() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║        CIRCULAR QUEUE                    ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	queue := NewCircularQueue(5)

	fmt.Println("\n1. Enqueue operations:")
	for i := 1; i <= 5; i++ {
		if queue.Enqueue(i * 10) {
			fmt.Printf("Enqueued %d, Size: %d/%d\n", i*10, queue.Size(), queue.capacity)
		}
	}

	queue.Display()

	fmt.Println("\n2. Attempt to enqueue when full:")
	if !queue.Enqueue(60) {
		fmt.Println("Failed to enqueue 60 - Queue is full")
	}

	fmt.Println("\n3. Dequeue and enqueue (circular behavior):")
	queue.Dequeue()
	queue.Dequeue()
	queue.Enqueue(60)
	queue.Enqueue(70)

	queue.Display()
}

func DemonstratePriorityQueue() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║        PRIORITY QUEUE                    ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	pq := NewPriorityQueue()

	fmt.Println("\n1. Enqueue with priorities:")
	tasks := []struct {
		name     string
		priority int
	}{
		{"Task A", 3},
		{"Task B", 1},
		{"Task C", 4},
		{"Task D", 2},
	}

	for _, task := range tasks {
		pq.Enqueue(task.name, task.priority)
		fmt.Printf("Enqueued: %s (Priority: %d)\n", task.name, task.priority)
	}

	fmt.Println("\n2. Dequeue by priority:")
	for !pq.IsEmpty() {
		value, priority, _ := pq.Dequeue()
		fmt.Printf("Dequeued: %s (Priority: %d)\n", value, priority)
	}
}

func DemonstrateDeque() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      DEQUE (Double-Ended Queue)          ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	deque := NewDeque()

	fmt.Println("\n1. Add operations:")
	deque.AddRear(10)
	deque.AddRear(20)
	deque.AddFront(5)
	deque.AddFront(2)

	fmt.Print("After adds: ")
	deque.Display()

	fmt.Println("\n2. Remove operations:")
	front, _ := deque.RemoveFront()
	fmt.Printf("Removed from front: %d\n", front)

	rear, _ := deque.RemoveRear()
	fmt.Printf("Removed from rear: %d\n", rear)

	deque.Display()
}

func DemonstrateQueueApplications() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║        QUEUE APPLICATIONS                ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// BFS
	fmt.Println("\n1. Breadth-First Search:")
	graph := map[int][]int{
		0: {1, 2},
		1: {3, 4},
		2: {5},
		3: {},
		4: {6},
		5: {},
		6: {},
	}

	bfsResult := BFS(graph, 0)
	fmt.Printf("BFS traversal from 0: %v\n", bfsResult)

	// Level order traversal
	fmt.Println("\n2. Level Order Traversal:")
	root := &TreeNode{
		value: 1,
		left:  &TreeNode{value: 2, left: &TreeNode{value: 4}, right: &TreeNode{value: 5}},
		right: &TreeNode{value: 3, right: &TreeNode{value: 6}},
	}

	levels := LevelOrderTraversal(root)
	fmt.Printf("Level order: %v\n", levels)

	// Sliding window maximum
	fmt.Println("\n3. Sliding Window Maximum:")
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	maxValues := SlidingWindowMaximum(nums, k)
	fmt.Printf("Array: %v, k=%d\n", nums, k)
	fmt.Printf("Maximums: %v\n", maxValues)

	// First non-repeating character
	fmt.Println("\n4. First Non-Repeating Character:")
	stream := "aabcbc"
	result := FirstNonRepeatingCharacter(stream)
	fmt.Printf("Stream: %s\n", stream)
	fmt.Print("First non-repeating: ")
	for _, char := range result {
		fmt.Printf("%c ", char)
	}
	fmt.Println()
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║       QUEUE - COMPLETE GUIDE             ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	DemonstrateSimpleQueue()
	DemonstrateCircularQueue()
	DemonstratePriorityQueue()
	DemonstrateDeque()
	DemonstrateQueueApplications()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║     ALL QUEUE EXAMPLES COMPLETE!         ║")
	fmt.Println("╚══════════════════════════════════════════╝")
}
