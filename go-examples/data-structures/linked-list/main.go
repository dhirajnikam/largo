// ============================================
// LINKED LISTS IN GO - COMPLETE GUIDE
// ============================================
// Singly, Doubly, and Circular Linked Lists with all operations

package main

import (
	"fmt"
)

// ============================================
// 1. SINGLY LINKED LIST
// ============================================

// Node represents a node in a singly linked list
type Node struct {
	data int
	next *Node
}

// SinglyLinkedList represents a singly linked list
type SinglyLinkedList struct {
	head *Node
	size int
}

// NewSinglyLinkedList creates a new singly linked list
func NewSinglyLinkedList() *SinglyLinkedList {
	return &SinglyLinkedList{head: nil, size: 0}
}

// InsertAtBeginning adds a node at the beginning
func (list *SinglyLinkedList) InsertAtBeginning(data int) {
	newNode := &Node{data: data, next: list.head}
	list.head = newNode
	list.size++
}

// InsertAtEnd adds a node at the end
func (list *SinglyLinkedList) InsertAtEnd(data int) {
	newNode := &Node{data: data, next: nil}

	if list.head == nil {
		list.head = newNode
		list.size++
		return
	}

	current := list.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
	list.size++
}

// InsertAtPosition inserts a node at a specific position
func (list *SinglyLinkedList) InsertAtPosition(data, position int) bool {
	if position < 0 || position > list.size {
		return false
	}

	if position == 0 {
		list.InsertAtBeginning(data)
		return true
	}

	newNode := &Node{data: data}
	current := list.head

	for i := 0; i < position-1; i++ {
		current = current.next
	}

	newNode.next = current.next
	current.next = newNode
	list.size++
	return true
}

// DeleteAtBeginning removes the first node
func (list *SinglyLinkedList) DeleteAtBeginning() (int, bool) {
	if list.head == nil {
		return 0, false
	}

	data := list.head.data
	list.head = list.head.next
	list.size--
	return data, true
}

// DeleteAtEnd removes the last node
func (list *SinglyLinkedList) DeleteAtEnd() (int, bool) {
	if list.head == nil {
		return 0, false
	}

	if list.head.next == nil {
		data := list.head.data
		list.head = nil
		list.size--
		return data, true
	}

	current := list.head
	for current.next.next != nil {
		current = current.next
	}

	data := current.next.data
	current.next = nil
	list.size--
	return data, true
}

// DeleteAtPosition removes node at specific position
func (list *SinglyLinkedList) DeleteAtPosition(position int) (int, bool) {
	if position < 0 || position >= list.size || list.head == nil {
		return 0, false
	}

	if position == 0 {
		return list.DeleteAtBeginning()
	}

	current := list.head
	for i := 0; i < position-1; i++ {
		current = current.next
	}

	data := current.next.data
	current.next = current.next.next
	list.size--
	return data, true
}

// Search finds the first occurrence of data
func (list *SinglyLinkedList) Search(data int) (int, bool) {
	current := list.head
	position := 0

	for current != nil {
		if current.data == data {
			return position, true
		}
		current = current.next
		position++
	}

	return -1, false
}

// Reverse reverses the linked list
func (list *SinglyLinkedList) Reverse() {
	var prev *Node
	current := list.head

	for current != nil {
		next := current.next
		current.next = prev
		prev = current
		current = next
	}

	list.head = prev
}

// GetMiddle returns the middle element
func (list *SinglyLinkedList) GetMiddle() (int, bool) {
	if list.head == nil {
		return 0, false
	}

	slow := list.head
	fast := list.head

	for fast != nil && fast.next != nil {
		slow = slow.next
		fast = fast.next.next
	}

	return slow.data, true
}

// DetectCycle detects if there's a cycle in the list
func (list *SinglyLinkedList) DetectCycle() bool {
	if list.head == nil {
		return false
	}

	slow := list.head
	fast := list.head

	for fast != nil && fast.next != nil {
		slow = slow.next
		fast = fast.next.next

		if slow == fast {
			return true
		}
	}

	return false
}

// Display prints the linked list
func (list *SinglyLinkedList) Display() {
	if list.head == nil {
		fmt.Println("List is empty")
		return
	}

	current := list.head
	for current != nil {
		fmt.Printf("%d -> ", current.data)
		current = current.next
	}
	fmt.Println("nil")
}

// Size returns the size of the list
func (list *SinglyLinkedList) Size() int {
	return list.size
}

// ============================================
// 2. DOUBLY LINKED LIST
// ============================================

// DoublyNode represents a node in a doubly linked list
type DoublyNode struct {
	data int
	prev *DoublyNode
	next *DoublyNode
}

