package stack

import "fmt"

type Stack struct {
	Top *Node
}

func Initialize() *Stack {
	return &Stack{
		Top: &Node{},
	}
}

type Node struct {
	Data int
	Prev *Node
	Next *Node
}

func (st *Stack) Push(data int) {
	newNode := Node{
		Data: data,
	}

	newNode.Prev = st.Top
	st.Top.Next = &newNode
	st.Top = st.Top.Next
}

func (st *Stack) Pop() {
	if st.Top.Prev == nil {
		return
	}

	st.Top = st.Top.Prev
}

func (st *Stack) Show() {
	ptr := st.Top
	for ptr.Prev != nil {
		fmt.Println("Data : ", ptr.Data)
		ptr = ptr.Prev
	}
}

func (st *Stack) IsEmpty() bool {
	return st.Top.Prev == nil
}

func (st *Stack) Peek() *Node {
	if st.IsEmpty() {
		return nil
	}
	return st.Top
}
