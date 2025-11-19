package Linked_List

import "fmt"

func main() {
	node1 := NewNode(10)
	node2 := NewNode(20)
	node3 := NewNode(30)

	node1.Next = node2
	node2.Next = node3

	current := node1
	for current != nil {
		fmt.Println(current.Data)
		current = current.Next
	}

	list := &LinkedList{}
	list.InsertAtBegining(30)
	list.InsertAtBegining(20)
	list.InsertAtBegining(10)
	list.Print()

	list1 := &LinkedList{}
	list1.InsertAtEnd(10)
	list1.InsertAtEnd(20)
	list1.InsertAtEnd(30)
	list.Print()

	list.InsertAtPosition(50, 200)
	list.Print()

	list.DeleteAtIndex(2)
	list.Print()
}