// DoublyLinkedList represents a doubly linked list
type DoublyLinkedList struct {
	head *DoublyNode
	tail *DoublyNode
	size int
}

// NewDoublyLinkedList creates a new doubly linked list
func NewDoublyLinkedList() *DoublyLinkedList {
	return &DoublyLinkedList{head: nil, tail: nil, size: 0}
}

// InsertAtBeginning adds a node at the beginning
func (list *DoublyLinkedList) InsertAtBeginning(data int) {
	newNode := &DoublyNode{data: data, prev: nil, next: list.head}

	if list.head != nil {
		list.head.prev = newNode
	}

	list.head = newNode

	if list.tail == nil {
		list.tail = newNode
	}

	list.size++
}

// InsertAtEnd adds a node at the end
func (list *DoublyLinkedList) InsertAtEnd(data int) {
	newNode := &DoublyNode{data: data, prev: list.tail, next: nil}

	if list.tail != nil {
		list.tail.next = newNode
	}

	list.tail = newNode

	if list.head == nil {
		list.head = newNode
	}

	list.size++
}

// InsertAtPosition inserts at a specific position
func (list *DoublyLinkedList) InsertAtPosition(data, position int) bool {
	if position < 0 || position > list.size {
		return false
	}

	if position == 0 {
		list.InsertAtBeginning(data)
		return true
	}

	if position == list.size {
		list.InsertAtEnd(data)
		return true
	}

	newNode := &DoublyNode{data: data}
	current := list.head

	for i := 0; i < position-1; i++ {
		current = current.next
	}

	newNode.next = current.next
	newNode.prev = current
	current.next.prev = newNode
	current.next = newNode
	list.size++
	return true
}

// DeleteAtBeginning removes the first node
func (list *DoublyLinkedList) DeleteAtBeginning() (int, bool) {
	if list.head == nil {
		return 0, false
	}

	data := list.head.data
	list.head = list.head.next

	if list.head != nil {
		list.head.prev = nil
	} else {
		list.tail = nil
	}

	list.size--
	return data, true
}

// DeleteAtEnd removes the last node
func (list *DoublyLinkedList) DeleteAtEnd() (int, bool) {
	if list.tail == nil {
		return 0, false
	}

	data := list.tail.data
	list.tail = list.tail.prev

	if list.tail != nil {
		list.tail.next = nil
	} else {
		list.head = nil
	}

	list.size--
	return data, true
}

// DisplayForward displays the list from head to tail
func (list *DoublyLinkedList) DisplayForward() {
	if list.head == nil {
		fmt.Println("List is empty")
		return
	}

	current := list.head
	fmt.Print("nil <-> ")
	for current != nil {
		fmt.Printf("%d <-> ", current.data)
		current = current.next
	}
	fmt.Println("nil")
}

// DisplayBackward displays the list from tail to head
func (list *DoublyLinkedList) DisplayBackward() {
	if list.tail == nil {
		fmt.Println("List is empty")
		return
	}

	current := list.tail
	fmt.Print("nil <-> ")
	for current != nil {
		fmt.Printf("%d <-> ", current.data)
		current = current.prev
	}
	fmt.Println("nil")
}

// Size returns the size
func (list *DoublyLinkedList) Size() int {
	return list.size
}

// ============================================
// 3. CIRCULAR LINKED LIST
// ============================================

// CircularLinkedList represents a circular linked list
type CircularLinkedList struct {
	head *Node
	size int
}

// NewCircularLinkedList creates a new circular linked list
func NewCircularLinkedList() *CircularLinkedList {
	return &CircularLinkedList{head: nil, size: 0}
}

// InsertAtBeginning adds a node at the beginning
func (list *CircularLinkedList) InsertAtBeginning(data int) {
	newNode := &Node{data: data}

	if list.head == nil {
		newNode.next = newNode
		list.head = newNode
	} else {
		current := list.head
		for current.next != list.head {
			current = current.next
		}
		newNode.next = list.head
		current.next = newNode
		list.head = newNode
	}

	list.size++
}

// InsertAtEnd adds a node at the end
func (list *CircularLinkedList) InsertAtEnd(data int) {
	newNode := &Node{data: data}

	if list.head == nil {
		newNode.next = newNode
		list.head = newNode
	} else {
		current := list.head
		for current.next != list.head {
			current = current.next
		}
		current.next = newNode
		newNode.next = list.head
	}

	list.size++
}

