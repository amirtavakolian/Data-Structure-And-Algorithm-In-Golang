package Linked_List

type Node struct {
	Data int
	Next *Node
}

func NewNode(data int) *Node {
	return &Node{Data: data, Next: nil}
}
