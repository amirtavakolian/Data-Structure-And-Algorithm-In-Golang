package Linked_List

import (
	"fmt"
)

type LinkedList struct {
	Head *Node
}

// Creates a new linked list with no elements.
// This operation Big O is O(1)
func NewLinkedList() *LinkedList {
	return &LinkedList{Head: nil}
}

// Inserts a new node at the beginning of the list.
// This operation Big O is O(1)
func (list *LinkedList) InsertAtBegining(data int) {
	newNode := NewNode(data)

	if list.Head == nil {
		list.Head = newNode
		return
	}

	newNode.Next = list.Head
	list.Head = newNode
}

// Inserts a new node at the end of the list.
// This operation Big O is O(n) because it traverses the entire list
func (list *LinkedList) InsertAtEnd(data int) {
	newNode := NewNode(data)

	if list.Head == nil {
		list.Head = newNode
		return
	}

	currentNode := list.Head
	for currentNode.Next != nil {
		currentNode = currentNode.Next
	}

	currentNode.Next = newNode
}

// Inserts a new node at a specified position (1-based index).
// This operation Big O is O(n) in the worst case.
func (list *LinkedList) InsertAtPosition(data int, position int) {
	newNode := NewNode(data)

	if list.Head == nil {
		list.Head = newNode
		return
	}

	currentNode := list.Head
	if position == 1 {
		newNode.Next = currentNode
		list.Head = newNode
		return
	}

	counter := 1
	for currentNode != nil {
		if position-1 == counter {
			newNode.Next = currentNode.Next
			currentNode.Next = newNode
		}
		currentNode = currentNode.Next
		counter++
	}
}

// Prints all elements in the list.
// This operation Big O is O(n)
func (list *LinkedList) Print() {
	if list.Head == nil {
		fmt.Println("List is empty.")
		return
	}

	currentNode := list.Head
	for currentNode != nil {
		fmt.Printf("%d -> ", currentNode.Data)
		currentNode = currentNode.Next
	}
	fmt.Println("nil")
}

// Deletes the first node of the list.
// This operation Big O is O(1)
func (list *LinkedList) DeleteFromBeginning() {
	if list.Head == nil {
		fmt.Println("List is empty")
		return
	}

	if list.Head.Next == nil {
		list.Head = nil
		fmt.Println("The first node deleted")
		return
	}

	list.Head = list.Head.Next
	fmt.Println("The first node deleted")
}

// Deletes the last node of the list.
// This operation Big O is O(n) because it needs to traverse to the second-last node
func (list *LinkedList) DeleteFromEnd() {
	if list.Head == nil {
		fmt.Println("List is empty")
		return
	}

	if list.Head.Next == nil {
		list.Head = nil
		return
	}

	current := list.Head
	for current.Next.Next != nil {
		current = current.Next
	}
	current.Next = nil
}

// Deletes a node at a specific index (0-based).
// This operation Big O is O(n) in the worst case.
func (list *LinkedList) DeleteAtIndex(key int) {
	if list.Head == nil {
		fmt.Println("List is empty")
		return
	}

	if key == 0 {
		list.Head = list.Head.Next
		fmt.Printf("Node at postion %d deleted\n", key)
		return
	}

	currentNode := list.Head
	for i := 0; i < key-1 && currentNode.Next != nil; i++ {
		currentNode = currentNode.Next
	}

	if currentNode == nil {
		fmt.Println("Item not found")
		return
	}

	if currentNode.Next != nil {
		currentNode.Next = currentNode.Next.Next
		fmt.Printf("Node at postion %d deleted\n", key)
		return
	}

	fmt.Printf("Item %d not found\n", key)
	return
}

// Searches for a node with specific data.
// This operation Big O is O(n) in the worst case.
func (list *LinkedList) Search(data int) {
	if list.Head == nil {
		fmt.Println("List is empty")
		return
	}

	position := 0
	currentNode := list.Head

	for currentNode != nil {
		if currentNode.Data == data {
			fmt.Printf("Data found at position %d", position)
			return
		}
		position++
		currentNode = currentNode.Next
	}

	fmt.Println("Data not found")
	return
}

// Deletes a node by its value.
// This operation Big O is O(n) in the worst case.
func (list *LinkedList) DeleteByValue(data int) {
	if list.Head == nil {
		fmt.Println("List is empty")
		return
	}

	currentNode := list.Head
	previousNode := list.Head

	for currentNode != nil {
		if currentNode.Data == data {
			previousNode.Next = currentNode.Next
			fmt.Println("Node deleted successfully")
			return
		}
		previousNode = currentNode
		currentNode = currentNode.Next
	}

	fmt.Println("Data not found")
	return
}

// Counts the number of nodes in the list.
// This operation Big O is O(n)
func (list *LinkedList) Count() {
	if list.Head == nil {
		fmt.Println("List size is 0")
		return
	}

	counter := 0
	currentNode := list.Head

	for currentNode != nil {
		counter++
		currentNode = currentNode.Next
	}

	fmt.Printf("List size is %d", counter)
	return
}