// DeleteAtBeginning removes the first node
func (list *CircularLinkedList) DeleteAtBeginning() (int, bool) {
	if list.head == nil {
		return 0, false
	}

	data := list.head.data

	if list.head.next == list.head {
		list.head = nil
	} else {
		current := list.head
		for current.next != list.head {
			current = current.next
		}
		current.next = list.head.next
		list.head = list.head.next
	}

	list.size--
	return data, true
}

// Display prints the circular linked list
func (list *CircularLinkedList) Display() {
	if list.head == nil {
		fmt.Println("List is empty")
		return
	}

	current := list.head
	for {
		fmt.Printf("%d -> ", current.data)
		current = current.next
		if current == list.head {
			break
		}
	}
	fmt.Println("(back to head)")
}

// Size returns the size
func (list *CircularLinkedList) Size() int {
	return list.size
}

// ============================================
// 4. ADVANCED OPERATIONS
// ============================================

// MergeSortedLists merges two sorted singly linked lists
func MergeSortedLists(l1, l2 *SinglyLinkedList) *SinglyLinkedList {
	result := NewSinglyLinkedList()
	p1 := l1.head
	p2 := l2.head

	for p1 != nil && p2 != nil {
		if p1.data <= p2.data {
			result.InsertAtEnd(p1.data)
			p1 = p1.next
		} else {
			result.InsertAtEnd(p2.data)
			p2 = p2.next
		}
	}

	for p1 != nil {
		result.InsertAtEnd(p1.data)
		p1 = p1.next
	}

	for p2 != nil {
		result.InsertAtEnd(p2.data)
		p2 = p2.next
	}

	return result
}

// RemoveDuplicates removes duplicate values from sorted list
func (list *SinglyLinkedList) RemoveDuplicates() {
	if list.head == nil {
		return
	}

	current := list.head

	for current != nil && current.next != nil {
		if current.data == current.next.data {
			current.next = current.next.next
			list.size--
		} else {
			current = current.next
		}
	}
}

// IsPalindrome checks if the list is a palindrome
func (list *SinglyLinkedList) IsPalindrome() bool {
	if list.head == nil {
		return true
	}

	// Find middle
	slow := list.head
	fast := list.head
	var prev *Node

	for fast != nil && fast.next != nil {
		fast = fast.next.next
		temp := slow
		slow = slow.next
		temp.next = prev
		prev = temp
	}

	// If odd length, skip middle
	if fast != nil {
		slow = slow.next
	}

	// Compare first and second half
	for slow != nil {
		if prev.data != slow.data {
			return false
		}
		prev = prev.next
		slow = slow.next
	}

	return true
}

// RotateRight rotates the list to the right by k positions
func (list *SinglyLinkedList) RotateRight(k int) {
	if list.head == nil || k == 0 {
		return
	}

	// Get length
	length := list.size
	k = k % length

	if k == 0 {
		return
	}

	// Find the break point
	current := list.head
	for i := 0; i < length-k-1; i++ {
		current = current.next
	}

	// Find new tail
	newHead := current.next
	current.next = nil

	// Find old tail
	tail := newHead
	for tail.next != nil {
		tail = tail.next
	}

	// Connect old tail to old head
	tail.next = list.head
	list.head = newHead
}

// ============================================
// DEMONSTRATION FUNCTIONS
// ============================================

func DemonstrateSinglyLinkedList() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      SINGLY LINKED LIST                  ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	list := NewSinglyLinkedList()

	fmt.Println("\n1. Insert operations:")
	list.InsertAtEnd(10)
	list.InsertAtEnd(20)
	list.InsertAtEnd(30)
	fmt.Print("After inserting 10, 20, 30 at end: ")
	list.Display()

	list.InsertAtBeginning(5)
	fmt.Print("After inserting 5 at beginning: ")
	list.Display()

	list.InsertAtPosition(15, 2)
	fmt.Print("After inserting 15 at position 2: ")
	list.Display()

	fmt.Println("\n2. Delete operations:")
	data, _ := list.DeleteAtBeginning()
	fmt.Printf("Deleted from beginning: %d\n", data)
	list.Display()

	data, _ = list.DeleteAtEnd()
	fmt.Printf("Deleted from end: %d\n", data)
	list.Display()

	data, _ = list.DeleteAtPosition(1)
	fmt.Printf("Deleted from position 1: %d\n", data)
	list.Display()

	fmt.Println("\n3. Search operation:")
	pos, found := list.Search(20)
	if found {
		fmt.Printf("Found 20 at position %d\n", pos)
	}

	fmt.Println("\n4. Reverse operation:")
	fmt.Print("Before reverse: ")
	list.Display()
	list.Reverse()
	fmt.Print("After reverse: ")
	list.Display()

	fmt.Println("\n5. Get middle element:")
	middle, _ := list.GetMiddle()
	fmt.Printf("Middle element: %d\n", middle)

	fmt.Printf("\nSize: %d\n", list.Size())
}

func DemonstrateDoublyLinkedList() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      DOUBLY LINKED LIST                  ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	list := NewDoublyLinkedList()

	fmt.Println("\n1. Insert operations:")
	list.InsertAtEnd(10)
	list.InsertAtEnd(20)
	list.InsertAtEnd(30)
	fmt.Print("After inserting 10, 20, 30: ")
	list.DisplayForward()

	list.InsertAtBeginning(5)
	fmt.Print("After inserting 5 at beginning: ")
	list.DisplayForward()

	list.InsertAtPosition(15, 2)
	fmt.Print("After inserting 15 at position 2: ")
	list.DisplayForward()

	fmt.Println("\n2. Display forward and backward:")
	fmt.Print("Forward: ")
	list.DisplayForward()
	fmt.Print("Backward: ")
	list.DisplayBackward()

	fmt.Println("\n3. Delete operations:")
	data, _ := list.DeleteAtBeginning()
	fmt.Printf("Deleted from beginning: %d\n", data)
	list.DisplayForward()

	data, _ = list.DeleteAtEnd()
	fmt.Printf("Deleted from end: %d\n", data)
	list.DisplayForward()

	fmt.Printf("\nSize: %d\n", list.Size())
}

func DemonstrateCircularLinkedList() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      CIRCULAR LINKED LIST                ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	list := NewCircularLinkedList()

	fmt.Println("\n1. Insert operations:")
	list.InsertAtEnd(10)
	list.InsertAtEnd(20)
	list.InsertAtEnd(30)
	fmt.Print("After inserting 10, 20, 30: ")
	list.Display()

	list.InsertAtBeginning(5)
	fmt.Print("After inserting 5 at beginning: ")
	list.Display()

	fmt.Println("\n2. Delete operation:")
	data, _ := list.DeleteAtBeginning()
	fmt.Printf("Deleted from beginning: %d\n", data)
	list.Display()

	fmt.Printf("\nSize: %d\n", list.Size())
}

func DemonstrateAdvancedOperations() {
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║      ADVANCED OPERATIONS                 ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// Merge sorted lists
	fmt.Println("\n1. Merge two sorted lists:")
	list1 := NewSinglyLinkedList()
	list1.InsertAtEnd(1)
	list1.InsertAtEnd(3)
	list1.InsertAtEnd(5)

	list2 := NewSinglyLinkedList()
	list2.InsertAtEnd(2)
	list2.InsertAtEnd(4)
	list2.InsertAtEnd(6)

	fmt.Print("List 1: ")
	list1.Display()
	fmt.Print("List 2: ")
	list2.Display()

	merged := MergeSortedLists(list1, list2)
	fmt.Print("Merged: ")
	merged.Display()

	// Remove duplicates
	fmt.Println("\n2. Remove duplicates:")
	dupList := NewSinglyLinkedList()
	dupList.InsertAtEnd(1)
	dupList.InsertAtEnd(1)
	dupList.InsertAtEnd(2)
	dupList.InsertAtEnd(3)
	dupList.InsertAtEnd(3)

	fmt.Print("Before removing duplicates: ")
	dupList.Display()
	dupList.RemoveDuplicates()
	fmt.Print("After removing duplicates: ")
	dupList.Display()

	// Palindrome check
	fmt.Println("\n3. Palindrome check:")
	palList := NewSinglyLinkedList()
	palList.InsertAtEnd(1)
	palList.InsertAtEnd(2)
	palList.InsertAtEnd(3)
	palList.InsertAtEnd(2)
	palList.InsertAtEnd(1)

	fmt.Print("List: ")
	palList.Display()
	fmt.Printf("Is palindrome: %v\n", palList.IsPalindrome())

	// Rotate
	fmt.Println("\n4. Rotate right:")
	rotList := NewSinglyLinkedList()
	for i := 1; i <= 5; i++ {
		rotList.InsertAtEnd(i)
	}

	fmt.Print("Before rotation: ")
	rotList.Display()
	rotList.RotateRight(2)
	fmt.Print("After rotating right by 2: ")
	rotList.Display()
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║   LINKED LISTS - COMPLETE GUIDE          ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	DemonstrateSinglyLinkedList()
	DemonstrateDoublyLinkedList()
	DemonstrateCircularLinkedList()
	DemonstrateAdvancedOperations()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║    ALL LINKED LIST EXAMPLES COMPLETE!    ║")
	fmt.Println("╚══════════════════════════════════════════╝")
}
